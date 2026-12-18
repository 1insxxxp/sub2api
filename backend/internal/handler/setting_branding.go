package handler

import (
	"bytes"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

func (h *SettingHandler) getPublicLogo(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	digest := c.Query("v")
	decoded, err := hex.DecodeString(digest)
	if err != nil || len(decoded) != 32 {
		response.NotFound(c, "Site logo not found")
		return
	}
	logo, err := h.settingService.GetPublicLogo(c.Request.Context(), c.Query("variant"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if logo.Digest != digest {
		// An open page may still refer to the previous branding version.
		// Redirect without caching instead of serving new bytes under its old hash.
		target, parseErr := url.Parse(logo.URL)
		if parseErr != nil || !(target.Scheme == "https" || target.Scheme == "http" || (target.Scheme == "" && strings.HasPrefix(logo.URL, "/"))) {
			response.NotFound(c, "Site logo not found")
			return
		}
		c.Redirect(http.StatusTemporaryRedirect, logo.URL)
		return
	}
	c.Header("Content-Type", logo.ContentType)
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Header("ETag", `"`+logo.Digest+`"`)
	c.Header("X-Content-Type-Options", "nosniff")
	if logo.ContentType == "image/svg+xml" {
		c.Header("Content-Security-Policy", "default-src 'none'; img-src data:; font-src data:; style-src 'unsafe-inline'; sandbox")
	}
	http.ServeContent(c.Writer, c.Request, "logo", time.Time{}, bytes.NewReader(logo.Data))
}
