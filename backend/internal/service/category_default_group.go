package service

import (
	"context"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/xai"
)

// CategoryDefaultCategories is the fixed set of selectable default-entry categories.
var CategoryDefaultCategories = []string{"anthropic", "openai", "gemini", "grok", "domestic", "other"}

var (
	ErrCategoryDefaultNotFound            = infraerrors.NotFound("CATEGORY_DEFAULT_NOT_FOUND", "分类默认分组不存在")
	ErrCategoryDefaultInvalidCategory     = infraerrors.BadRequest("CATEGORY_DEFAULT_INVALID_CATEGORY", "当前分类暂不支持默认分组")
	ErrCategoryDefaultInvalidSource       = infraerrors.BadRequest("CATEGORY_DEFAULT_INVALID_SOURCE", "请选择同分类中已启用的普通余额分组")
	ErrCategoryDefaultUnboundedSource     = infraerrors.BadRequest("CATEGORY_DEFAULT_UNBOUNDED_SOURCE", "请先为来源分组配置明确的模型映射或精确模型白名单")
	ErrCategoryDefaultModelConflict       = infraerrors.Conflict("CATEGORY_DEFAULT_MODEL_CONFLICT", "来源分组存在重名模型，请联系管理员调整模型调用名")
	ErrCategoryDefaultStalePreview        = infraerrors.Conflict("CATEGORY_DEFAULT_STALE_PREVIEW", "配置已变更，请重新预览后再保存")
	ErrCategoryDefaultPendingSync         = infraerrors.ServiceUnavailable("CATEGORY_DEFAULT_PENDING_SYNC", "当前模型的路由配置正在生效，请稍后重试")
	ErrCategoryDefaultModelNotAllowed     = infraerrors.Forbidden("CATEGORY_DEFAULT_MODEL_NOT_ALLOWED", "该模型尚未发布或无权通过分类默认分组访问")
	ErrCategoryDefaultNoCapacity          = infraerrors.ServiceUnavailable("CATEGORY_DEFAULT_NO_CAPACITY", "该模型当前暂无可用服务账号，请稍后重试")
	ErrCategoryDefaultSourceUnavailable   = infraerrors.ServiceUnavailable("CATEGORY_DEFAULT_SOURCE_UNAVAILABLE", "当前模型的来源暂不可用，请稍后重试")
	ErrCategoryDefaultEndpointUnsupported = infraerrors.New(501, "CATEGORY_DEFAULT_ENDPOINT_UNSUPPORTED", "此接口请使用具体分组调用")
)

type CategoryDefaultPublishedModel struct {
	PublicModel   string `json:"public_model"`
	SourceGroupID int64  `json:"source_group_id"`
	SourceModel   string `json:"source_model"`
	Fingerprint   string `json:"fingerprint"`
	// Platforms is derived from the current declaration, never from user input.
	Platforms    []string `json:"-"`
	GeminiNative bool     `json:"-"`
}

type CategoryDefaultGroupConfig struct {
	GroupID            int64                              `json:"group_id"`
	Category           string                             `json:"category"`
	Name               string                             `json:"name"`
	Enabled            bool                               `json:"enabled"`
	Revision           int64                              `json:"revision"`
	SourceGroupIDs     []int64                            `json:"source_group_ids"`
	Models             []CategoryDefaultPublishedModel    `json:"models"`
	ModelsCount        int                                `json:"models_count"`
	InvalidatedModels  []string                           `json:"invalidated_models,omitempty"`
	Conflicts          []CategoryDefaultModelConflict     `json:"conflicts,omitempty"`
	UnavailableSources []CategoryDefaultUnavailableSource `json:"unavailable_sources,omitempty"`
}

type CategoryDefaultUnavailableSource struct {
	SourceGroupID int64  `json:"source_group_id"`
	Reason        string `json:"reason"`
}

// Snapshot reads the saved association boundary and all declarations in one
// read-only transaction. Additional sources are for a save preview only; they
// never become authorized until Publish commits the association.
type CategoryDefaultSnapshotRequest struct {
	Category                 string
	GroupID                  int64
	AdditionalSourceGroupIDs []int64
	IncludeHistory           bool
}

type CategoryDefaultCatalogSnapshot struct {
	Config  *CategoryDefaultGroupConfig
	Sources []CategoryDefaultSourceSnapshot
}

// SourceSnapshot contains local configuration only. It must not probe upstreams
// or discard declarations merely because an account is temporarily limited.
type CategoryDefaultSourceSnapshot struct {
	Group              *Group
	Accounts           []Account
	Routes             []CompositeModelRoute
	Channel            *Channel
	DeclarationEpoch   int64
	GrokMappingOptions *xai.ModelMappingOptions
}

type CategoryDefaultSourceCandidate struct {
	Group         *Group   `json:"-"`
	Models        []string `json:"models"`
	ModelsCount   int      `json:"models_count"`
	InvalidReason string   `json:"invalid_reason,omitempty"`
}

type CategoryDefaultModelConflict struct {
	PublicModel      string   `json:"public_model"`
	SourceGroupIDs   []int64  `json:"source_group_ids"`
	SourceGroupNames []string `json:"source_group_names"`
}

type CategoryDefaultGroupPreview struct {
	Category       string                          `json:"category"`
	Revision       int64                           `json:"revision"`
	PreviewHash    string                          `json:"preview_hash"`
	SourceGroupIDs []int64                         `json:"source_group_ids"`
	Added          []CategoryDefaultPublishedModel `json:"added"`
	Modified       []CategoryDefaultPublishedModel `json:"modified"`
	Removed        []CategoryDefaultPublishedModel `json:"removed"`
	Unchanged      []CategoryDefaultPublishedModel `json:"unchanged"`
	Conflicts      []CategoryDefaultModelConflict  `json:"conflicts"`
	ModelsCount    int                             `json:"models_count"`
}

type CategoryDefaultGroupApplyRequest struct {
	SourceGroupIDs   []int64 `json:"source_group_ids"`
	ExpectedRevision int64   `json:"expected_revision"`
	PreviewHash      string  `json:"preview_hash"`
}

type CategoryDefaultModelRoute struct {
	EntryGroupID int64
	SourceGroup  *Group
	PublicModel  string
	SourceModel  string
	GeminiNative bool
}

// Validation runs inside the publish transaction against freshly loaded
// source declarations, so a preview cannot authorize a stale client manifest.
type CategoryDefaultPublishValidator func(*CategoryDefaultGroupConfig, []CategoryDefaultSourceSnapshot) ([]CategoryDefaultPublishedModel, error)

type CategoryDefaultGroupRepository interface {
	Snapshot(context.Context, CategoryDefaultSnapshotRequest) (*CategoryDefaultCatalogSnapshot, error)
	List(context.Context) ([]CategoryDefaultGroupConfig, error)
	Get(context.Context, string) (*CategoryDefaultGroupConfig, error)
	GetByGroupID(context.Context, int64) (*CategoryDefaultGroupConfig, error)
	Sources(context.Context, []int64) ([]CategoryDefaultSourceSnapshot, error)
	CandidateSources(context.Context, string) ([]CategoryDefaultSourceSnapshot, error)
	Publish(context.Context, string, []int64, int64, CategoryDefaultPublishValidator) (*CategoryDefaultGroupConfig, error)
	SetStatus(context.Context, string, bool) (*CategoryDefaultGroupConfig, error)
}
