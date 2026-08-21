package sync

import (
	"testing"
)

func TestAckBeatsGenericInterviewPhrases(t *testing.T) {
	c := Classify(EmailMessage{
		From:    "careers@notion.so",
		Subject: "Thanks for applying — we will reach out regarding next steps",
	})
	if c.Kind != "application_ack" {
		t.Errorf("ack template classified as %s, want application_ack", c.Kind)
	}
}

func TestGenuineInterviewStillDetected(t *testing.T) {
	c := Classify(EmailMessage{
		From:    "recruiter@salesforce.com",
		Subject: "MTS Backend — scheduling a call this week",
	})
	if c.Kind != "interview_invite" {
		t.Errorf("kind = %s, want interview_invite", c.Kind)
	}
}

func TestRejectOutranksEverything(t *testing.T) {
	c := Classify(EmailMessage{
		From:    "no-reply@databricks.com",
		Subject: "Your interview application — we are unable to move forward",
	})
	if c.Kind != "ats_reject" {
		t.Errorf("kind = %s, want ats_reject", c.Kind)
	}
}

func TestPipelinePipeEscaping(t *testing.T) {
	dir := t.TempDir()
	p := NewPipeline(dir)
	app := Application{Company: "Acme | Evil", Role: "SDE | Platform team", Status: StatusApplied}
	if err := p.Save([]Application{app}); err != nil {
		t.Fatal(err)
	}
	reloaded, err := p.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded) != 1 {
		t.Fatalf("rows = %d, want 1 (pipe corruption)", len(reloaded))
	}
	if reloaded[0].Company != "Acme / Evil" || reloaded[0].Role != "SDE / Platform team" || reloaded[0].Status != StatusApplied {
		t.Errorf("cells corrupted: %+v", reloaded[0])
	}
}
