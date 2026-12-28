package admin

import (
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestInvoiceAndReleaseNotesReviewRequireSuperAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name   string
		handle gin.HandlerFunc
	}{
		{name: "invoice review", handle: NewInvoiceHandler(nil).List},
		{name: "release note review", handle: NewReleaseNotesHandler(nil).List},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest("GET", "/", nil)
			ctx.Set(string(middleware.ContextKeyUserRole), service.RoleSubAdmin)

			tt.handle(ctx)

			require.Equal(t, 403, recorder.Code)
		})
	}
}
