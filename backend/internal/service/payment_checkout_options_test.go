//go:build unit

package service

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestCheckoutPaymentOptionsKeepProviderMethodsAndFees(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	create := func(key, name, types, limits, config string, enabled bool, sort int) *dbent.PaymentProviderInstance {
		inst, err := client.PaymentProviderInstance.Create().SetProviderKey(key).SetName(name).
			SetSupportedTypes(types).SetLimits(limits).SetConfig(config).SetEnabled(enabled).SetSortOrder(sort).Save(ctx)
		require.NoError(t, err)
		return inst
	}
	first := create("easypay", "Provider A", "alipay,wxpay", `{"alipay":{"feeRate":1.25,"singleMin":2},"wxpay":{"feeRate":0}}`, `{"pkey":"private-secret"}`, true, 1)
	second := create("easypay", "Provider B", "alipay", "", "{}", true, 2)
	official := create("alipay", "Official", "alipay", `{"alipay":{"feeRate":2}}`, "{}", true, 3)
	create("easypay", "Disabled", "wxpay", "", "{}", false, 4)
	stripe := create("stripe", "Stripe USD", "card,link", `{"stripe":{"feeRate":3}}`, `{"currency":"USD","secretKey":"private-stripe"}`, true, 5)
	svc := &PaymentConfigService{entClient: client, settingRepo: &paymentConfigSettingRepoStub{values: map[string]string{
		SettingPaymentVisibleMethodAlipaySource: VisibleMethodSourceEasyPayAlipay,
	}}}
	cfg := &PaymentConfig{RechargeFeeRate: 5, AlipayMobilePrecreateDeepLink: true}
	options, err := svc.GetCheckoutPaymentOptions(ctx, cfg)
	require.NoError(t, err)
	require.Len(t, options, 5)
	require.Equal(t, []int64{first.ID, first.ID, second.ID, official.ID, stripe.ID}, []int64{
		options[0].ProviderInstanceID, options[1].ProviderInstanceID, options[2].ProviderInstanceID, options[3].ProviderInstanceID, options[4].ProviderInstanceID,
	})
	require.Equal(t, "alipay", options[0].PaymentType)
	require.Equal(t, 1.25, options[0].FeeRate)
	require.Equal(t, 2.0, options[0].SingleMin)
	require.Equal(t, "wxpay", options[1].PaymentType)
	require.Zero(t, options[1].FeeRate)
	require.Equal(t, 5.0, options[2].FeeRate)
	require.NotEqual(t, options[0].ID, options[2].ID)
	require.False(t, options[0].AlipayMobilePrecreateDeepLink)
	require.True(t, options[3].AlipayMobilePrecreateDeepLink)
	require.Equal(t, "stripe", options[4].PaymentType)
	require.Equal(t, "USD", options[4].Currency)
	raw, err := json.Marshal(options)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "private-secret")
	require.NotContains(t, string(raw), "private-stripe")
	require.NotContains(t, string(raw), "config")

	_, err = svc.resolveCheckoutPaymentOption(ctx, second.ID, "wxpay", cfg)
	require.Equal(t, "PAYMENT_OPTION_UNAVAILABLE", infraerrors.Reason(err))
	_, err = svc.resolveCheckoutPaymentOption(ctx, -1, "alipay", cfg)
	require.Equal(t, "PAYMENT_OPTION_UNAVAILABLE", infraerrors.Reason(err))
	_, err = client.PaymentProviderInstance.UpdateOneID(second.ID).SetEnabled(false).Save(ctx)
	require.NoError(t, err)
	_, err = svc.resolveCheckoutPaymentOption(ctx, second.ID, "alipay", cfg)
	require.Equal(t, "PAYMENT_OPTION_UNAVAILABLE", infraerrors.Reason(err))
}

func TestCheckoutPaymentOptionsUseProviderStatusWithLegacyVisibilitySettings(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	inst, err := client.PaymentProviderInstance.Create().SetProviderKey("alipay").SetName("Legacy").
		SetSupportedTypes("alipay_direct").SetLimits(`{"alipay_direct":{"feeRate":0.5}}`).SetConfig("{}").SetEnabled(true).Save(ctx)
	require.NoError(t, err)
	repo := &paymentConfigSettingRepoStub{values: map[string]string{
		SettingPaymentVisibleMethodAlipayEnabled: "false",
		SettingPaymentVisibleMethodWxpayEnabled:  "false",
	}}
	svc := &PaymentConfigService{entClient: client, settingRepo: repo}
	options, err := svc.GetCheckoutPaymentOptions(ctx, &PaymentConfig{RechargeFeeRate: 3})
	require.NoError(t, err)
	require.Len(t, options, 1)
	require.Equal(t, "alipay", options[0].PaymentType)
	require.Equal(t, 0.5, options[0].FeeRate)
	_, err = client.PaymentProviderInstance.UpdateOneID(inst.ID).SetEnabled(false).Save(ctx)
	require.NoError(t, err)
	options, err = svc.GetCheckoutPaymentOptions(ctx, &PaymentConfig{})
	require.NoError(t, err)
	require.Empty(t, options)
}

func TestCheckoutPaymentOptionsMatchEnabledMethodsWithLegacyVisibilityDisabled(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	inst, err := client.PaymentProviderInstance.Create().SetProviderKey("easypay").SetName("EasyPay").
		SetSupportedTypes("alipay,wxpay").SetConfig("{}").SetEnabled(true).Save(ctx)
	require.NoError(t, err)
	svc := &PaymentConfigService{entClient: client, settingRepo: &paymentConfigSettingRepoStub{values: map[string]string{
		SettingPaymentVisibleMethodAlipayEnabled: "false",
		SettingPaymentVisibleMethodWxpayEnabled:  "false",
		SettingPaymentVisibleMethodAlipaySource:  "",
		SettingPaymentVisibleMethodWxpaySource:   "",
	}}}
	limits, err := svc.GetAvailableMethodLimits(ctx)
	require.NoError(t, err)
	require.Contains(t, limits.Methods, "alipay")
	require.Contains(t, limits.Methods, "wxpay")
	options, err := svc.GetCheckoutPaymentOptions(ctx, &PaymentConfig{})
	require.NoError(t, err)
	require.Len(t, options, len(limits.Methods))
	for _, option := range options {
		require.Equal(t, inst.ID, option.ProviderInstanceID)
		require.Contains(t, limits.Methods, option.PaymentType)
		selected, err := svc.resolveCheckoutPaymentOption(ctx, inst.ID, option.PaymentType, &PaymentConfig{})
		require.NoError(t, err)
		require.Equal(t, option.ID, selected.ID)
	}
}

func TestCheckoutPaymentOptionSelectionPinsProviderAndFee(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	first, err := client.PaymentProviderInstance.Create().SetProviderKey("easypay").SetName("First").
		SetSupportedTypes("alipay,wxpay").SetConfig("{}").SetEnabled(true).Save(ctx)
	require.NoError(t, err)
	second, err := client.PaymentProviderInstance.Create().SetProviderKey("easypay").SetName("Second").
		SetSupportedTypes("alipay").SetLimits(`{"alipay":{"feeRate":2.5,"singleMax":110}}`).SetConfig("{}").SetEnabled(true).Save(ctx)
	require.NoError(t, err)
	configSvc := &PaymentConfigService{entClient: client}
	svc := &PaymentService{configService: configSvc, loadBalancer: newVisibleMethodLoadBalancer(payment.NewDefaultLoadBalancer(client, nil), configSvc)}
	cfg := &PaymentConfig{RechargeFeeRate: 5}
	req := CreateOrderRequest{ProviderInstanceID: second.ID, PaymentType: "alipay", UserID: 7}
	option, err := configSvc.resolveCheckoutPaymentOption(ctx, second.ID, "alipay", cfg)
	require.NoError(t, err)
	payString, payAmount, err := calculateCreateOrderPayAmount(100, option.FeeRate, option.Currency)
	require.NoError(t, err)
	require.Equal(t, "102.50", payString)
	for range 3 {
		selected, err := svc.selectCreateOrderInstance(ctx, req, cfg, payAmount)
		require.NoError(t, err)
		require.Equal(t, strconv.FormatInt(second.ID, 10), selected.InstanceID)
		require.NotEqual(t, strconv.FormatInt(first.ID, 10), selected.InstanceID)
		require.NotNil(t, selected.FeeRate)
		require.Equal(t, 2.5, *selected.FeeRate)
	}
	_, err = svc.selectCreateOrderInstance(ctx, req, cfg, 111)
	require.Error(t, err)
	req.PaymentType = "wxpay"
	_, err = svc.selectCreateOrderInstance(ctx, req, cfg, 100)
	require.Error(t, err)
}

func TestValidateProviderMethodFees(t *testing.T) {
	for _, raw := range []string{"", "{}", `{"alipay":{"feeRate":0}}`, `{"wxpay":{"feeRate":100}}`, `{"alipay":{"feeRate":1.1}}`, `{"alipay":{"singleMax":100}}`} {
		require.NoError(t, validateProviderMethodFees(raw), raw)
	}
	for _, raw := range []string{`{"alipay":{"feeRate":-1}}`, `{"alipay":{"feeRate":100.01}}`, `{"alipay":{"feeRate":1.001}}`, `{"alipay":{"feeRate":"1"}}`, `broken`} {
		require.Error(t, validateProviderMethodFees(raw), raw)
	}
}

func TestCheckoutOptionFeeAndProviderPersistOnOrder(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	user, err := client.User.Create().SetEmail("checkout@example.com").SetPasswordHash("hash").Save(ctx)
	require.NoError(t, err)
	svc := &PaymentService{entClient: client}
	selected := &payment.InstanceSelection{InstanceID: "37", ProviderKey: "stripe", Config: map[string]string{"publishableKey": "pk_selected", "currency": "USD"}}
	order, err := svc.createOrderInTx(ctx, CreateOrderRequest{UserID: user.ID, OrderType: "balance", PaymentType: "stripe"},
		&User{ID: user.ID, Email: user.Email}, nil, &PaymentConfig{}, 100, 100, 2.5, 102.5, 0, selected)
	require.NoError(t, err)
	require.Equal(t, 2.5, order.FeeRate)
	require.Equal(t, 102.5, order.PayAmount)
	require.Equal(t, "37", *order.ProviderInstanceID)
	require.Equal(t, "pk_selected", PaymentOrderStripePublishableKey(order))
	require.Equal(t, "USD", PaymentOrderCurrency(order))
}

func TestCheckoutOptionWeChatOAuthKeepsProviderID(t *testing.T) {
	fee := 0.0
	u, err := buildWeChatPaymentOAuthStartURL(CreateOrderRequest{ProviderInstanceID: 37, PaymentType: "wxpay", Amount: 100, ExpectedFeeRate: &fee, ExpectedCurrency: "CNY"}, "snsapi_base")
	require.NoError(t, err)
	parsed, err := url.Parse(u)
	require.NoError(t, err)
	require.Equal(t, "37", parsed.Query().Get("provider_instance_id"))
	require.Equal(t, "0", parsed.Query().Get("expected_fee_rate"))
	require.Equal(t, "CNY", parsed.Query().Get("expected_currency"))
	svc := NewPaymentResumeService([]byte("checkout-provider-resume-test-key"))
	token, err := svc.CreateWeChatPaymentResumeToken(WeChatPaymentResumeClaims{ProviderInstanceID: 37, OpenID: "openid", PaymentType: "wxpay", IssuedAt: time.Now().Unix(), ExpectedFeeRate: &fee, ExpectedCurrency: "CNY"})
	require.NoError(t, err)
	claims, err := svc.ParseWeChatPaymentResumeToken(token)
	require.NoError(t, err)
	require.EqualValues(t, 37, claims.ProviderInstanceID)
	require.NotNil(t, claims.ExpectedFeeRate)
	require.Zero(t, *claims.ExpectedFeeRate)
	require.Equal(t, "CNY", claims.ExpectedCurrency)
}

func TestCheckoutOptionCreateOrderUsesProviderFee(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	user, err := client.User.Create().SetEmail("create-checkout@example.com").SetPasswordHash("hash").Save(ctx)
	require.NoError(t, err)
	config := `{"pid":"merchant-a","pkey":"test-key","apiBase":"https://pay.example.com","notifyUrl":"https://app.example.com/notify","returnUrl":"https://app.example.com/return"}`
	first, err := client.PaymentProviderInstance.Create().SetProviderKey("easypay").SetName("Provider A").
		SetSupportedTypes("alipay").SetLimits(`{"alipay":{"feeRate":2.5}}`).SetPaymentMode("popup").SetConfig(config).SetEnabled(true).Save(ctx)
	require.NoError(t, err)
	second, err := client.PaymentProviderInstance.Create().SetProviderKey("easypay").SetName("Provider B").
		SetSupportedTypes("alipay").SetLimits(`{"alipay":{"feeRate":0}}`).SetPaymentMode("popup").SetConfig(config).SetEnabled(true).Save(ctx)
	require.NoError(t, err)
	cfgSvc := &PaymentConfigService{entClient: client, settingRepo: &paymentConfigSettingRepoStub{values: map[string]string{
		SettingPaymentEnabled: "true", SettingRechargeFeeRate: "10",
		SettingPaymentVisibleMethodAlipayEnabled: "false",
		SettingPaymentVisibleMethodWxpayEnabled:  "false",
	}}}
	svc := &PaymentService{
		entClient: client, configService: cfgSvc,
		userRepo:     &mockUserRepo{getByIDUser: &User{ID: user.ID, Email: user.Email, Status: payment.EntityStatusActive}},
		loadBalancer: newVisibleMethodLoadBalancer(payment.NewDefaultLoadBalancer(client, nil), cfgSvc),
	}
	for _, tc := range []struct {
		id       int64
		fee, pay float64
		money    string
	}{
		{first.ID, 2.5, 102.5, "102.50"}, {second.ID, 0, 100, "100.00"},
	} {
		resp, err := svc.CreateOrder(ctx, CreateOrderRequest{UserID: user.ID, ProviderInstanceID: tc.id, Amount: 100, PaymentType: "alipay"})
		require.NoError(t, err)
		require.Equal(t, tc.fee, resp.FeeRate)
		require.Equal(t, tc.pay, resp.PayAmount)
		redirect, err := url.Parse(resp.PayURL)
		require.NoError(t, err)
		require.Equal(t, tc.money, redirect.Query().Get("money"))
		order, err := client.PaymentOrder.Get(ctx, resp.OrderID)
		require.NoError(t, err)
		require.Equal(t, strconv.FormatInt(tc.id, 10), *order.ProviderInstanceID)
		require.Equal(t, tc.fee, order.FeeRate)
	}
	expected := 1.0
	_, err = svc.CreateOrder(ctx, CreateOrderRequest{UserID: user.ID, ProviderInstanceID: first.ID, Amount: 100, PaymentType: "alipay", ExpectedFeeRate: &expected})
	require.Equal(t, "PAYMENT_OPTION_CHANGED", infraerrors.Reason(err))
	_, err = svc.CreateOrder(ctx, CreateOrderRequest{UserID: user.ID, ProviderInstanceID: first.ID, Amount: 100, PaymentType: "alipay", ExpectedCurrency: "USD"})
	require.Equal(t, "PAYMENT_OPTION_CHANGED", infraerrors.Reason(err))
	_, err = svc.CreateOrder(ctx, CreateOrderRequest{UserID: user.ID, ProviderInstanceID: first.ID, Amount: 100, PaymentType: "wxpay"})
	require.Equal(t, "PAYMENT_OPTION_UNAVAILABLE", infraerrors.Reason(err))
}
