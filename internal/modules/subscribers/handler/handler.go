package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"pmt-technical/internal/modules/subscribers"
	"pmt-technical/internal/pagination"
)

type Handler struct {
	useCase *subscribers.UseCase
}

func NewHandler(useCase *subscribers.UseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) GetByID(c *gin.Context) {
	subscriber, err := h.useCase.GetByID(c.Request.Context(), c.Param("id"))

	switch {
	case errors.Is(err, subscribers.ErrInvalidSubscriberID):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, subscribers.ErrSubscriberNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "subscriber not found"})
	case err != nil:
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not retrieve subscriber"})
	default:
		c.JSON(http.StatusOK, newSubscriberResponse(subscriber))
	}
}

func (h *Handler) GetAll(c *gin.Context) {
	query := ListSubscribersQuery{Page: pagination.DefaultPage, Limit: pagination.DefaultLimit}
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page and limit must be integers"})
		return
	}

	records, total, err := h.useCase.GetAll(c.Request.Context(), query.Page, query.Limit)
	if errors.Is(err, subscribers.ErrInvalidPagination) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not retrieve subscribers"})
		return
	}

	items := make([]SubscriberResponse, 0, len(records))
	for _, subscriber := range records {
		items = append(items, newSubscriberResponse(subscriber))
	}
	c.JSON(http.StatusOK, ListSubscribersResponse{
		Items: items,
		Page:  query.Page,
		Limit: query.Limit,
		Total: total,
	})
}
