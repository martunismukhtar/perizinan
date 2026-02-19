package worker

import (
	"context"
	"log"
	"time"
)

type Worker struct {
	id    int
	repo  *JobRepository
	lock  *RedisLock
	jobCh <-chan Job
}

func (w *Worker) Start(ctx context.Context) {
	for job := range w.jobCh {

		lockKey := "job-lock:" + job.ID.String()

		acquired, err := w.lock.Acquire(ctx, lockKey, 2*time.Minute)
		if err != nil || !acquired {
			continue
		}

		log.Printf("Worker %d processing job %s\n", w.id, job.ID)

		err = process(job)

		if err != nil {
			w.repo.MarkFailed(ctx, job)
		} else {
			w.repo.MarkDone(ctx, job.ID)
		}

		w.lock.Release(ctx, lockKey)
	}
}

func process(job Job) error {
	time.Sleep(2 * time.Second) // simulate heavy task
	return nil
}
