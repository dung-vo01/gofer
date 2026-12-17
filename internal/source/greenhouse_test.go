package source

import (
	"os"
	"testing"
	"time"
)

func TestParseGreenhouse(t *testing.T) {
	const wantJobs = 4
	const wantTitle = "AI Engineer"
	const wantID = "7785554003"
	const wantURL = "https://www.solita.fi/positions/?gh_jid=7785554003"
	const wantLocation = "Helsinki, Lahti, Oulu, Tampere, Turku"
	wantPublishedAt, _ := time.Parse(time.RFC3339, "2026-06-25T08:34:49-04:00")
	const wantCompany = "Solita"
	const wantSource = "greenhouse"

	f, err := os.Open("testdata/greenhouse_solita.json")
	if err != nil {
		t.Fatalf("could not open test file: %v", err)
	}
	defer f.Close()

	jobs, err := parseGreenhouse(f)
	if err != nil {
		t.Fatalf("parseGreenhouse returned error: %v", err)
	}

	if len(jobs) != wantJobs {
		t.Fatalf("got %d jobs, want %d", len(jobs), wantJobs)
	}

	firstJob := jobs[0]
	if firstJob.ID != wantID {
		t.Errorf("ID = %q, want %q", firstJob.ID, wantID)
	}

	if firstJob.Title != wantTitle {
		t.Errorf("Title = %q, want %q", firstJob.Title, wantTitle)
	}

	if firstJob.URL != wantURL {
		t.Errorf("URL = %q, want %q", firstJob.URL, wantURL)
	}

	if firstJob.Location != wantLocation {
		t.Errorf("Location = %q, want %q", firstJob.Location, wantLocation)
	}

	if !firstJob.PublishedAt.Equal(wantPublishedAt) {
		t.Errorf("PublishedAt = %v, want %v", firstJob.PublishedAt, wantPublishedAt)
	}

	if firstJob.Company != wantCompany {
		t.Errorf("Company = %q, want %q", firstJob.Company, wantCompany)
	}

	if firstJob.Source != wantSource {
		t.Errorf("Source = %q, want %q", firstJob.Source, wantSource)
	}
}
