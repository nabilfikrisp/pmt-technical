package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"pmt-technical/internal/modules/subscribers"
	"pmt-technical/internal/modules/usages"
	"pmt-technical/internal/pagination"
)

type Handler struct {
	useCase *usages.UseCase
}

func NewHandler(useCase *usages.UseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Create(c *gin.Context) {
	request, err := decodeCreateUsageRequest(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "expected JSON with subscriberId and integer values for callMinutes, smsCount, and dataUsageMB",
		})
		return
	}

	record, err := h.useCase.Create(c.Request.Context(), usages.Usage{
		SubscriberID: request.SubscriberID,
		CallMinutes:  *request.CallMinutes,
		SMSCount:     *request.SMSCount,
		DataUsageMB:  *request.DataUsageMB,
	})
	switch {
	case errors.Is(err, usages.ErrInvalidUsage):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, subscribers.ErrSubscriberNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case err != nil:
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not record usage"})
	default:
		c.JSON(http.StatusCreated, newUsageResponse(record))
	}
}

func (h *Handler) List(c *gin.Context) {
	query := ListUsagesQuery{Page: pagination.DefaultPage, Limit: pagination.DefaultLimit}
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page and limit must be integers"})
		return
	}

	records, total, err := h.useCase.List(c.Request.Context(), query.SubscriberID, query.Page, query.Limit)
	if errors.Is(err, pagination.ErrInvalid) || errors.Is(err, subscribers.ErrInvalidSubscriberID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not retrieve usages"})
		return
	}

	items := make([]UsageResponse, 0, len(records))
	for _, record := range records {
		items = append(items, newUsageResponse(record))
	}
	c.JSON(http.StatusOK, ListUsagesResponse{
		Items: items,
		Page:  query.Page,
		Limit: query.Limit,
		Total: total,
	})
}
