package repository

import (
	"context"
	"fmt"

	"perizinan-backend/internal/database"
	"perizinan-backend/internal/dto"
	"perizinan-backend/internal/entity"

	"github.com/jackc/pgx/v5"
)

type LayerRepository struct {
	db *database.DB
}

func NewLayerRepository(db *database.DB) *LayerRepository {
	return &LayerRepository{db: db}
}

// Create creates a new layer
func (r *LayerRepository) Create(ctx context.Context, layer *dto.CreateLayerRequest) (int64, error) {
	query := `
		INSERT INTO layer (nama, nama_alias, geometry_type, srid, styles, display_columns, is_published)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	err := r.db.Pool.QueryRow(ctx, query,
		layer.Nama,
		layer.Nama_Alias,
		layer.GeometryType,
		layer.Srid,
		layer.Styles,
		layer.DisplayColumns,
		layer.IsPublished,
	).Scan(&layer.ID)

	if err != nil {
		return 0, fmt.Errorf("failed to create layer: %w", err)
	}

	return layer.ID, nil
}

// FindByID finds a layer by ID
func (r *LayerRepository) FindByID(ctx context.Context, id int64) (*entity.Layer, error) {
	query := `
		SELECT id, name, table_name, geometry_type, srid, style, is_published, created_by, created_at, updated_at
		FROM layer
		WHERE id = $1
	`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	var layer entity.Layer
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&layer.ID,
		&layer.Nama,
		&layer.Nama_Alias,
		&layer.GeometryType,
		&layer.Styles,
		&layer.DisplayColumns,
		&layer.IsPublished,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("layer not found")
		}
		return nil, fmt.Errorf("failed to find layer: %w", err)
	}

	return &layer, nil
}

// FindByName finds a layer by name
func (r *LayerRepository) FindByName(ctx context.Context, name string) (*entity.Layer, error) {
	query := `
		SELECT id, name, table_name, geometry_type, srid, style, is_published, created_by, created_at, updated_at
		FROM layer
		WHERE name = $1
	`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	var layer entity.Layer
	err := r.db.Pool.QueryRow(ctx, query, name).Scan(
		&layer.ID,
		&layer.Nama,
		&layer.Nama_Alias,
		&layer.GeometryType,
		&layer.Styles,
		&layer.DisplayColumns,
		&layer.IsPublished,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("layer not found")
		}
		return nil, fmt.Errorf("failed to find layer: %w", err)
	}

	return &layer, nil
}

// List returns all layers
func (r *LayerRepository) List(ctx context.Context) ([]*entity.Layer, error) {
	query := `
		SELECT *
		FROM layer
		ORDER BY created_at DESC
	`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list layers: %w", err)
	}
	defer rows.Close()

	var layers []*entity.Layer
	for rows.Next() {
		var layer entity.Layer
		err := rows.Scan(
			&layer.ID,
			&layer.Nama,
			&layer.GeometryType,
			&layer.Styles,
			&layer.Nama_Alias,
			&layer.DisplayColumns,
			&layer.IsPublished,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan layer: %w", err)
		}
		layers = append(layers, &layer)
	}

	return layers, nil
}

// Update updates a layer
func (r *LayerRepository) Update(ctx context.Context, layer *entity.Layer) error {
	query := `
		UPDATE layer
		SET name = $1, style = $2, updated_at = NOW()
		WHERE id = $3
	`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, query, layer.Nama, layer.Styles, layer.ID)
	if err != nil {
		return fmt.Errorf("failed to update layer: %w", err)
	}

	return nil
}

// UpdatePublishStatus updates the publish status of a layer
func (r *LayerRepository) UpdatePublishStatus(ctx context.Context, id int64, isPublished bool) error {
	query := `
		UPDATE layer
		SET is_published = $1, updated_at = NOW()
		WHERE id = $2
	`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, query, isPublished, id)
	if err != nil {
		return fmt.Errorf("failed to update publish status: %w", err)
	}

	return nil
}

// Delete deletes a layer
func (r *LayerRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM layer WHERE id = $1`

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete layer: %w", err)
	}

	return nil
}

// CheckNameExists checks if a layer name already exists
func (r *LayerRepository) CheckNameExists(ctx context.Context, name string, excludeID int64) (bool, error) {
	var query string
	var args []interface{}

	if excludeID > 0 {
		query = `SELECT EXISTS(SELECT 1 FROM layer WHERE nama = $1 AND id != $2)`
		args = []interface{}{name, excludeID}
	} else {
		query = `SELECT EXISTS(SELECT 1 FROM layer WHERE nama = $1)`
		args = []interface{}{name}
	}

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	var exists bool
	err := r.db.Pool.QueryRow(ctx, query, args...).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check name existence: %w", err)
	}

	return exists, nil
}

func (r *LayerRepository) Jumlah_Feature(ctx context.Context, layer string) (int, error) {

	query := fmt.Sprintf(`SELECT COUNT(id) FROM peta.%s`, layer)

	ctx, cancel := database.GetContextTimeout(ctx)
	defer cancel()

	var count int
	err := r.db.Pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get feature count: %w", err)
	}

	return count, nil
}
