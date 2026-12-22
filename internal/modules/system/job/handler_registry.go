package job

import (
	"context"
	"fmt"
	"time"
)

// HandlerFunc executes a named job.
type HandlerFunc func(ctx context.Context, row Row) (string, error)

func builtinHandlers(repo *Repository) map[string]HandlerFunc {
	return map[string]HandlerFunc{
		"heartbeat": func(ctx context.Context, row Row) (string, error) {
			return fmt.Sprintf("heartbeat ok for job %s", row.JobCode), nil
		},
		"clean_job_logs": func(ctx context.Context, row Row) (string, error) {
			before := time.Now().Add(-30 * 24 * time.Hour)
			if err := repo.DeleteLogsBefore(ctx, before); err != nil {
				return "", err
			}
			return "cleaned job logs older than 30 days", nil
		},
	}
}

func KnownHandlers() []string {
	return []string{"heartbeat", "clean_job_logs"}
}
