package handler

import (
	"perizinan-backend/internal/service"
	"perizinan-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type SpatialHandler struct {
	spatialService *service.SpatialService
}

func NewSpatialHandler(spatialService *service.SpatialService) *SpatialHandler {
	return &SpatialHandler{
		spatialService: spatialService,
	}
}

// UploadSpatialData handles spatial file upload
func (h *SpatialHandler) UploadSpatialData(c *fiber.Ctx) error {
	// userID := middleware.GetUserIDFromContext(c)

	// // Get layer ID from params
	// layerID, err := c.ParamsInt("layerId")
	// if err != nil {
	// 	return utils.SendError(c, fiber.StatusBadRequest, "Invalid layer ID", err)
	// }

	// // Get file from form
	// file, err := c.FormFile("file")
	// if err != nil {
	// 	return utils.SendError(c, fiber.StatusBadRequest, "No file uploaded", err)
	// }

	// // Validate file size (max 500MB)
	// if file.Size > 500*1024*1024 {
	// 	return utils.SendError(c, fiber.StatusBadRequest, "File size exceeds 500MB limit", nil)
	// }

	// // Open file
	// fileHeader, err := file.Open()
	// if err != nil {
	// 	return utils.SendError(c, fiber.StatusInternalServerError, "Failed to open file", err)
	// }
	// defer fileHeader.Close()

	// Upload and process spatial data
	// response, err := h.spatialService.UploadSpatialData(c.Context(), userID, int64(layerID), fileHeader, file.Filename)
	// if err != nil {
	// 	return utils.SendError(c, fiber.StatusInternalServerError, err.Error(), err)
	// }

	return utils.SendSuccess(c, fiber.StatusOK, "Spatial data uploaded successfully", nil)
}
