package handler

import "github.com/gin-gonic/gin"

func (h *Handler) RegisterRoutes(routes gin.IRoutes) {
	routes.POST("/usages", h.Create)
	routes.GET("/usages", h.List)
}
