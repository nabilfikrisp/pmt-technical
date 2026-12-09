package handler

import (
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/gin-gonic/gin/binding"

	"pmt-technical/internal/modules/usages"
)

type CreateUsageRequest struct {
	SubscriberID string `json:"subscriberId" binding:"required"`
	CallMinutes  *int   `json:"callMinutes"  binding:"required"`
	SMSCount     *int   `json:"smsCount"     binding:"required"`
	DataUsageMB  *int   `json:"dataUsageMB"  binding:"required"`
}

func decodeCreateUsageRequest(body io.Reader) (CreateUsageRequest, error) {
	var request CreateUsageRequest
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(&request); err != nil {
		return CreateUsageRequest{}, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return CreateUsageRequest{}, errors.New("expected a single JSON object")
	}
	return request, binding.Validator.ValidateStruct(&request)
}

type UsageResponse struct {
	SubscriberID string    `json:"subscriberId"`
	CallMinutes  int       `json:"callMinutes"`
	SMSCount     int       `json:"smsCount"`
	DataUsageMB  int       `json:"dataUsageMB"`
	Timestamp    time.Time `json:"timestamp"`
}

type ListUsagesResponse struct {
	Items []UsageResponse `json:"items"`
}

func newUsageResponse(record usages.Usage) UsageResponse {
	return UsageResponse{
		SubscriberID: record.SubscriberID,
		CallMinutes:  record.CallMinutes,
		SMSCount:     record.SMSCount,
		DataUsageMB:  record.DataUsageMB,
		Timestamp:    record.Timestamp,
	}
}
