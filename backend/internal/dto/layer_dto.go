package dto

import (
	"mime/multipart"
)

// Create Layer Request
type CreateLayerRequest struct {
	ID             int64                  `json:"id"`
	Nama           string                 `json:"name" validate:"required"`
	Nama_Alias     string                 `json:"nama_alias" validate:"required"`
	IsPublished    bool                   `json:"is_published"`
	JenisStyle     string                 `json:"jenis_style" validate:"omitempty,oneof=banyak_warna satu_warna"`
	Styles         map[string]interface{} `json:"styles" validate:"required"`
	DisplayColumns map[string]interface{} `json:"display_columns" validate:"required"`
	GeometryType   string                 `json:"geometry_type"`
	Srid           int                    `json:"srid"`
}

// Update Layer Request
type UpdateLayerRequest struct {
	Nama           string                 `json:"nama" validate:"omitempty"`
	Nama_Alias     string                 `json:"nama_alias" validate:"omitempty"`
	JenisStyle     string                 `json:"jenis_style" validate:"omitempty,oneof=banyak_warna satu_warna"`
	Styles         map[string]interface{} `json:"styles" validate:"omitempty"`
	DisplayColumns map[string]interface{} `json:"display_columns" validate:"omitempty"`
}

type UploadShp struct {
	File *multipart.FileHeader `json:"file" validate:"required"`
	Nama string                `json:"nama" validate:"required"`
}

// Publish Layer Request
type PublishLayerRequest struct {
	Published bool `json:"published"`
}

// Layer Response
type LayerResponse struct {
	ID             int64                  `json:"id"`
	Nama           string                 `json:"nama"`
	Nama_Alias     string                 `json:"nama_alias"`
	GeometryType   string                 `json:"geometry_type"`
	JenisStyle     string                 `json:"jenis_style"`
	Styles         map[string]interface{} `json:"styles"`
	DisplayColumns map[string]interface{} `json:"display_columns"`
	IsPublished    bool                   `json:"is_published"`
}
