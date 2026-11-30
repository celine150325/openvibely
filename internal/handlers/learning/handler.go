package handlers

import (
	"net/http"
	"github.com/labstack/echo/v4"
	"github.com/openvibely/openvibely/internal/learning"
)

type LearningHandler struct {
	service *learning.Service
}

func NewLearningHandler(s *learning.Service) *LearningHandler {
	return &LearningHandler{service: s}
}

func (h *LearningHandler) HandleGetModules(c echo.Context) error {
	modules, err := h.service.GetModules(c.Request().Context())
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, modules)
}
