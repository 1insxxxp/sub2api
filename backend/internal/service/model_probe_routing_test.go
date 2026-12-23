//go:build unit

package service

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestModelProbeCompositeRouteDoesNotLosePrivateTarget(t *testing.T) {
	repo := &compositeRouteRepoStubForAdmin{routes: []CompositeModelRoute{{ID: 1, GroupID: 7, Enabled: true, MatchType: CompositeRouteMatchExact, PublicModel: "public-model", TargetPlatform: PlatformGemini, UpstreamModel: "private-model", Endpoint: CompositeRouteEndpointGemini}}}
	svc := &GatewayService{compositeResolver: NewCompositeRouteResolver(repo)}
	ctx, platform, model, endpoint, err := svc.ResolveModelProbeRoute(context.Background(), &Group{ID: 7, Platform: PlatformComposite}, "public-model")
	require.NoError(t, err)
	require.Equal(t, PlatformGemini, platform)
	require.Equal(t, "private-model", model)
	require.Equal(t, CompositeRouteEndpointGemini, endpoint)
	got, ok := ResolvedUpstreamModelFromContext(ctx)
	require.True(t, ok)
	require.Equal(t, "private-model", got)
}
func TestModelProbeConflictingEndpointRoutesAreUnsupported(t *testing.T) {
	repo := &compositeRouteRepoStubForAdmin{routes: []CompositeModelRoute{
		{ID: 1, GroupID: 7, Enabled: true, MatchType: CompositeRouteMatchExact, PublicModel: "public-model", TargetPlatform: PlatformGemini, UpstreamModel: "gemini-private", Endpoint: CompositeRouteEndpointGemini},
		{ID: 2, GroupID: 7, Enabled: true, MatchType: CompositeRouteMatchExact, PublicModel: "public-model", TargetPlatform: PlatformOpenAI, UpstreamModel: "gpt-private", Endpoint: CompositeRouteEndpointResponses}}}
	svc := &GatewayService{compositeResolver: NewCompositeRouteResolver(repo)}
	_, _, _, _, err := svc.ResolveModelProbeRoute(context.Background(), &Group{ID: 7, Platform: PlatformComposite}, "public-model")
	require.ErrorIs(t, err, ErrModelProbeUnsupported)
}

func TestModelProbeCompositeAccountPoolKeepsPublicModelForSelection(t *testing.T) {
	resolver := NewCompositeRouteResolver(nil)
	resolver.SetModelOwnershipResolver(func(context.Context, int64, string) (CompositeModelOwnership, error) {
		return CompositeModelOwnership{
			CandidatePlatforms: []string{PlatformGemini, PlatformOpenAI},
		}, nil
	})
	svc := &GatewayService{compositeResolver: resolver}

	ctx, platform, model, endpoint, err := svc.ResolveModelProbeRoute(
		context.Background(),
		&Group{ID: 7, Platform: PlatformComposite},
		"public-model",
	)
	require.NoError(t, err)
	require.Empty(t, platform, "account-pool routing must remain platform-neutral")
	require.Equal(t, "public-model", model, "probe selection must filter accounts by the public model")
	require.Equal(t, CompositeRouteEndpointAny, endpoint)
	require.True(t, GenericCompositePoolActive(ctx))
	require.Equal(t, []string{PlatformGemini, PlatformOpenAI}, CompositeCandidatePlatformsFromContext(ctx))
	_, ok := ResolvedUpstreamModelFromContext(ctx)
	require.False(t, ok, "account-pool routing must not rewrite the request model")
}
