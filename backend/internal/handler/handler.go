package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/securityaudit"
)

// AdminHandlers contains all admin-related HTTP handlers
type AdminHandlers struct {
	Dashboard              *admin.DashboardHandler
	User                   *admin.UserHandler
	UserSupport            *admin.UserSupportHandler
	ModelProbe             *admin.ModelProbeHandler
	QQModelMonitor         *admin.QQModelMonitorHandler
	ChannelAcceptance      *admin.ChannelAcceptanceHandler
	WorkbenchAccess        *admin.AdminWorkbenchAccessHandler
	Group                  *admin.GroupHandler
	SystemCustomGroup      *admin.SystemCustomGroupHandler
	CategoryDefaultGroup   *admin.CategoryDefaultGroupHandler
	Account                *admin.AccountHandler
	Announcement           *admin.AnnouncementHandler
	DataManagement         *admin.DataManagementHandler
	Backup                 *admin.BackupHandler
	OAuth                  *admin.OAuthHandler
	OpenAIOAuth            *admin.OpenAIOAuthHandler
	GeminiOAuth            *admin.GeminiOAuthHandler
	AntigravityOAuth       *admin.AntigravityOAuthHandler
	GrokOAuth              *admin.GrokOAuthHandler
	CNProvider             *admin.CNProviderHandler
	Proxy                  *admin.ProxyHandler
	Redeem                 *admin.RedeemHandler
	SubAdminCommission     *admin.SubAdminCommissionHandler
	Promo                  *admin.PromoHandler
	Setting                *admin.SettingHandler
	Ops                    *admin.OpsHandler
	System                 *admin.SystemHandler
	Subscription           *admin.SubscriptionHandler
	Usage                  *admin.UsageHandler
	UserAttribute          *admin.UserAttributeHandler
	ErrorPassthrough       *admin.ErrorPassthroughHandler
	TLSFingerprintProfile  *admin.TLSFingerprintProfileHandler
	Plugin                 *admin.PluginHandler
	APIKey                 *admin.AdminAPIKeyHandler
	ScheduledTest          *admin.ScheduledTestHandler
	Channel                *admin.ChannelHandler
	ChannelMonitor         *admin.ChannelMonitorHandler
	ChannelMonitorTemplate *admin.ChannelMonitorRequestTemplateHandler
	ContentModeration      *admin.ContentModerationHandler
	PromptAudit            *securityaudit.PromptAdminHandler
	Payment                *admin.PaymentHandler
	Affiliate              *admin.AffiliateHandler
	Compliance             *admin.ComplianceHandler
	Checkin                *admin.CheckinHandler
	AuditLog               *admin.AuditLogHandler
	Lottery                *admin.LotteryHandler
	Invoice                *admin.InvoiceHandler
	ReleaseNotes           *admin.ReleaseNotesHandler
}

// Handlers contains all HTTP handlers
type Handlers struct {
	Auth               *AuthHandler
	User               *UserHandler
	APIKey             *APIKeyHandler
	UserCustomGroup    *UserCustomGroupHandler
	Usage              *UsageHandler
	Redeem             *RedeemHandler
	Subscription       *SubscriptionHandler
	Announcement       *AnnouncementHandler
	ChannelMonitor     *ChannelMonitorUserHandler
	ChannelMonitorV2   *ChannelMonitorV2Handler
	Admin              *AdminHandlers
	Gateway            *GatewayHandler
	OpenAIGateway      *OpenAIGatewayHandler
	Setting            *SettingHandler
	Totp               *TotpHandler
	Passkey            *PasskeyHandler
	Payment            *PaymentHandler
	PaymentWebhook     *PaymentWebhookHandler
	AvailableChannel   *AvailableChannelHandler
	Checkin            *CheckinHandler
	OnsiteSupport      *OnsiteSupportHandler
	ImageStudio        *ImageStudioHandler
	ModelPlaza         *ModelPlazaHandler
	ModelStatus        *ModelStatusHandler
	AsyncImage         *AsyncImageHandler
	BatchImage         *BatchImageHandler
	Lottery            *LotteryHandler
	InternalDujiaoAuth *InternalDujiaoAuthHandler
	PublicGroupSync    *PublicGroupSyncHandler
	MCPOAuth           *MCPOAuthHandler
	ReleaseNotes       *ReleaseNotesHandler
	Invoice            *InvoiceHandler
}

// BuildInfo contains build-time information
type BuildInfo struct {
	Version      string
	Commit       string
	BuildType    string // "source" for manual builds, "release" for CI builds
	ReleaseNotes string
}
