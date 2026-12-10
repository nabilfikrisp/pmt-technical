package subscribers

import (
	"strings"
	"time"
	"unicode/utf8"
)

type Plan string

const (
	PlanBasic   Plan = "Basic"
	PlanPremium Plan = "Premium"
	PlanFamily  Plan = "Family"
)

type Subscriber struct {
	ID             string
	Name           string
	Plan           Plan
	ActivationDate time.Time
}

func ValidateIDEncoding(id string) error {
	if !utf8.ValidString(id) || strings.ContainsRune(id, '\x00') {
		return ErrInvalidSubscriberID
	}
	return nil
}
