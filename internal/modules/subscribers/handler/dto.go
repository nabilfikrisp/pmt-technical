package handler

import (
	"time"

	"pmt-technical/internal/modules/subscribers"
)

type ListSubscribersQuery struct {
	Page  int `form:"page"`
	Limit int `form:"limit"`
}

type SubscriberResponse struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Plan           string `json:"plan"`
	ActivationDate string `json:"activationDate"`
}

type ListSubscribersResponse struct {
	Items []SubscriberResponse `json:"items"`
	Page  int                  `json:"page"`
	Limit int                  `json:"limit"`
	Total int                  `json:"total"`
}

func newSubscriberResponse(subscriber subscribers.Subscriber) SubscriberResponse {
	return SubscriberResponse{
		ID:             subscriber.ID,
		Name:           subscriber.Name,
		Plan:           string(subscriber.Plan),
		ActivationDate: subscriber.ActivationDate.Format(time.DateOnly),
	}
}
