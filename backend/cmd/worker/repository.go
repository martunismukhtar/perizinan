package worker

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Job struct {
	ID       uuid.UUID
	Type     string
	Payload  []byte
	Status   string
	Retry    int
	MaxRetry int
	RunAt    time.Time
}

type JobRepository struct {
	db *pgxpool.Pool
}

func NewJobRepository(db *pgxpool.Pool) *JobRepository {
	return &JobRepository{db: db}
}

func (r *JobRepository) FetchPending(ctx context.Context, limit int) ([]Job, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT id, type, payload, retry_count, max_retry, run_at
		FROM jobs
		WHERE status='pending' AND run_at <= NOW()
		ORDER BY run_at
		FOR UPDATE SKIP LOCKED
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []Job
	for rows.Next() {
		var j Job
		err := rows.Scan(&j.ID, &j.Type, &j.Payload, &j.Retry, &j.MaxRetry, &j.RunAt)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}

	for _, j := range jobs {
		_, err := tx.Exec(ctx, `
			UPDATE jobs SET status='processing'
			WHERE id=$1
		`, j.ID)
		if err != nil {
			return nil, err
		}
	}

	err = tx.Commit(ctx)
	return jobs, err
}

func (r *JobRepository) MarkDone(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		UPDATE jobs SET status='done', updated_at=NOW()
		WHERE id=$1
	`, id)
	return err
}

func (r *JobRepository) MarkFailed(ctx context.Context, j Job) error {
	if j.Retry+1 >= j.MaxRetry {
		_, err := r.db.Exec(ctx, `
			UPDATE jobs SET status='failed', retry_count=retry_count+1
			WHERE id=$1
		`, j.ID)
		return err
	}

	_, err := r.db.Exec(ctx, `
		UPDATE jobs 
		SET status='pending',
		    retry_count=retry_count+1,
		    run_at=NOW() + INTERVAL '30 seconds'
		WHERE id=$1
	`, j.ID)

	return err
}
