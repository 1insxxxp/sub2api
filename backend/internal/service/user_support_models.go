package service

import (
	"context"
	"sort"
	"strings"
	"time"
)

type userSupportModelSources interface {
	Sources(context.Context, []int64) ([]CategoryDefaultSourceSnapshot, error)
}

func ProvideUserSupportService(repo UserSupportRepository, billingCache *BillingCacheService, apiKeys *APIKeyService, sources CategoryDefaultGroupRepository) *UserSupportService {
	s := NewUserSupportService(repo, billingCache, apiKeys)
	s.modelSources = sources
	return s
}

func safeUserSupportModel(value string) bool {
	// Public model IDs may contain a product prefix, never filesystem roots or traversal.
	for _, part := range strings.Split(value, "/") {
		if part == "" || part == "." || part == ".." || part == "~" {
			return false
		}
	}
	return value != "" && len(value) <= 256 && !strings.ContainsAny(value, "*?\\%#<>&=\"':") &&
		PublicUserSupportGroupName(value) == value
}

type userSupportModelCatalog map[int64]map[string]bool

func (s *UserSupportService) userSupportModelFilter(ctx context.Context, userID int64, model string) (UserSupportModelFilter, userSupportModelCatalog, error) {
	filter := UserSupportModelFilter{Model: model}
	if model == "" || PublicUserSupportModel(model) != "unknown" {
		return filter, nil, nil
	}
	history, err := s.repo.ListModelContexts(ctx, userID, model)
	if err != nil {
		return filter, nil, err
	}
	catalog, err := s.supportModelCatalog(ctx, history)
	if err != nil {
		return filter, nil, err
	}
	// Custom aliases are visible only in the groups that declare them. Scope
	// the SQL query before its limit so hidden groups cannot crowd out matches.
	filter.GroupIDs = catalog.groupsForModel(model)
	return filter, catalog, nil
}

func (s *UserSupportService) userSupportModelOptions(ctx context.Context, userID int64, usage []UserSupportUsageRecord, failures []UserSupportErrorRecord) ([]string, userSupportModelCatalog) {
	history, err := s.repo.ListModelContexts(ctx, userID, "")
	if err != nil {
		history = nil
	}
	// Rows and options are read independently: include the displayed evidence
	// if history is temporarily unavailable or a row was added between reads.
	for _, row := range usage {
		if row.ModelContext != nil {
			history = append(history, *row.ModelContext)
		}
	}
	for _, row := range failures {
		if row.ModelContext != nil {
			history = append(history, *row.ModelContext)
		}
	}
	catalog, _ := s.supportModelCatalog(ctx, history)
	if err != nil {
		return nil, catalog
	}
	return catalog.options(history), catalog
}

func (s *UserSupportService) supportModelCatalog(ctx context.Context, history []UserSupportModelContext) (userSupportModelCatalog, error) {
	catalog := userSupportModelCatalog{}
	if s.modelSources == nil {
		return catalog, nil
	}
	ids := map[int64]bool{}
	for _, c := range history {
		if c.GroupID > 0 && safeUserSupportModel(c.RequestedModel) && PublicUserSupportModel(c.RequestedModel) == "unknown" {
			ids[c.GroupID] = true
		}
	}
	if len(ids) == 0 {
		return catalog, nil
	}
	groupIDs := make([]int64, 0, len(ids))
	for id := range ids {
		groupIDs = append(groupIDs, id)
	}
	sort.Slice(groupIDs, func(i, j int) bool { return groupIDs[i] < groupIDs[j] })
	readCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	sources, err := s.modelSources.Sources(readCtx, groupIDs)
	if err != nil {
		return catalog, err
	}
	for _, source := range sources {
		if source.Group == nil || !ids[source.Group.ID] {
			continue
		}
		models, err := CategoryDefaultSourceDeclarations(source)
		if err != nil {
			continue
		}
		allowed := map[string]bool{}
		for _, model := range models {
			if safeUserSupportModel(model.PublicModel) {
				allowed[categoryDefaultModelKey(model.PublicModel)] = true
			}
		}
		catalog[source.Group.ID] = allowed
	}
	return catalog, nil
}

func (catalog userSupportModelCatalog) groupsForModel(model string) []int64 {
	groups := make([]int64, 0)
	key := categoryDefaultModelKey(model)
	for id, allowed := range catalog {
		if allowed[key] {
			groups = append(groups, id)
		}
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i] < groups[j] })
	return groups
}

func (catalog userSupportModelCatalog) options(history []UserSupportModelContext) []string {
	names := make([]string, 0)
	seen := make(map[string]bool)
	for _, row := range history {
		model := projectUserSupportModel("", &row, catalog)
		if model != "unknown" && !seen[model] {
			names = append(names, model)
			seen[model] = true
		}
	}
	sort.Strings(names)
	return names
}

func projectUserSupportModel(fallback string, evidence *UserSupportModelContext, catalog userSupportModelCatalog) string {
	if evidence == nil {
		return PublicUserSupportModel(fallback)
	}
	name := strings.TrimSpace(evidence.RequestedModel)
	if safeUserSupportModel(name) && catalog[evidence.GroupID][categoryDefaultModelKey(name)] {
		return name
	}
	// Missing requested_model never falls back to an internal or previously projected field.
	return PublicUserSupportModel(name)
}
