package job

import (
	"context"
	"sync"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

// Scheduler runs enabled jobs with cron expressions.
type Scheduler struct {
	repo    *Repository
	service *Service
	log     *zap.Logger

	mu   sync.Mutex
	cron *cron.Cron
}

func NewScheduler(repo *Repository, service *Service, log *zap.Logger) *Scheduler {
	return &Scheduler{repo: repo, service: service, log: log}
}

func (s *Scheduler) Start(ctx context.Context) error {
	return s.Reload(ctx)
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cron != nil {
		stopCtx := s.cron.Stop()
		<-stopCtx.Done()
		s.cron = nil
	}
}

func (s *Scheduler) Reload(ctx context.Context) error {
	rows, err := s.repo.ListEnabled(ctx)
	if err != nil {
		return err
	}

	next := cron.New()
	for _, row := range rows {
		jobRow := row
		if _, err := next.AddFunc(jobRow.CronExpr, func() {
			s.service.execute(context.Background(), jobRow)
		}); err != nil {
			if s.log != nil {
				s.log.Error("register job failed", zap.String("job", jobRow.JobCode), zap.Error(err))
			}
			continue
		}
	}
	next.Start()

	s.mu.Lock()
	prev := s.cron
	s.cron = next
	s.mu.Unlock()
	if prev != nil {
		stopCtx := prev.Stop()
		<-stopCtx.Done()
	}
	return nil
}
