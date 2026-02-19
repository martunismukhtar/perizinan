package service

import (
	"context"
	"errors"
	"fmt"

	"perizinan-backend/internal/config"
	"perizinan-backend/internal/dto"
	"perizinan-backend/internal/entity"
	"perizinan-backend/internal/repository"
)

type LayerService struct {
	layerRepo *repository.LayerRepository
}

func NewLayerService(layerRepo *repository.LayerRepository) *LayerService {
	return &LayerService{
		layerRepo: layerRepo,
	}
}

func (s *LayerService) UploadShp(ctx context.Context, userID int64, req *dto.UploadShp) (*entity.Layer, error) {
	// Validate file extension
	if req.File.Header.Get("Content-Type") != "application/zip" {
		return nil, errors.New("file must be a ZIP archive")
	}

	// Check if layer name already exists
	exists, err := s.layerRepo.CheckNameExists(ctx, req.Nama, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to check name: %w", err)
	}
	if exists {
		return nil, errors.New("layer name already exists")
	}

	// extract file
	// Create temp directory
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	dsn := cfg.DB.DSN
	upload_dir := fmt.Sprintf("../../tmp/uploads/%d/", userID)

	spatial_service := NewSpatialService(s.layerRepo, upload_dir, dsn)

	batas_ukuran_file := 2 * 1024 * 1024 // 10 MB
	sizeMB := float64(req.File.Size) / (1024 * 1024)
	if sizeMB > float64(batas_ukuran_file) {
		// return nil, fmt.Errorf("file size exceeds the limit of %d bytes", batas_ukuran_file)

		//kerjakan secara asynchronous
		go s.Proses_Upload_Async(
			ctx,
			userID,
			spatial_service,
			req,
		)

		return nil, fmt.Errorf("file size exceeds the limit of %d bytes, processing will be done asynchronously", batas_ukuran_file)

	}

	uploadResp, err := spatial_service.UploadSpatialData(
		ctx,
		userID,
		0,
		req.File, req.File.Filename)
	if err != nil {
		return nil, fmt.Errorf("failed to upload spatial data: %w", err)
	}

	// validate shapefile contents (e.g., check for .shp, .shx, .dbf files)

	// Process the uploaded file and create a new layer
	layer := &entity.Layer{
		Nama:         req.Nama,
		Nama_Alias:   req.Nama,
		GeometryType: uploadResp.GeometryType,
		Styles:       entity.LayerStyle{}, // Default style, can be updated later
		IsPublished:  false,
	}

	// Here you would typically save the file to a temporary location,
	// extract it, read the shapefile, and populate the layer's GeometryType and Styles.

	return layer, nil
}

func (s *LayerService) Proses_Upload_Async(
	ctx context.Context,
	userID int64,
	spatial_service *SpatialService,
	req *dto.UploadShp,
) {
	_, err := spatial_service.UploadSpatialData(
		ctx,
		userID,
		0,
		req.File, req.File.Filename)
	if err != nil {
		fmt.Printf("Failed to process spatial data asynchronously: %v\n", err)
	} else {
		fmt.Println("Successfully processed spatial data asynchronously")
	}
}

// CreateLayer creates a new layer
func (s *LayerService) CreateLayer(ctx context.Context, userID int64, req *dto.CreateLayerRequest) (*entity.Layer, error) {
	// Check if layer name already exists
	// exists, err := s.layerRepo.CheckNameExists(ctx, req.Nama, 0)
	// if err != nil {
	// 	return nil, fmt.Errorf("failed to check name: %w", err)
	// }
	// if exists {
	// 	return nil, errors.New("layer name already exists")
	// }

	// // Validate jenis_style
	// if req.JenisStyle != "banyak_warna" && req.JenisStyle != "satu_warna" {
	// 	return nil, errors.New("invalid jenis_style, must be 'banyak_warna' or 'satu_warna'")
	// }

	// // Create layer style
	// style := entity.LayerStyle{
	// 	JenisStyle:     req.JenisStyle,
	// 	Styles:         req.Styles,
	// 	DisplayColumns: req.DisplayColumns,
	// }

	// layer := &entity.Layer{
	// 	Nama:         req.Nama,
	// 	Nama_Alias:   req.Nama_Alias,
	// 	GeometryType: "", // Will be set during spatial upload
	// 	Styles:       style,
	// 	IsPublished:  false,
	// }

	// if err := s.layerRepo.Create(ctx, layer); err != nil {
	// 	return nil, fmt.Errorf("failed to create layer: %w", err)
	// }

	return nil, nil
}

// UpdateLayer updates a layer
func (s *LayerService) UpdateLayer(ctx context.Context, layerID int64, req *dto.UpdateLayerRequest) (*entity.Layer, error) {
	// Get existing layer
	layer, err := s.layerRepo.FindByID(ctx, layerID)
	if err != nil {
		return nil, errors.New("layer not found")
	}

	// Check if name is being changed and if new name already exists
	if req.Nama != "" && req.Nama != layer.Nama {
		exists, err := s.layerRepo.CheckNameExists(ctx, req.Nama, layerID)
		if err != nil {
			return nil, fmt.Errorf("failed to check name: %w", err)
		}
		if exists {
			return nil, errors.New("layer name already exists")
		}
		layer.Nama = req.Nama
	}

	// Update style if provided
	if req.JenisStyle != "" {
		if req.JenisStyle != "banyak_warna" && req.JenisStyle != "satu_warna" {
			return nil, errors.New("invalid jenis_style, must be 'banyak_warna' or 'satu_warna'")
		}
		layer.Styles.JenisStyle = req.JenisStyle
	}

	if req.Styles != nil {
		layer.Styles.Styles = req.Styles
	}

	if req.DisplayColumns != nil {
		layer.Styles.DisplayColumns = req.DisplayColumns
	}

	if err := s.layerRepo.Update(ctx, layer); err != nil {
		return nil, fmt.Errorf("failed to update layer: %w", err)
	}

	return layer, nil
}

// PublishLayer publishes or unpublishes a layer
func (s *LayerService) PublishLayer(ctx context.Context, layerID int64, req *dto.PublishLayerRequest) error {
	layer, err := s.layerRepo.FindByID(ctx, layerID)
	if err != nil {
		return errors.New("layer not found")
	}

	if err := s.layerRepo.UpdatePublishStatus(ctx, layer.ID, req.Published); err != nil {
		return fmt.Errorf("failed to update publish status: %w", err)
	}

	return nil
}

// ListLayers returns all layers
func (s *LayerService) ListLayers(ctx context.Context) ([]*entity.Layer, error) {
	layers, err := s.layerRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list layers: %w", err)
	}
	return layers, nil
}

// GetLayer returns a layer by ID
func (s *LayerService) GetLayer(ctx context.Context, layerID int64) (*entity.Layer, error) {
	layer, err := s.layerRepo.FindByID(ctx, layerID)
	if err != nil {
		return nil, errors.New("layer not found")
	}
	return layer, nil
}

// DeleteLayer deletes a layer
func (s *LayerService) DeleteLayer(ctx context.Context, layerID int64) error {
	if err := s.layerRepo.Delete(ctx, layerID); err != nil {
		return fmt.Errorf("failed to delete layer: %w", err)
	}
	return nil
}
