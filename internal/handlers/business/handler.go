package handlers

import (
	"net/http"
	"github.com/labstack/echo/v4"
	"github.com/openvibely/openvibely/internal/business"
)

type BusinessHandler struct {
	service *business.Service
}

func NewBusinessHandler(s *business.Service) *BusinessHandler {
	return &BusinessHandler{service: s}
}

func (h *BusinessHandler) HandleGetTransactions(c echo.Context) error {
	return c.JSON(http.StatusOK, []string{})
}
