package entity

import (
	"database/sql/driver"
	"encoding/json"
)

type LayerStyle struct {
	JenisStyle     string                 `json:"jenis_style"` // "banyak_warna" | "satu_warna"
	Styles         map[string]interface{} `json:"styles"`
	DisplayColumns map[string]interface{} `json:"display_columns"`
}

func (ls *LayerStyle) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, ls)
}

func (ls LayerStyle) Value() (driver.Value, error) {
	return json.Marshal(ls)
}

type Layer struct {
	ID             int64                  `json:"id"`
	Nama           string                 `json:"nama"`
	GeometryType   string                 `json:"geometry_type"` // POINT, MULTIPOINT, LINESTRING, POLYGON, MULTIPOLYGON, etc.
	Styles         LayerStyle             `json:"styles"`
	Nama_Alias     string                 `json:"nama_alias"`
	DisplayColumns map[string]interface{} `json:"display_columns"`
	IsPublished    bool                   `json:"is_published"`
}
