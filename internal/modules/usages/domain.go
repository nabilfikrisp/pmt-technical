package usages

import "time"

type Usage struct {
	SubscriberID string
	CallMinutes  int
	SMSCount     int
	DataUsageMB  int
	Timestamp    time.Time
}
