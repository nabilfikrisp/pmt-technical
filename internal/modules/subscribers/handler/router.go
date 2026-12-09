package handler

import "github.com/gin-gonic/gin"

func (h *Handler) RegisterRoutes(routes gin.IRoutes) {
	routes.GET("/subscribers", h.GetAll)
	routes.GET("/subscribers/:id", h.GetByID)
}
