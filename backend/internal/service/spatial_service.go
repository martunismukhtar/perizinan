package service

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"perizinan-backend/internal/dto"
	"perizinan-backend/internal/repository"
)

type SpatialService struct {
	layerRepo *repository.LayerRepository
	tempDir   string
	dbDSN     string
}

func NewSpatialService(layerRepo *repository.LayerRepository, tempDir, dbDSN string) *SpatialService {
	return &SpatialService{
		layerRepo: layerRepo,
		tempDir:   tempDir,
		dbDSN:     dbDSN,
	}
}

// UploadSpatialData uploads and processes spatial data from a ZIP file
func (s *SpatialService) UploadSpatialData(
	ctx context.Context,
	userID int64, layerID int64,
	file *multipart.FileHeader,
	filename string,
) (*dto.UploadResponse, error) {
	// Validate file extension

	// Create temp directory
	extractDir := s.tempDir
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}
	new_file := strings.Split(filename, ".")[0]

	// Save ZIP file
	zipPath := filepath.Join(extractDir, filename)
	if err := saveUploadedFile(file, zipPath); err != nil {
		return nil, fmt.Errorf("failed to save uploaded file: %w", err)
	}

	defer os.RemoveAll(extractDir)

	// Save ZIP file

	// Extract ZIP
	zipPath = filepath.Join(extractDir, filename)
	if err := s.extractZip(zipPath, extractDir); err != nil {
		return nil, fmt.Errorf("failed to extract ZIP: %w", err)
	}

	// Find SHP file
	shpFile, err := s.findSHPFile(extractDir)
	if err != nil {
		return nil, err
	}

	// Rename files if they have spaces
	renamedShpFile, err := s.renameFilesWithSpaces(shpFile)
	if err != nil {
		return nil, fmt.Errorf("failed to rename files: %w", err)
	}
	shpFile = renamedShpFile

	// Get SRID from SHP file
	srid, geometryType, err := s.getShpInfo(shpFile)
	if err != nil {
		return nil, fmt.Errorf("failed to get SHP info: %w", err)
	}

	// Reproject to EPSG:4326 if needed
	var finalShpFile string
	if srid != 4326 {
		finalShpFile = strings.TrimSuffix(shpFile, filepath.Ext(shpFile)) + "_4326.shp"
		if err := s.reprojectShp(shpFile, finalShpFile, 4326); err != nil {
			return nil, fmt.Errorf("failed to reproject SHP: %w", err)
		}
	} else {
		finalShpFile = shpFile
	}

	// Import to PostGIS
	featureCount, err := s.importToPostGIS(finalShpFile, new_file)
	if err != nil {
		return nil, fmt.Errorf("failed to import to PostGIS: %w", err)
	}

	// insert layer metadata
	layer := &dto.CreateLayerRequest{
		Nama:           new_file,
		GeometryType:   geometryType,
		Srid:           srid,
		Nama_Alias:     new_file,
		JenisStyle:     "satu_warna",
		Styles:         map[string]interface{}{"color": "#FF0000"},
		DisplayColumns: map[string]interface{}{},
		IsPublished:    false,
	}
	createdLayer, errCL := s.layerRepo.Create(ctx, layer)
	if errCL != nil {
		return nil, fmt.Errorf("failed to create layer: %w", errCL)
	}

	return &dto.UploadResponse{
		LayerID:      createdLayer,
		LayerName:    layer.Nama,
		GeometryType: geometryType,
		FeatureCount: featureCount,
		SRID:         4326,
	}, nil

}

// extractZip extracts a ZIP file to a directory
func (s *SpatialService) extractZip(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		fpath := filepath.Join(destDir, f.Name)
		if !strings.HasPrefix(fpath, filepath.Clean(destDir)+string(os.PathSeparator)) {
			return errors.New("invalid file path")
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(fpath, 0755)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
			return err
		}

		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}
		defer outFile.Close()

		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()

		if _, err := io.Copy(outFile, rc); err != nil {
			return err
		}
	}

	return nil
}

// findSHPFile finds the SHP file in a directory
func (s *SpatialService) findSHPFile(dir string) (string, error) {
	var shpFile string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.ToLower(filepath.Ext(path)) == ".shp" {
			shpFile = path
		}
		return nil
	})

	if err != nil {
		return "", err
	}

	if shpFile == "" {
		return "", errors.New("no SHP file found in ZIP archive")
	}

	// Check for required companion files
	basePath := strings.TrimSuffix(shpFile, filepath.Ext(shpFile))
	requiredExts := []string{".shx", ".dbf", ".prj"}
	for _, ext := range requiredExts {
		if _, err := os.Stat(basePath + ext); os.IsNotExist(err) {
			return "", fmt.Errorf("missing required file: %s%s", filepath.Base(basePath), ext)
		}
	}

	return shpFile, nil
}

// renameFilesWithSpaces replaces spaces with underscores in filenames
func (s *SpatialService) renameFilesWithSpaces(shpPath string) (string, error) {
	dir := filepath.Dir(shpPath)
	baseName := filepath.Base(shpPath)
	ext := filepath.Ext(shpPath)
	name := strings.TrimSuffix(baseName, ext)

	// Replace spaces with underscores
	newName := strings.ReplaceAll(name, " ", "_")
	if newName == name {
		return shpPath, nil // No spaces found
	}

	// Rename all related files
	newBasePath := filepath.Join(dir, newName)
	exts := []string{".shp", ".shx", ".dbf", ".prj"}

	for _, ext := range exts {
		oldFile := filepath.Join(dir, name+ext)
		newFile := newBasePath + ext
		if _, err := os.Stat(oldFile); err == nil {
			if err := os.Rename(oldFile, newFile); err != nil {
				return "", err
			}
		}
	}

	return newBasePath + ".shp", nil
}

// getShpInfo gets SRID and geometry type from SHP file using ogrinfo
func (s *SpatialService) getShpInfo(shpPath string) (int, string, error) {

	if _, err := os.Stat(shpPath); os.IsNotExist(err) {
		return 0, "", fmt.Errorf("SHP file does not exist: %w", err)
	}

	cmd := exec.Command("ogrinfo", "-al", "-so", shpPath)
	output, err := cmd.CombinedOutput()

	if err != nil {
		return 0, "", fmt.Errorf("ogrinfo failed: %w, output: %s", err, string(output))
	}

	// Parse SRID from ogrinfo output
	sridRegex := regexp.MustCompile(`ID\["EPSG",\s*(\d+)\]`)
	matches := sridRegex.FindStringSubmatch(string(output))

	if len(matches) < 2 {
		return 0, "", errors.New("could not determine SRID from SHP file")
	}
	srid := 4326
	fmt.Sscanf(matches[1], "%d", &srid)

	// Parse geometry type
	geometryTypeRegex := regexp.MustCompile(`Geometry:\s+(\w+)`)
	geoMatches := geometryTypeRegex.FindStringSubmatch(string(output))
	if len(geoMatches) < 2 {
		return 0, "", errors.New("could not determine geometry type from SHP file")
	}
	geometryType := strings.ToUpper(geoMatches[1])

	return srid, geometryType, nil
}

// reprojectShp reprojects a SHP file to a target SRID using ogr2ogr
func (s *SpatialService) reprojectShp(inputPath, outputPath string, targetSRID int) error {
	cmd := exec.Command("ogr2ogr", "-f", "ESRI Shapefile", "-t_srs", fmt.Sprintf("EPSG:%d", targetSRID), outputPath, inputPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ogr2ogr reprojection failed: %w, output: %s", err, string(output))
	}
	return nil
}

// importToPostGIS imports SHP data to PostgreSQL/PostGIS using ogr2ogr
func (s *SpatialService) importToPostGIS(shpPath, tableName string) (int, error) {
	// Sanitize table name to prevent SQL injection
	validTableName := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
	if !validTableName.MatchString(tableName) {
		return 0, errors.New("invalid table name")
	}

	cmd := exec.Command("ogr2ogr",
		"-f", "PostgreSQL",
		fmt.Sprintf("PG:%s", s.dbDSN),
		shpPath,
		"-nln", tableName,
		"-overwrite",
		"-lco", "SCHEMA=peta",
		"-lco", "GEOMETRY_NAME=geom",
		"-lco", "FID=id",
		"-lco", "SPATIAL_INDEX=GIST",
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("ogr2ogr import failed: %w, output: %s", err, string(output))
	}
	jumlah_feature, err := s.layerRepo.Jumlah_Feature(context.Background(), tableName)
	if err != nil {
		return 0, fmt.Errorf("failed to get feature count: %w", err)
	}
	return jumlah_feature, nil
}

func saveUploadedFile(file *multipart.FileHeader, destPath string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return err
	}

	return nil
}
