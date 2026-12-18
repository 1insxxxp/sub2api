//go:build unit

package handler

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSettingHandler_PublicLogoCaching(t *testing.T) {
	gin.SetMode(gin.TestMode)
	data := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>`)
	logo := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(data)
	repo := &settingHandlerPublicRepoStub{values: map[string]string{service.SettingKeySiteLogoLight: logo}}
	h := NewSettingHandler(service.NewSettingService(repo, &config.Config{}), "test")
	router := gin.New()
	router.GET("/api/v1/settings/public", h.GetPublicSettings)
	router.HEAD("/api/v1/settings/public", h.GetPublicSettings)
	assetURL := fmt.Sprintf("/api/v1/settings/public?asset=logo&variant=light&v=%x", sha256.Sum256([]byte(logo)))
	request := func(method, target, etag string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, target, nil)
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
		router.ServeHTTP(w, req)
		return w
	}
	first := request(http.MethodGet, assetURL, "")
	require.Equal(t, http.StatusOK, first.Code)
	require.Equal(t, "image/svg+xml", first.Header().Get("Content-Type"))
	require.Equal(t, data, first.Body.Bytes())
	require.Contains(t, first.Header().Get("Cache-Control"), "immutable")
	require.NotEmpty(t, first.Header().Get("ETag"))
	require.Equal(t, "nosniff", first.Header().Get("X-Content-Type-Options"))
	require.Contains(t, first.Header().Get("Content-Security-Policy"), "img-src data:")
	require.Contains(t, first.Header().Get("Content-Security-Policy"), "font-src data:")

	for _, etag := range []string{first.Header().Get("ETag"), "W/" + first.Header().Get("ETag"), `"other", ` + first.Header().Get("ETag"), "*"} {
		cached := request(http.MethodGet, assetURL, etag)
		require.Equal(t, http.StatusNotModified, cached.Code)
		require.Empty(t, cached.Body.String())
	}
	head := request(http.MethodHead, assetURL, "")
	require.Equal(t, http.StatusOK, head.Code)
	require.Empty(t, head.Body.String())
	require.Equal(t, first.Header().Get("Content-Length"), head.Header().Get("Content-Length"))
	rangeRequest := httptest.NewRequest(http.MethodGet, assetURL, nil)
	rangeRequest.Header.Set("Range", "bytes=0-3")
	rangeWriter := httptest.NewRecorder()
	router.ServeHTTP(rangeWriter, rangeRequest)
	require.Equal(t, http.StatusPartialContent, rangeWriter.Code)
	require.Equal(t, data[:4], rangeWriter.Body.Bytes())

	repo.values[service.SettingKeySiteLogoLight] = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2"/>`))
	updated := request(http.MethodGet, assetURL, "")
	require.Equal(t, http.StatusTemporaryRedirect, updated.Code)
	require.Contains(t, updated.Header().Get("Location"), "asset=logo&variant=light&v=")
	require.NotEqual(t, assetURL, updated.Header().Get("Location"))
	require.Equal(t, "no-store", updated.Header().Get("Cache-Control"))
	require.Equal(t, http.StatusOK, request(http.MethodGet, updated.Header().Get("Location"), "").Code)

	repo.values[service.SettingKeySiteLogoLight] = "https://example.com/logo.svg"
	external := request(http.MethodGet, assetURL, "")
	require.Equal(t, http.StatusTemporaryRedirect, external.Code)
	require.Equal(t, "https://example.com/logo.svg", external.Header().Get("Location"))

	delete(repo.values, service.SettingKeySiteLogoLight)
	missing := request(http.MethodGet, assetURL, "")
	require.Equal(t, http.StatusNotFound, missing.Code)
	require.Equal(t, "no-store", missing.Header().Get("Cache-Control"))
}

func TestSettingHandler_PublicLogoRejectsInvalidSelectors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewSettingHandler(service.NewSettingService(&settingHandlerPublicRepoStub{}, &config.Config{}), "test")
	for _, query := range []string{"asset=logo", "asset=logo&variant=light&v=invalid", "asset=logo&variant=secret&v=" + strings.Repeat("a", 64)} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/settings/public?"+query, nil)
		h.GetPublicSettings(c)
		require.Equal(t, http.StatusNotFound, w.Code)
		require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	}
}
