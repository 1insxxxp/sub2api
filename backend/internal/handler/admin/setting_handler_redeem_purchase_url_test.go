package admin

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestUpdateSettingsRejectsRedeemPurchaseURLFromSubAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest("PUT", "/api/v1/admin/settings", strings.NewReader(`{"redeem_purchase_url":"https://codes.example"}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Set(string(middleware.ContextKeyUserRole), service.RoleSubAdmin)

	(&SettingHandler{}).UpdateSettings(ctx)

	require.Equal(t, 403, recorder.Code)
}
