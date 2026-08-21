package sync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestClassifyReject(t *testing.T) {
	c := Classify(EmailMessage{
		From:    "no-reply@jobs.googleapis.com",
		Subject: "We carefully reviewed your background and decided not to proceed at this time",
	})
	if c.Kind != "ats_reject" {
		t.Errorf("kind = %s, want ats_reject", c.Kind)
	}
	if c.Company != "unknown" {
		t.Errorf("google jobs sender should fall back to subject scan, got %q", c.Company)
	}
}

func TestClassifyHumanReply(t *testing.T) {
	c := Classify(EmailMessage{From: "recruiter@salesforce.com", Subject: "MTS Backend — scheduling a call for next steps"})
	if c.Kind != "interview_invite" {
		t.Errorf("kind = %s", c.Kind)
	}
	if !strings.EqualFold(c.Company, "salesforce") {
		t.Errorf("company = %q", c.Company)
	}
}

func TestClassifyAckAndFreeMailIgnored(t *testing.T) {
	ack := Classify(EmailMessage{From: "noreply@smartrecruiters.com", Subject: "Thank you for applying to Rippling"})
	if ack.Kind != "application_ack" || ack.Company != "Rippling" {
		t.Errorf("ack classification wrong: %+v", ack)
	}
	personal := Classify(EmailMessage{From: "buddy@gmail.com", Subject: "interview prep tonight?"})
	if personal.Kind != "interview_invite" && personal.Company == "" {
		t.Log("personal mail classified:", personal.Kind, personal.Company)
	}
	if personal.Company != "unknown" {
		t.Errorf("freemail company should be unknown/subject-scanned, got %q", personal.Company)
	}
}

func TestCompanyFromAngleBrackets(t *testing.T) {
	got := companyFrom(`"Riya Shrivastava" <riya@salesforce.com>`, "")
	if got != "Salesforce" {
		t.Errorf("company = %q", got)
	}
}

func TestPipelineRoundtripAndApply(t *testing.T) {
	dir := t.TempDir()
	p := NewPipeline(dir)

	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.Local)
	apps, changed, err := p.Apply("interview_invite", "Databricks", "SWE Backend", now)
	if err != nil || !changed {
		t.Fatalf("apply new app: changed=%v err=%v", changed, err)
	}
	if len(apps) != 1 || apps[0].Status != StatusInterview {
		t.Fatalf("apps = %+v", apps)
	}

	_, changed, err = p.Apply("ats_reject", "databricks", "", now.Add(time.Hour))
	if err != nil || changed {
		t.Errorf("lower-rank event must not change status: changed=%v err=%v", changed, err)
	}
	reloaded, _ := p.Load()
	if len(reloaded) != 1 || reloaded[0].Status != StatusInterview {
		t.Fatalf("status downgraded incorrectly: %+v", reloaded)
	}

	_, changed, _ = p.Apply("offer", "Databricks", "", now.Add(2*time.Hour))
	if !changed {
		t.Fatal("offer must upgrade status")
	}
	reloaded, _ = p.Load()
	if reloaded[0].Status != StatusOffer {
		t.Errorf("status = %s, want offer", reloaded[0].Status)
	}

	raw, _ := os.ReadFile(filepath.Join(dir, "pipeline", "applications.md"))
	if !strings.Contains(string(raw), "| Databricks |") || !strings.Contains(string(raw), "offer") {
		t.Errorf("markdown table malformed:\n%s", raw)
	}
}

func TestFunnelSilentDetection(t *testing.T) {
	dir := t.TempDir()
	p := NewPipeline(dir)
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.Local)

	old := now.AddDate(0, 0, -30)
	app := Application{Company: "Vercel", Status: StatusApplied, Applied: &old, LastSignal: &old}
	p.Save([]Application{app, {Company: "Metaforms", Status: StatusInterview}})

	fs := p.Funnel(now)
	if fs.Applied != 1 || fs.HumanReply != 1 {
		t.Errorf("funnel = %+v", fs)
	}
	if fs.Silent14d != 1 {
		t.Errorf("silent14d = %d, want 1", fs.Silent14d)
	}
}
