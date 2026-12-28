package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type ReleaseNotesHandler struct{ service *service.ReleaseNotesService }

func NewReleaseNotesHandler(releaseNotesService *service.ReleaseNotesService) *ReleaseNotesHandler {
	return &ReleaseNotesHandler{service: releaseNotesService}
}

func (h *ReleaseNotesHandler) ListPublished(c *gin.Context) {
	items, err := h.service.ListPublished(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}
