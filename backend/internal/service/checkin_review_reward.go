package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	dbent "github.com/Wei-Shaw/sub2api/ent"
)

// Only reviews saved before campaign retirement have these audit fields.
type checkinCampaignSnapshot struct {
	ID          int64               `json:"id"`
	Name        string              `json:"name"`
	RewardTiers []CheckinRewardTier `json:"reward_tiers"`
}

// Saved only once so retries and cross-day reviews retain the original reward.
type checkinRiskRewardSnapshot struct {
	Calculation     checkinRewardCalculation
	StreakDay       int
	LotteryAttempts int
	Campaign        *checkinCampaignSnapshot `json:"Campaign,omitempty"`
}

func saveCheckinRiskReward(ctx context.Context, client *dbent.Client, userID int64, date string, snapshot checkinRiskRewardSnapshot) error {
	data, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	_, err = client.ExecContext(ctx, `INSERT INTO checkin_risk_rewards(user_id,checkin_date,snapshot) VALUES($1,$2,$3) ON CONFLICT(user_id,checkin_date) DO NOTHING`, userID, date, string(data))
	return err
}

func loadCheckinRiskReward(ctx context.Context, client *dbent.Client, userID int64, date string) (*checkinRiskRewardSnapshot, error) {
	rows, err := client.QueryContext(ctx, `SELECT snapshot FROM checkin_risk_rewards WHERE user_id=$1 AND checkin_date=$2`, userID, date)
	if err != nil {
		return nil, err
	}
	var data []byte
	if err = scanRiskRow(rows, &data); err == sql.ErrNoRows {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var snapshot checkinRiskRewardSnapshot
	if err = json.Unmarshal(data, &snapshot); err != nil {
		return nil, err
	}
	return &snapshot, nil
}

// Callers hold the user's account lock and settle the reward in their review transaction.
func (s *CheckinService) settleCheckinRiskReward(ctx context.Context, client *dbent.Client, userID int64, date string, snapshot checkinRiskRewardSnapshot) error {
	existing, err := s.getCheckinByUserAndDateWithClient(ctx, client, userID, date)
	if err != nil {
		return err
	}
	if existing == nil {
		if _, err = s.creditCheckinReward(ctx, client, userID, date, snapshot); err != nil {
			return err
		}
	}
	_, err = client.ExecContext(ctx, `UPDATE checkin_risk_rewards SET settled_at=CURRENT_TIMESTAMP WHERE user_id=$1 AND checkin_date=$2`, userID, date)
	return err
}

func (s *CheckinService) creditCheckinReward(ctx context.Context, client *dbent.Client, userID int64, checkinDate string, snapshot checkinRiskRewardSnapshot) (*dbent.UserCheckin, error) {
	calculation, streakDay, lotteryAttempts := snapshot.Calculation, snapshot.StreakDay, snapshot.LotteryAttempts
	reward := calculation.TotalReward
	updatedUser, updateErr := client.User.UpdateOneID(userID).
		AddBalance(reward).
		Save(ctx)
	if updateErr != nil {
		if dbent.IsNotFound(updateErr) {
			return nil, ErrUserNotFound.WithCause(updateErr)
		}
		return nil, fmt.Errorf("update balance for check-in: %w", updateErr)
	}

	balanceAfter := updatedUser.Balance
	balanceBefore := balanceAfter - reward
	createRecord := client.UserCheckin.Create().
		SetUserID(userID).
		SetCheckinDate(checkinDate).
		SetStreakDay(streakDay).
		SetBaseRewardAmount(calculation.BaseReward).
		SetPreviousDayUsageAmount(calculation.PreviousDayUsage).
		SetUsageRebateAmount(calculation.UsageRebate).
		SetRewardCapAdjustment(calculation.CapAdjustment).
		SetBonusRewardAmount(0).
		SetLotteryAttemptsReward(lotteryAttempts).
		SetTotalRewardAmount(reward).
		SetRewardAmount(reward).
		SetBalanceBefore(balanceBefore).
		SetBalanceAfter(balanceAfter)
	if snapshot.Campaign != nil {
		createRecord.
			SetRewardCampaignID(snapshot.Campaign.ID).
			SetRewardCampaignName(snapshot.Campaign.Name).
			SetRewardCampaignTiersSnapshot(append([]CheckinRewardTier(nil), snapshot.Campaign.RewardTiers...))
	}
	createdRecord, configErr := createRecord.Save(ctx)
	if configErr != nil {
		if isUserCheckinDateUniqueConstraintError(configErr) {
			return nil, errCheckinAlreadyRecorded
		}
		return nil, fmt.Errorf("create check-in record: %w", configErr)
	}
	if lotteryAttempts > 0 {
		if _, _, configErr = creditLotteryAttemptsWithClient(
			ctx,
			client,
			userID,
			lotteryAttempts,
			LotteryAttemptLedgerSourceCheckinStreak,
			createdRecord.ID,
			fmt.Sprintf("check-in streak day %d", streakDay),
		); configErr != nil {
			return nil, fmt.Errorf("credit check-in lottery attempts: %w", configErr)
		}
	}

	code, generateErr := GenerateRedeemCode()
	if generateErr != nil {
		return nil, fmt.Errorf("generate check-in history code: %w", generateErr)
	}
	if _, historyErr := client.RedeemCode.Create().
		SetCode(code).
		SetType(AdjustmentTypeCheckinReward).
		SetValue(reward).
		SetStatus(StatusUsed).
		SetUsedBy(userID).
		SetUsedAt(s.now()).
		SetNotes(fmt.Sprintf("daily check-in reward %s", checkinDate)).
		Save(ctx); historyErr != nil {
		return nil, fmt.Errorf("create check-in balance history: %w", historyErr)
	}
	return createdRecord, nil
}
