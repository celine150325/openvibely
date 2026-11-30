package handlers

import (
	"net/http"
	"github.com/labstack/echo/v4"
	"github.com/openvibely/openvibely/internal/coach"
)

type CoachHandler struct {
	service *coach.Service
}

func NewCoachHandler(s *coach.Service) *CoachHandler {
	return &CoachHandler{service: s}
}

func (h *CoachHandler) HandleChat(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"response": "ok"})
}
