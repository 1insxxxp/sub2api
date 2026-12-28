package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/securityaudit"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/google/wire"
)

// ProvideAdminHandlers creates the AdminHandlers struct
func ProvideAdminHandlers(
	dashboardHandler *admin.DashboardHandler,
	userHandler *admin.UserHandler,
	userSupportHandler *admin.UserSupportHandler,
	modelProbeHandler *admin.ModelProbeHandler,
	qqModelMonitorHandler *admin.QQModelMonitorHandler,
	channelAcceptanceHandler *admin.ChannelAcceptanceHandler,
	workbenchAccessHandler *admin.AdminWorkbenchAccessHandler,
	groupHandler *admin.GroupHandler,
	systemCustomGroupHandler *admin.SystemCustomGroupHandler,
	categoryDefaultGroupHandler *admin.CategoryDefaultGroupHandler,
	accountHandler *admin.AccountHandler,
	announcementHandler *admin.AnnouncementHandler,
	dataManagementHandler *admin.DataManagementHandler,
	backupHandler *admin.BackupHandler,
	oauthHandler *admin.OAuthHandler,
	openaiOAuthHandler *admin.OpenAIOAuthHandler,
	geminiOAuthHandler *admin.GeminiOAuthHandler,
	antigravityOAuthHandler *admin.AntigravityOAuthHandler,
	grokOAuthHandler *admin.GrokOAuthHandler,
	cnProviderHandler *admin.CNProviderHandler,
	proxyHandler *admin.ProxyHandler,
	redeemHandler *admin.RedeemHandler,
	subAdminCommissionHandler *admin.SubAdminCommissionHandler,
	promoHandler *admin.PromoHandler,
	settingHandler *admin.SettingHandler,
	opsHandler *admin.OpsHandler,
	systemHandler *admin.SystemHandler,
	subscriptionHandler *admin.SubscriptionHandler,
	usageHandler *admin.UsageHandler,
	userAttributeHandler *admin.UserAttributeHandler,
	errorPassthroughHandler *admin.ErrorPassthroughHandler,
	tlsFingerprintProfileHandler *admin.TLSFingerprintProfileHandler,
	pluginHandler *admin.PluginHandler,
	apiKeyHandler *admin.AdminAPIKeyHandler,
	scheduledTestHandler *admin.ScheduledTestHandler,
	channelHandler *admin.ChannelHandler,
	channelMonitorHandler *admin.ChannelMonitorHandler,
	channelMonitorTemplateHandler *admin.ChannelMonitorRequestTemplateHandler,
	contentModerationHandler *admin.ContentModerationHandler,
	promptAuditHandler *securityaudit.PromptAdminHandler,
	paymentHandler *admin.PaymentHandler,
	affiliateHandler *admin.AffiliateHandler,
	complianceHandler *admin.ComplianceHandler,
	checkinHandler *admin.CheckinHandler,
	auditLogHandler *admin.AuditLogHandler,
	lotteryHandler *admin.LotteryHandler,
	invoiceHandler *admin.InvoiceHandler,
	releaseNotesHandler *admin.ReleaseNotesHandler,
	upstreamBillingProbe *service.UpstreamBillingProbeService,
	upstreamAccountBalance *service.UpstreamAccountBalanceService,
	ollamaCloudUsage *service.OllamaCloudUsageService,
	settingService *service.SettingService,
	opencodeGoUsage *service.OpenCodeGoUsageService,
	claudeResetCredits *service.ClaudeResetCreditService,
) *AdminHandlers {
	accountHandler.SetUpstreamBillingProbeService(upstreamBillingProbe)
	accountHandler.SetUpstreamAccountBalanceService(upstreamAccountBalance)
	accountHandler.SetOllamaCloudUsageService(ollamaCloudUsage)
	accountHandler.SetCodexTicketSettings(settingService)
	accountHandler.SetOpenCodeGoUsageService(opencodeGoUsage)
	accountHandler.SetClaudeResetCreditService(claudeResetCredits)
	return &AdminHandlers{
		Dashboard:              dashboardHandler,
		User:                   userHandler,
		UserSupport:            userSupportHandler,
		ModelProbe:             modelProbeHandler,
		QQModelMonitor:         qqModelMonitorHandler,
		ChannelAcceptance:      channelAcceptanceHandler,
		WorkbenchAccess:        workbenchAccessHandler,
		Group:                  groupHandler,
		SystemCustomGroup:      systemCustomGroupHandler,
		CategoryDefaultGroup:   categoryDefaultGroupHandler,
		Account:                accountHandler,
		Announcement:           announcementHandler,
		DataManagement:         dataManagementHandler,
		Backup:                 backupHandler,
		OAuth:                  oauthHandler,
		OpenAIOAuth:            openaiOAuthHandler,
		GeminiOAuth:            geminiOAuthHandler,
		AntigravityOAuth:       antigravityOAuthHandler,
		GrokOAuth:              grokOAuthHandler,
		CNProvider:             cnProviderHandler,
		Proxy:                  proxyHandler,
		Redeem:                 redeemHandler,
		SubAdminCommission:     subAdminCommissionHandler,
		Promo:                  promoHandler,
		Setting:                settingHandler,
		Ops:                    opsHandler,
		System:                 systemHandler,
		Subscription:           subscriptionHandler,
		Usage:                  usageHandler,
		UserAttribute:          userAttributeHandler,
		ErrorPassthrough:       errorPassthroughHandler,
		TLSFingerprintProfile:  tlsFingerprintProfileHandler,
		Plugin:                 pluginHandler,
		APIKey:                 apiKeyHandler,
		ScheduledTest:          scheduledTestHandler,
		Channel:                channelHandler,
		ChannelMonitor:         channelMonitorHandler,
		ChannelMonitorTemplate: channelMonitorTemplateHandler,
		ContentModeration:      contentModerationHandler,
		PromptAudit:            promptAuditHandler,
		Payment:                paymentHandler,
		Affiliate:              affiliateHandler,
		Compliance:             complianceHandler,
		Checkin:                checkinHandler,
		AuditLog:               auditLogHandler,
		Lottery:                lotteryHandler,
		Invoice:                invoiceHandler,
		ReleaseNotes:           releaseNotesHandler,
	}
}

func ProvideGatewayHandler(
	gatewayService *service.GatewayService,
	openAIGatewayService *service.OpenAIGatewayService,
	geminiCompatService *service.GeminiMessagesCompatService,
	antigravityGatewayService *service.AntigravityGatewayService,
	userService *service.UserService,
	concurrencyService *service.ConcurrencyService,
	billingCacheService *service.BillingCacheService,
	usageService *service.UsageService,
	apiKeyService *service.APIKeyService,
	usageRecordWorkerPool *service.UsageRecordWorkerPool,
	errorPassthroughService *service.ErrorPassthroughService,
	contentModerationService *service.ContentModerationService,
	userMsgQueueService *service.UserMessageQueueService,
	cfg *config.Config,
	settingService *service.SettingService,
	coordinator *securityaudit.Coordinator,
	geminiCachedContentService *service.GeminiCachedContentService,
	openAIHandler *OpenAIGatewayHandler,
) *GatewayHandler {
	h := NewGatewayHandler(gatewayService, openAIGatewayService, geminiCompatService, antigravityGatewayService,
		userService, concurrencyService, billingCacheService, usageService, apiKeyService, usageRecordWorkerPool,
		errorPassthroughService, contentModerationService, userMsgQueueService, cfg, settingService)
	h.securityAuditCoordinator = coordinator
	h.geminiCachedContentService = geminiCachedContentService
	h.openAIHandler = openAIHandler
	return h
}

func ProvideOpenAIGatewayHandler(
	gatewayService *service.OpenAIGatewayService,
	pluginManager *service.PluginManager,
	concurrencyService *service.ConcurrencyService,
	billingCacheService *service.BillingCacheService,
	apiKeyService *service.APIKeyService,
	usageRecordWorkerPool *service.UsageRecordWorkerPool,
	errorPassthroughService *service.ErrorPassthroughService,
	contentModerationService *service.ContentModerationService,
	opsService *service.OpsService,
	grokQuotaService *service.GrokQuotaService,
	cfg *config.Config,
	coordinator *securityaudit.Coordinator,
	compositeResolver *service.CompositeRouteResolver,
) *OpenAIGatewayHandler {
	gatewayService.SetPluginManager(pluginManager)
	h := NewOpenAIGatewayHandler(gatewayService, concurrencyService, billingCacheService, apiKeyService,
		usageRecordWorkerPool, errorPassthroughService, contentModerationService, opsService, cfg)
	h.compositeResolver = compositeResolver
	h.securityAuditCoordinator = coordinator
	h.grokMediaEligibilityProber = grokQuotaService
	return h
}

func ProvideBatchImageHandler(
	batchService *service.BatchImagePublicService,
	download *service.BatchImageDownloadService,
	cleanup *service.BatchImageCleanupService,
	openAI *OpenAIGatewayHandler,
) *BatchImageHandler {
	h := NewBatchImageHandler(batchService, download, cleanup)
	h.openAI = openAI
	return h
}

func ProvideImageStudioHandler(imageStudioService *service.ImageStudioService) *ImageStudioHandler {
	return NewImageStudioHandler(imageStudioService)
}

func ProvideUsageHandler(
	usageService *service.UsageService,
	apiKeyService *service.APIKeyService,
	opsService *service.OpsService,
	settingService *service.SettingService,
	channelService *service.ChannelService,
	claimService *service.EmptyResponseClaimService,
) *UsageHandler {
	h := NewUsageHandler(usageService, apiKeyService, opsService, settingService, channelService)
	h.SetEmptyResponseClaimService(claimService)
	return h
}

func ProvideAdminUsageHandler(
	usageService *service.UsageService,
	apiKeyService *service.APIKeyService,
	adminService service.AdminService,
	cleanupService *service.UsageCleanupService,
	claimService *service.EmptyResponseClaimAdminService,
) *admin.UsageHandler {
	h := admin.NewUsageHandler(usageService, apiKeyService, adminService, cleanupService)
	h.SetEmptyResponseClaimService(claimService)
	return h
}

// ProvidePublicGroupSyncService shares the display pricing catalog with sync.
func ProvidePublicGroupSyncService(
	groups service.GroupRepository,
	channels service.ChannelRepository,
	accounts service.AccountRepository,
	pricing *service.PricingService,
	defaults *service.CategoryDefaultGroupService,
	resolver *service.ModelPricingResolver,
) *service.PublicGroupSyncService {
	svc := service.NewPublicGroupSyncService(groups, channels, accounts, pricing)
	svc.SetCategoryDefaults(defaults, resolver)
	return svc
}

func ProvideDujiaoCredentialVerifier(authService *service.AuthService) DujiaoCredentialVerifier {
	return authService
}

// ProvideSystemHandler creates admin.SystemHandler with UpdateService
func ProvideSystemHandler(updateService *service.UpdateService, lockService *service.SystemOperationLockService) *admin.SystemHandler {
	return admin.NewSystemHandler(updateService, lockService)
}

// ProvideSettingHandler creates SettingHandler with version from BuildInfo
func ProvideSettingHandler(settingService *service.SettingService, buildInfo BuildInfo, notificationEmailService *service.NotificationEmailService) *SettingHandler {
	h := NewSettingHandler(settingService, buildInfo.Version)
	h.SetNotificationEmailService(notificationEmailService)
	return h
}

// ProvideAdminSettingHandler creates admin.SettingHandler with notification template APIs.
func ProvideAdminSettingHandler(settingService *service.SettingService, emailService *service.EmailService, turnstileService *service.TurnstileService, aliyunCaptchaService *service.AliyunCaptchaService, opsService *service.OpsService, paymentConfigService *service.PaymentConfigService, paymentService *service.PaymentService, userAttributeService *service.UserAttributeService, notificationEmailService *service.NotificationEmailService, totpService *service.TotpService, userService *service.UserService) *admin.SettingHandler {
	h := admin.NewSettingHandler(settingService, emailService, turnstileService, opsService, paymentConfigService, paymentService, userAttributeService)
	h.SetNotificationEmailService(notificationEmailService)
	h.SetAliyunCaptchaService(aliyunCaptchaService)
	h.SetStepUpDeps(totpService, userService)
	return h
}

// ProvideHandlers creates the Handlers struct
func ProvideHandlers(
	authHandler *AuthHandler,
	userHandler *UserHandler,
	mcpOAuthHandler *MCPOAuthHandler,
	apiKeyHandler *APIKeyHandler,
	userCustomGroupHandler *UserCustomGroupHandler,
	usageHandler *UsageHandler,
	redeemHandler *RedeemHandler,
	subscriptionHandler *SubscriptionHandler,
	announcementHandler *AnnouncementHandler,
	channelMonitorUserHandler *ChannelMonitorUserHandler,
	channelMonitorV2Handler *ChannelMonitorV2Handler,
	adminHandlers *AdminHandlers,
	gatewayHandler *GatewayHandler,
	openaiGatewayHandler *OpenAIGatewayHandler,
	settingHandler *SettingHandler,
	totpHandler *TotpHandler,
	passkeyHandler *PasskeyHandler,
	paymentHandler *PaymentHandler,
	paymentWebhookHandler *PaymentWebhookHandler,
	availableChannelHandler *AvailableChannelHandler,
	checkinHandler *CheckinHandler,
	onsiteSupportHandler *OnsiteSupportHandler,
	imageStudioHandler *ImageStudioHandler,
	modelPlazaHandler *ModelPlazaHandler,
	modelStatusHandler *ModelStatusHandler,
	asyncImageHandler *AsyncImageHandler,
	batchImageHandler *BatchImageHandler,
	lotteryHandler *LotteryHandler,
	adminLotteryHandler *admin.LotteryHandler,
	releaseNotesHandler *ReleaseNotesHandler,
	invoiceHandler *InvoiceHandler,
	internalDujiaoAuthHandler *InternalDujiaoAuthHandler,
	publicGroupSyncHandler *PublicGroupSyncHandler,
	_ *service.IdempotencyCoordinator,
	_ *service.IdempotencyCleanupService,
	_ *service.OpenAIQuotaAutoResetService,
) *Handlers {
	handlers := &Handlers{
		Auth:               authHandler,
		User:               userHandler,
		APIKey:             apiKeyHandler,
		UserCustomGroup:    userCustomGroupHandler,
		Usage:              usageHandler,
		Redeem:             redeemHandler,
		Subscription:       subscriptionHandler,
		Announcement:       announcementHandler,
		ChannelMonitor:     channelMonitorUserHandler,
		ChannelMonitorV2:   channelMonitorV2Handler,
		Admin:              adminHandlers,
		Gateway:            gatewayHandler,
		OpenAIGateway:      openaiGatewayHandler,
		Setting:            settingHandler,
		Totp:               totpHandler,
		Passkey:            passkeyHandler,
		Payment:            paymentHandler,
		PaymentWebhook:     paymentWebhookHandler,
		AvailableChannel:   availableChannelHandler,
		Checkin:            checkinHandler,
		OnsiteSupport:      onsiteSupportHandler,
		ImageStudio:        imageStudioHandler,
		ModelPlaza:         modelPlazaHandler,
		ModelStatus:        modelStatusHandler,
		AsyncImage:         asyncImageHandler,
		BatchImage:         batchImageHandler,
		Lottery:            lotteryHandler,
		InternalDujiaoAuth: internalDujiaoAuthHandler,
		PublicGroupSync:    publicGroupSyncHandler,
		MCPOAuth:           mcpOAuthHandler,
		ReleaseNotes:       releaseNotesHandler,
		Invoice:            invoiceHandler,
	}
	if handlers.Admin != nil {
		handlers.Admin.Lottery = adminLotteryHandler
	}
	return handlers
}

// ProviderSet is the Wire provider set for all handlers
var ProviderSet = wire.NewSet(
	// Top-level handlers
	NewAuthHandler,
	NewUserHandler,
	NewMCPOAuthHandler,
	NewAPIKeyHandler,
	NewUserCustomGroupHandler,
	ProvideUsageHandler,
	NewRedeemHandler,
	NewSubscriptionHandler,
	NewAnnouncementHandler,
	NewChannelMonitorUserHandler,
	NewChannelMonitorV2Handler,
	ProvideGatewayHandler,
	ProvideOpenAIGatewayHandler,
	NewTotpHandler,
	NewPasskeyHandler,
	ProvideSettingHandler,
	NewPaymentHandler,
	NewPaymentWebhookHandler,
	NewAvailableChannelHandler,
	NewCheckinHandler,
	NewOnsiteSupportHandler,
	ProvideImageStudioHandler,
	NewLotteryHandler,
	NewReleaseNotesHandler,
	NewInvoiceHandler,
	NewModelPlazaHandler,
	NewModelStatusHandler,
	NewAsyncImageHandler,
	ProvideBatchImageHandler,
	ProvideDujiaoCredentialVerifier,
	NewInternalDujiaoAuthHandler,
	ProvidePublicGroupSyncService,
	NewPublicGroupSyncHandler,

	// Admin handlers
	admin.NewDashboardHandler,
	admin.NewUserHandler,
	admin.NewUserSupportHandler,
	admin.NewModelProbeHandler,
	admin.NewQQModelMonitorHandler,
	admin.NewChannelAcceptanceHandler,
	wire.Bind(new(service.ModelProbeGateway), new(*GatewayHandler)),
	admin.NewAdminWorkbenchAccessHandler,
	admin.NewGroupHandlerWithAccountExclusions,
	admin.NewSystemCustomGroupHandler,
	admin.NewCategoryDefaultGroupHandler,
	admin.ProvideAccountHandler,
	admin.NewAnnouncementHandler,
	admin.NewDataManagementHandler,
	admin.NewBackupHandler,
	admin.NewOAuthHandler,
	admin.NewOpenAIOAuthHandler,
	admin.NewGeminiOAuthHandler,
	admin.NewAntigravityOAuthHandler,
	admin.NewGrokOAuthHandler,
	admin.NewCNProviderHandler,
	admin.NewProxyHandler,
	admin.NewRedeemHandler,
	admin.NewSubAdminCommissionHandler,
	admin.NewPromoHandler,
	ProvideAdminSettingHandler,
	admin.NewOpsHandler,
	ProvideSystemHandler,
	admin.NewSubscriptionHandler,
	ProvideAdminUsageHandler,
	admin.NewUserAttributeHandler,
	admin.NewErrorPassthroughHandler,
	admin.NewTLSFingerprintProfileHandler,
	admin.NewPluginHandler,
	admin.NewAdminAPIKeyHandler,
	admin.NewScheduledTestHandler,
	admin.NewChannelHandler,
	admin.NewChannelMonitorHandler,
	admin.NewChannelMonitorRequestTemplateHandler,
	admin.NewContentModerationHandler,
	admin.NewPaymentHandler,
	admin.NewAffiliateHandler,
	admin.NewComplianceHandler,
	admin.NewCheckinHandler,
	admin.NewAuditLogHandler,
	admin.NewLotteryHandler,
	admin.NewReleaseNotesHandler,
	admin.NewInvoiceHandler,

	// AdminHandlers and Handlers constructors
	ProvideAdminHandlers,
	ProvideHandlers,
)
