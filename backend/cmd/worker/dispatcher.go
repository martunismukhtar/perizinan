package worker

import (
	"context"
	"time"
)

func StartDispatcher(ctx context.Context, repo *JobRepository, jobCh chan<- Job) {
	ticker := time.NewTicker(5 * time.Second)

	for {
		select {
		case <-ticker.C:
			jobs, err := repo.FetchPending(ctx, 5)
			if err != nil {
				continue
			}

			for _, j := range jobs {
				jobCh <- j
			}

		case <-ctx.Done():
			return
		}
	}
}
