package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"pmt-technical/internal/modules/usages"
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
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not record usage"})
	default:
		c.JSON(http.StatusCreated, newUsageResponse(record))
	}
}

func (h *Handler) List(c *gin.Context) {
	records, err := h.useCase.List(c.Request.Context(), c.Query("subscriberId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not retrieve usages"})
		return
	}

	items := make([]UsageResponse, 0, len(records))
	for _, record := range records {
		items = append(items, newUsageResponse(record))
	}
	c.JSON(http.StatusOK, ListUsagesResponse{Items: items})
}
