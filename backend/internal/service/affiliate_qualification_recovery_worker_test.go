//go:build unit

package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type affiliateQualificationRecoveryReconcilerStub struct {
	mu     sync.Mutex
	calls  int
	errors []error
	called chan struct{}
}

func (s *affiliateQualificationRecoveryReconcilerStub) ReconcilePendingAffiliateQualifications(context.Context) error {
	s.mu.Lock()
	call := s.calls
	s.calls++
	var err error
	if call < len(s.errors) {
		err = s.errors[call]
	}
	s.mu.Unlock()
	select {
	case s.called <- struct{}{}:
	default:
	}
	return err
}

func (s *affiliateQualificationRecoveryReconcilerStub) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func TestAffiliateQualificationRecoveryWorkerImmediatePeriodicAndCancel(t *testing.T) {
	reconciler := &affiliateQualificationRecoveryReconcilerStub{
		errors: []error{errors.New("first drain failed")},
		called: make(chan struct{}, 4),
	}
	worker := newAffiliateQualificationRecoveryWorker(reconciler, 10*time.Millisecond, time.Second)
	require.Zero(t, reconciler.callCount(), "constructor must not start a goroutine")
	ctx, cancel := context.WithCancel(context.Background())
	worker.Start(ctx)

	waitForAffiliateRecoveryCall(t, reconciler.called)
	waitForAffiliateRecoveryCall(t, reconciler.called)
	require.GreaterOrEqual(t, reconciler.callCount(), 2, "periodic cycle must retry after an error")
	cancel()
	require.Eventually(t, worker.stopped, time.Second, 5*time.Millisecond)
	callsAfterCancel := reconciler.callCount()
	time.Sleep(30 * time.Millisecond)
	require.Equal(t, callsAfterCancel, reconciler.callCount(), "cancelled worker must not leak periodic calls")
	worker.Stop()
}

func TestAffiliateQualificationRecoveryWorkerStopIsIdempotent(t *testing.T) {
	reconciler := &affiliateQualificationRecoveryReconcilerStub{called: make(chan struct{}, 2)}
	worker := newAffiliateQualificationRecoveryWorker(reconciler, time.Hour, time.Second)
	worker.Start(context.Background())
	waitForAffiliateRecoveryCall(t, reconciler.called)

	worker.Stop()
	worker.Stop()
	require.True(t, worker.stopped())
}

func TestProvideAffiliateQualificationRecoveryWorkerStartsAndStops(t *testing.T) {
	repo := &affiliateTierServiceRepoStub{
		reconcileRequired: true,
		generation:        1,
		reconcileStarted:  make(chan struct{}),
		releaseReconcile:  make(chan struct{}),
	}
	affiliateService := NewAffiliateService(repo, NewSettingService(newAffiliateTierServiceSettingRepo(), nil), nil, nil)
	worker := ProvideAffiliateQualificationRecoveryWorker(affiliateService, nil)

	select {
	case <-repo.reconcileStarted:
	case <-time.After(time.Second):
		t.Fatal("production provider did not run immediate affiliate recovery")
	}
	close(repo.releaseReconcile)
	worker.Stop()
	require.True(t, worker.stopped())
}

func TestProvideAffiliateQualificationRecoveryWorkerResolvesPendingRechargeAfterQualificationFailure(t *testing.T) {
	client := newRechargeSourceTestClient(t)
	registerRecoverableRecharge(t, client, 99, BalanceRechargeRebatePending, RedeemTypeBalance, false, true)
	affiliateService := NewAffiliateService(nil, nil, nil, nil)
	require.Error(t, affiliateService.ReconcilePendingAffiliateQualifications(context.Background()))

	worker := ProvideAffiliateQualificationRecoveryWorker(affiliateService, client)
	t.Cleanup(worker.Stop)
	require.Eventually(t, func() bool {
		rows, err := client.QueryContext(context.Background(), `SELECT rebate_state FROM balance_recharge_records WHERE redeem_code_id=99`)
		if err != nil {
			return false
		}
		defer rows.Close()
		if !rows.Next() {
			return false
		}
		var state string
		return rows.Scan(&state) == nil && state == BalanceRechargeRebateResolved
	}, time.Second, 5*time.Millisecond, "production worker must recover pending recharge rebates even when qualification recovery fails")
	worker.Stop()
	state, count, _ := readRechargeSourceTestState(t, client, 99)
	require.Equal(t, BalanceRechargeRebateResolved, state)
	require.Zero(t, count, "disabled affiliate rebates resolve as zero without an accrual")
}

type affiliateQualificationReconcilerFunc func(context.Context) error

func (fn affiliateQualificationReconcilerFunc) ReconcilePendingAffiliateQualifications(ctx context.Context) error {
	return fn(ctx)
}

func TestAffiliateQualificationRecoveryWorkerRechargeHasIndependentTimeout(t *testing.T) {
	reconciler := affiliateQualificationReconcilerFunc(func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})
	worker := newAffiliateQualificationRecoveryWorker(reconciler, time.Hour, 10*time.Millisecond)
	rechargeCalled := false
	worker.rechargeRecovery = func(ctx context.Context) error {
		rechargeCalled = true
		require.NoError(t, ctx.Err(), "qualification timeout must not cancel recharge recovery")
		deadline, ok := ctx.Deadline()
		require.True(t, ok)
		require.Greater(t, time.Until(deadline), time.Duration(0))
		return nil
	}

	worker.runOnce(context.Background())

	require.True(t, rechargeCalled)
}

func TestAffiliateQualificationRecoveryWorkerPendingRebateHasIndependentTimeout(t *testing.T) {
	reconciler := affiliateQualificationReconcilerFunc(func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})
	worker := newAffiliateQualificationRecoveryWorker(reconciler, time.Hour, 10*time.Millisecond)
	worker.SetPendingRebateRecovery(func(ctx context.Context) error {
		require.NoError(t, ctx.Err(), "qualification timeout must not cancel pending rebate recovery")
		deadline, ok := ctx.Deadline()
		require.True(t, ok)
		require.Greater(t, time.Until(deadline), time.Duration(0))
		return nil
	})

	worker.runOnce(context.Background())
}

func (w *AffiliateQualificationRecoveryWorker) stopped() bool {
	if w == nil {
		return true
	}
	w.mu.Lock()
	done := w.done
	w.mu.Unlock()
	if done == nil {
		return true
	}
	select {
	case <-done:
		return true
	default:
		return false
	}
}

func waitForAffiliateRecoveryCall(t *testing.T, called <-chan struct{}) {
	t.Helper()
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for affiliate qualification recovery call")
	}
}
