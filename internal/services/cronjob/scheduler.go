package cronjob

import (
	"context"
	"log"
	"sync"
	"time"
)

type Job interface {
	Name() string
	Run(ctx context.Context) error
}

type Scheduler struct {
	jobs   []scheduledJob
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	mu     sync.Mutex
}

type scheduledJob struct {
	job      Job
	interval time.Duration
}

func NewScheduler() *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &Scheduler{
		jobs:   make([]scheduledJob, 0),
		ctx:    ctx,
		cancel: cancel,
	}
}

func (s *Scheduler) AddJob(job Job, interval time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.jobs = append(s.jobs, scheduledJob{
		job:      job,
		interval: interval,
	})
}

func (s *Scheduler) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, sj := range s.jobs {
		s.wg.Add(1)
		go s.runJob(sj)
	}

	log.Printf("Scheduler started with %d jobs", len(s.jobs))
}

func (s *Scheduler) runJob(sj scheduledJob) {
	defer s.wg.Done()

	ticker := time.NewTicker(sj.interval)
	defer ticker.Stop()

	log.Printf("Job '%s' scheduled to run every %v", sj.job.Name(), sj.interval)

	if err := sj.job.Run(s.ctx); err != nil {
		log.Printf("Job '%s' failed: %v", sj.job.Name(), err)
	}

	for {
		select {
		case <-s.ctx.Done():
			log.Printf("Job '%s' stopped", sj.job.Name())
			return
		case <-ticker.C:
			if err := sj.job.Run(s.ctx); err != nil {
				log.Printf("Job '%s' failed: %v", sj.job.Name(), err)
			}
		}
	}
}

func (s *Scheduler) Stop() {
	s.cancel()
	s.wg.Wait()
	log.Println("Scheduler stopped")
}
