package usages

import "time"

type Usage struct {
	SubscriberID string
	CallMinutes  int
	SMSCount     int
	DataUsageMB  int
	Timestamp    time.Time
}

func InitialUsages() []Usage {
	at8 := time.Date(2025, time.August, 1, 8, 0, 0, 0, time.UTC)
	at12 := time.Date(2025, time.August, 1, 12, 0, 0, 0, time.UTC)

	return []Usage{
		{SubscriberID: "SUB01", CallMinutes: 40, SMSCount: 10, DataUsageMB: 1500, Timestamp: at8},
		{SubscriberID: "SUB01", CallMinutes: 35, SMSCount: 8, DataUsageMB: 1200, Timestamp: at12},
		{SubscriberID: "SUB02", CallMinutes: 90, SMSCount: 20, DataUsageMB: 6000, Timestamp: at8},
		{SubscriberID: "SUB02", CallMinutes: 85, SMSCount: 18, DataUsageMB: 5800, Timestamp: at12},
		{SubscriberID: "SUB03", CallMinutes: 20, SMSCount: 5, DataUsageMB: 500, Timestamp: at8},
		{SubscriberID: "SUB04", CallMinutes: 150, SMSCount: 30, DataUsageMB: 9000, Timestamp: at8},
		{SubscriberID: "SUB05", CallMinutes: 70, SMSCount: 15, DataUsageMB: 5000, Timestamp: at8},
		{SubscriberID: "SUB06", CallMinutes: 25, SMSCount: 6, DataUsageMB: 700, Timestamp: at8},
	}
}
