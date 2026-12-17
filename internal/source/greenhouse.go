package source

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/dung-vo01/gofer/internal/job"
)

type greenhouseLocation struct {
	Name string `json:"name"`
}

type greenhouseJob struct {
	AbsoluteURL    string             `json:"absolute_url"`
	ID             int64              `json:"id"`
	Title          string             `json:"title"`
	CompanyName    string             `json:"company_name"`
	FirstPublished time.Time          `json:"first_published"`
	Location       greenhouseLocation `json:"location"`
}

type greenhouseResponse struct {
	Jobs []greenhouseJob `json:"jobs"`
}

func parseGreenhouse(r io.Reader) ([]job.Job, error) {
	var resp greenhouseResponse
	err := json.NewDecoder(r).Decode(&resp)

	if err != nil {
		return nil, fmt.Errorf("decode greenhouse response: %w", err)
	}

	var greenhouseJobs []job.Job
	for _, gj := range resp.Jobs {
		parsedJob := job.Job{
			ID:          strconv.FormatInt(gj.ID, 10),
			Company:     gj.CompanyName,
			Title:       gj.Title,
			Location:    gj.Location.Name,
			URL:         gj.AbsoluteURL,
			PublishedAt: gj.FirstPublished,
			Source:      "greenhouse",
		}
		greenhouseJobs = append(greenhouseJobs, parsedJob)
	}

	return greenhouseJobs, nil
}
