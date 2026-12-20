package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentproviderinstance"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// CheckoutPaymentOption describes one enabled provider's payment method.
// Only public checkout metadata belongs here. Merchant configuration stays private.
type CheckoutPaymentOption struct {
	MethodLimits
	ID                            string `json:"id"`
	ProviderInstanceID            int64  `json:"provider_instance_id"`
	ProviderName                  string `json:"provider_name"`
	AlipayMobilePrecreateDeepLink bool   `json:"alipay_mobile_precreate_deep_link"`
}

func validateProviderMethodFees(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var limits payment.InstanceLimits
	if err := json.Unmarshal([]byte(raw), &limits); err != nil {
		return infraerrors.BadRequest("INVALID_PAYMENT_METHOD_FEES", "payment method limits must be valid JSON")
	}
	for _, limit := range limits {
		if limit.FeeRate == nil {
			continue
		}
		rate := *limit.FeeRate
		if math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 || rate > 100 || math.Abs(math.Round(rate*100)-rate*100) > 1e-8 {
			return infraerrors.BadRequest("INVALID_PAYMENT_METHOD_FEES", "payment method fee must be between 0 and 100 with at most 2 decimal places")
		}
	}
	return nil
}

func (s *PaymentConfigService) GetCheckoutPaymentOptions(ctx context.Context, cfg *PaymentConfig) ([]CheckoutPaymentOption, error) {
	instances, err := s.entClient.PaymentProviderInstance.Query().
		Where(paymentproviderinstance.EnabledEQ(true)).
		Order(paymentproviderinstance.BySortOrder(), paymentproviderinstance.ByID()).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query checkout payment options: %w", err)
	}
	settings := map[string]string{}
	if s.settingRepo != nil {
		settings, err = s.settingRepo.GetMultiple(ctx, []string{SettingPaymentVisibleMethodAlipayEnabled, SettingPaymentVisibleMethodWxpayEnabled})
		if err != nil {
			return nil, err
		}
	}
	options := make([]CheckoutPaymentOption, 0)
	for _, inst := range instances {
		// Group each instance separately so duplicate methods remain distinct.
		grouped := pcGroupByPaymentType([]*dbent.PaymentProviderInstance{inst})
		if len(grouped) == 0 {
			for _, method := range enabledVisibleMethodsForProvider(inst.ProviderKey, inst.SupportedTypes) {
				grouped[method] = []*dbent.PaymentProviderInstance{inst}
			}
		}
		seen := make(map[string]bool)
		for _, rawType := range append([]string{payment.TypeAlipay, payment.TypeWxpay, payment.TypeStripe, payment.TypeAirwallex}, splitTypes(inst.SupportedTypes)...) {
			if _, ok := grouped[rawType]; !ok {
				continue
			}
			method := NormalizeVisibleMethod(rawType)
			if method == "" || seen[method] || settings[visibleMethodEnabledSettingKey(method)] == "false" {
				continue
			}
			seen[method] = true
			option := s.checkoutPaymentOption(inst, method, rawType, cfg)
			options = append(options, option)
		}
	}
	return options, nil
}

func (s *PaymentConfigService) checkoutPaymentOption(inst *dbent.PaymentProviderInstance, method, limitsType string, cfg *PaymentConfig) CheckoutPaymentOption {
	limits, ok := pcInstanceTypeLimits(inst, limitsType)
	if !ok && limitsType != method {
		limits, _ = pcInstanceTypeLimits(inst, method)
	}
	fee := cfg.RechargeFeeRate
	if limits.FeeRate != nil {
		fee = *limits.FeeRate
	}
	option := CheckoutPaymentOption{
		ID:                 strconv.FormatInt(inst.ID, 10) + ":" + method,
		ProviderInstanceID: inst.ID,
		ProviderName:       inst.Name,
		MethodLimits: MethodLimits{
			PaymentType: method,
			DisplayName: s.pcInstanceEasyPayCustomMethodDisplayName(inst, method),
			Currency:    s.pcInstancePaymentCurrency(inst),
			FeeRate:     fee,
			DailyLimit:  limits.DailyLimit,
			SingleMin:   limits.SingleMin,
			SingleMax:   limits.SingleMax,
		},
		AlipayMobilePrecreateDeepLink: cfg.AlipayMobilePrecreateDeepLink && inst.ProviderKey == payment.TypeAlipay,
	}
	return option
}

func (s *PaymentConfigService) resolveCheckoutPaymentOption(ctx context.Context, id int64, method string, cfg *PaymentConfig) (*CheckoutPaymentOption, error) {
	options, err := s.GetCheckoutPaymentOptions(ctx, cfg)
	if err != nil {
		return nil, err
	}
	for i := range options {
		if options[i].ProviderInstanceID == id && options[i].PaymentType == method {
			return &options[i], nil
		}
	}
	return nil, infraerrors.BadRequest("PAYMENT_OPTION_UNAVAILABLE", "selected payment option is unavailable, please refresh and retry")
}
