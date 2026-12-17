package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/google/uuid"
)

const (
	paymentNotificationLease       = 2 * time.Minute
	paymentNotificationWorkTimeout = 30 * time.Second
	paymentNotificationConcurrency = 2
)

// Only verified, normalized receipt fields cross the durable boundary.
// RawData and arbitrary provider metadata can contain signatures or secrets.
type easyPayNotificationReceipt struct {
	ProviderInstanceID string  `json:"provider_instance_id"`
	OrderID            string  `json:"order_id"`
	TradeNo            string  `json:"trade_no"`
	Amount             float64 `json:"amount"`
	MerchantID         string  `json:"merchant_id"`
}

func (r easyPayNotificationReceipt) notification() *payment.PaymentNotification {
	return &payment.PaymentNotification{OrderID: r.OrderID, TradeNo: r.TradeNo, Amount: r.Amount,
		Status: payment.NotificationStatusSuccess, Metadata: map[string]string{"pid": r.MerchantID}}
}

// QueueEasyPayNotification accepts an already signature-verified notification.
// A successful return means the receipt is durable, or the exact payment was
// already fulfilled. Upstream confirmation remains mandatory before crediting.
func (s *PaymentService) QueueEasyPayNotification(ctx context.Context, prov payment.Provider, n *payment.PaymentNotification) error {
	if n == nil || n.Status != payment.NotificationStatusSuccess {
		return nil
	}
	if prov == nil || prov.ProviderKey() != payment.TypeEasyPay {
		return errors.New("durable notification requires an EasyPay provider")
	}
	if _, ok := prov.(payment.NotificationConfirmer); !ok {
		return errors.New("EasyPay provider cannot confirm notifications")
	}
	if len(n.TradeNo) > 128 || n.Metadata["pid"] == "" ||
		providerMerchantIdentityMetadata(prov)["pid"] != n.Metadata["pid"] {
		return errors.New("invalid EasyPay receipt identity")
	}
	order, err := s.entClient.PaymentOrder.Query().Where(paymentorder.OutTradeNo(n.OrderID)).Only(ctx)
	if oid, legacy := parseLegacyPaymentOrderID(n.OrderID, err); legacy {
		order, err = s.entClient.PaymentOrder.Get(ctx, oid)
	}
	if dbent.IsNotFound(err) {
		return ErrOrderNotFound
	}
	if err != nil {
		return fmt.Errorf("load notification order: %w", err)
	}
	if err := s.validatePaymentNotification(ctx, order, n.TradeNo, n.Amount, payment.TypeEasyPay, n.Metadata); err != nil {
		return err
	}
	if err := checkRecordedPaymentTrade(order, n.TradeNo, payment.TypeEasyPay); err != nil {
		return err
	}
	if matchesCompletedEasyPayReceipt(order, n) {
		return nil
	}
	receipt := easyPayNotificationReceipt{OrderID: n.OrderID, TradeNo: n.TradeNo, Amount: n.Amount, MerchantID: n.Metadata["pid"]}
	inst, err := s.getOrderProviderInstance(ctx, order)
	if err != nil {
		return fmt.Errorf("resolve notification provider: %w", err)
	}
	if inst != nil {
		receipt.ProviderInstanceID = strconv.FormatInt(inst.ID, 10)
	}
	payload, err := json.Marshal(receipt)
	if err != nil {
		return fmt.Errorf("encode notification receipt: %w", err)
	}
	// Exact duplicates preserve the payload, attempts, lease and retry schedule.
	result, err := s.entClient.ExecContext(ctx, `INSERT INTO payment_notification_inbox
        (order_id, trade_no, notification, next_attempt_at) VALUES ($1,$2,$3,$4)
        ON CONFLICT (order_id, trade_no) DO UPDATE SET notification=payment_notification_inbox.notification
        WHERE payment_notification_inbox.notification=excluded.notification`, order.ID, n.TradeNo, string(payload), time.Now().UTC())
	if err != nil {
		return fmt.Errorf("persist notification receipt: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return errors.New("notification conflicts with the stored receipt")
	}
	s.writeAuditLog(ctx, order.ID, "PAYMENT_NOTIFICATION_QUEUED", payment.TypeEasyPay, map[string]any{"tradeNo": n.TradeNo})
	select {
	case s.notificationWake <- struct{}{}:
	default:
	}
	return nil
}

func claimPaymentNotification(ctx context.Context, client *dbent.Client, orderID int64, tradeNo string) (string, error) {
	now := time.Now().UTC()
	token := uuid.NewString()
	result, err := client.ExecContext(ctx, `UPDATE payment_notification_inbox
        SET lease_until=$1, lease_token=$2, attempts=attempts+1
        WHERE order_id=$3 AND trade_no=$4 AND next_attempt_at <= $5
          AND (lease_until IS NULL OR lease_until <= $5)`, now.Add(paymentNotificationLease), token, orderID, tradeNo, now)
	if err != nil {
		return "", err
	}
	count, err := result.RowsAffected()
	if count != 1 || err != nil {
		return "", err
	}
	return token, nil
}

// ReconcilePaymentNotifications resumes acknowledged receipts after transient
// failures or restarts. Leases are committed before external I/O, and mutations
// are fenced so an expired worker cannot delete or reschedule a newer claim.
func (s *PaymentService) ReconcilePaymentNotifications(ctx context.Context) (int, error) {
	rows, err := s.entClient.QueryContext(ctx, `SELECT order_id, trade_no FROM payment_notification_inbox
        WHERE next_attempt_at <= $1 AND (lease_until IS NULL OR lease_until <= $1)
        ORDER BY next_attempt_at, order_id, trade_no LIMIT 20`, time.Now().UTC())
	if err != nil {
		return 0, fmt.Errorf("list notification receipts: %w", err)
	}
	type job struct {
		orderID int64
		tradeNo string
	}
	var jobs []job
	for rows.Next() {
		var j job
		if err := rows.Scan(&j.orderID, &j.tradeNo); err != nil {
			_ = rows.Close()
			return 0, err
		}
		jobs = append(jobs, j)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return 0, err
	}
	// Limit upstream traffic while allowing a healthy receipt past a slow query.
	queue := make(chan job, len(jobs))
	for _, j := range jobs {
		queue <- j
	}
	close(queue)
	type receiptResult struct {
		completed int
		err       error
	}
	results := make(chan receiptResult, len(jobs))
	var workers sync.WaitGroup
	for range min(paymentNotificationConcurrency, len(jobs)) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for j := range queue {
				if ctx.Err() != nil {
					return
				}
				count, err := s.reconcilePaymentNotificationReceipt(ctx, j.orderID, j.tradeNo)
				results <- receiptResult{completed: count, err: err}
			}
		}()
	}
	workers.Wait()
	close(results)
	completed := 0
	var failures error
	for result := range results {
		completed += result.completed
		failures = errors.Join(failures, result.err)
	}
	return completed, errors.Join(failures, ctx.Err())
}

func (s *PaymentService) reconcilePaymentNotificationReceipt(ctx context.Context, orderID int64, tradeNo string) (int, error) {
	token, err := claimPaymentNotification(ctx, s.entClient, orderID, tradeNo)
	if err != nil || token == "" {
		return 0, err
	}
	workCtx, cancel := context.WithTimeout(ctx, paymentNotificationWorkTimeout)
	err = s.processPaymentNotification(workCtx, orderID, tradeNo, token)
	cancel()
	if err != nil {
		// Keep the error category only. Provider errors can include sensitive URLs.
		cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cleanupCancel()
		_, retryErr := s.entClient.ExecContext(cleanupCtx, `UPDATE payment_notification_inbox
            SET lease_until=NULL, lease_token='', last_error='confirmation_or_fulfillment_failed',
                next_attempt_at=$1 WHERE order_id=$2 AND trade_no=$3 AND lease_token=$4`,
			time.Now().UTC().Add(time.Minute), orderID, tradeNo, token)
		return 0, errors.Join(fmt.Errorf("order %d: %w", orderID, err), retryErr)
	}
	result, err := s.entClient.ExecContext(ctx, `DELETE FROM payment_notification_inbox WHERE order_id=$1 AND trade_no=$2 AND lease_token=$3`, orderID, tradeNo, token)
	if err != nil {
		return 0, err
	}
	count, err := result.RowsAffected()
	return int(count), err
}

func (s *PaymentService) processPaymentNotification(ctx context.Context, orderID int64, tradeNo, token string) error {
	rows, err := s.entClient.QueryContext(ctx, `SELECT notification FROM payment_notification_inbox WHERE order_id=$1 AND trade_no=$2 AND lease_token=$3`, orderID, tradeNo, token)
	if err != nil {
		return err
	}
	var payload string
	if !rows.Next() {
		err := rows.Err()
		_ = rows.Close()
		return errors.Join(errors.New("notification lease lost"), err)
	}
	err = rows.Scan(&payload)
	_ = rows.Close()
	if err != nil {
		return err
	}
	var receipt easyPayNotificationReceipt
	if err := json.Unmarshal([]byte(payload), &receipt); err != nil {
		return fmt.Errorf("decode notification receipt: %w", err)
	}
	order, err := s.entClient.PaymentOrder.Get(ctx, orderID)
	if err != nil {
		return err
	}
	n := receipt.notification()
	if matchesCompletedEasyPayReceipt(order, n) {
		return nil
	}
	var prov payment.Provider
	if receipt.ProviderInstanceID != "" {
		id, err := strconv.ParseInt(receipt.ProviderInstanceID, 10, 64)
		if err != nil {
			return err
		}
		inst, err := s.entClient.PaymentProviderInstance.Get(ctx, id)
		if err != nil {
			return err
		}
		prov, err = s.createProviderFromInstance(ctx, inst)
		if err != nil {
			return err
		}
	} else {
		prov, err = s.getOrderProvider(ctx, order)
		if err != nil {
			return err
		}
	}
	if prov.ProviderKey() != payment.TypeEasyPay || receipt.MerchantID == "" ||
		providerMerchantIdentityMetadata(prov)["pid"] != receipt.MerchantID {
		return errors.New("notification provider identity changed")
	}
	if _, ok := prov.(payment.NotificationConfirmer); !ok {
		return errors.New("notification provider cannot confirm payment")
	}
	if err := s.ConfirmNotificationUpstream(ctx, prov, n); err != nil {
		return err
	}
	if err := s.HandlePaymentNotification(ctx, n, payment.TypeEasyPay); err != nil {
		return err
	}
	order, err = s.entClient.PaymentOrder.Get(ctx, orderID)
	if err != nil {
		return err
	}
	if order.PaidAt == nil || order.PaymentTradeNo != n.TradeNo ||
		(order.Status != OrderStatusCompleted && !psIsRefundStatus(order.Status)) {
		return errors.New("confirmed notification still requires fulfillment")
	}
	return nil
}
