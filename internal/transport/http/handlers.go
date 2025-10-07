package http

import (
	"github.com/wb-go/wbf/ginext"
	"net/http"
	"notification-service/internal/usecase/notification"
)

type NotificationHandler struct {
	Service *notification.Service
}

func NewNotificationHandler(service *notification.Service) *NotificationHandler {
	return &NotificationHandler{service}
}

// CreateNotification POST /notify - create notification
func (h *NotificationHandler) CreateNotification(c *ginext.Context) {
	var req notification.Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}

	noti, err := h.Service.CreateNotification(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, noti)
}

// GetNotification GET /notify/:id - get notification
func (h *NotificationHandler) GetNotification(c *ginext.Context) {
	id := c.Param("id")
	noti, err := h.Service.GetNotification(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, ginext.H{"error": "Notification not found"})
		return
	}

	c.JSON(http.StatusOK, noti)
}

// DeleteNotification DELETE /notify/:id - cancel planned notification
func (h *NotificationHandler) DeleteNotification(c *ginext.Context) {
	id := c.Param("id")
	err := h.Service.DeleteNotification(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
