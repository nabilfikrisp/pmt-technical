package subscribers

import "time"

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

func InitialSubscribers() []Subscriber {
	return []Subscriber{
		{
			ID:             "SUB01",
			Name:           "Amir",
			Plan:           PlanBasic,
			ActivationDate: time.Date(2023, time.January, 12, 0, 0, 0, 0, time.UTC),
		},
		{
			ID:             "SUB02",
			Name:           "Sari",
			Plan:           PlanPremium,
			ActivationDate: time.Date(2022, time.May, 3, 0, 0, 0, 0, time.UTC),
		},
		{
			ID:             "SUB03",
			Name:           "Budi",
			Plan:           PlanBasic,
			ActivationDate: time.Date(2024, time.September, 20, 0, 0, 0, 0, time.UTC),
		},
		{
			ID:             "SUB04",
			Name:           "Dewi",
			Plan:           PlanFamily,
			ActivationDate: time.Date(2021, time.February, 15, 0, 0, 0, 0, time.UTC),
		},
		{
			ID:             "SUB05",
			Name:           "Rian",
			Plan:           PlanPremium,
			ActivationDate: time.Date(2023, time.August, 8, 0, 0, 0, 0, time.UTC),
		},
		{
			ID:             "SUB06",
			Name:           "Nia",
			Plan:           PlanBasic,
			ActivationDate: time.Date(2024, time.November, 30, 0, 0, 0, 0, time.UTC),
		},
	}
}
