package sync

import "time"

type MockMailClient struct {
	Messages []EmailMessage
}

func NewMockMailClient() *MockMailClient {
	base := time.Date(2026, 8, 22, 7, 0, 0, 0, time.Local)
	return &MockMailClient{
		Messages: []EmailMessage{
			{From: "noreply@databricks.com", Subject: "Your application status — recruiter would like to chat", Date: base},
			{From: "notifications@github.com", Subject: "[GitHub] New star on your repo", Date: base},
			{From: "no-reply@jobs.googleapis.com", Subject: "We carefully reviewed your background and decided not to proceed at this time", Date: base.Add(-time.Hour)},
			{From: "recruiter@salesforce.com", Subject: "MTS Backend — next steps and scheduling a call", Date: base},
			{From: "friend@gmail.com", Subject: "weekend trek?", Date: base},
		},
	}
}

func (m *MockMailClient) FetchSince(time.Time) ([]EmailMessage, error) {
	return m.Messages, nil
}
