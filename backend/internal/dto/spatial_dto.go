package dto

// Upload Response
type UploadResponse struct {
	LayerID      int64  `json:"layer_id"`
	LayerName    string `json:"layer_name"`
	TableName    string `json:"table_name"`
	GeometryType string `json:"geometry_type"`
	FeatureCount int    `json:"feature_count"`
	SRID         int    `json:"srid"`
}
