package handler

import (
	"perizinan-backend/internal/dto"
	"perizinan-backend/internal/middleware"
	"perizinan-backend/internal/service"
	"perizinan-backend/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type LayerHandler struct {
	layerService *service.LayerService
}

func NewLayerHandler(layerService *service.LayerService) *LayerHandler {
	return &LayerHandler{
		layerService: layerService,
	}
}

// CreateLayer handles layer creation
func (h *LayerHandler) CreateLayer(c *fiber.Ctx) error {
	userID := middleware.GetUserIDFromContext(c)

	var req dto.UploadShp
	file, err := c.FormFile("file")
	if err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "File is required", err)
	}
	req.File = file
	req.Nama = c.FormValue("name")
	layer, err := h.layerService.UploadShp(c.Context(), userID, &req)
	if err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, err.Error(), err)
	}

	return utils.SendSuccess(c, fiber.StatusCreated, "Layer created successfully", layer)
}

// ListLayers handles listing all layers
func (h *LayerHandler) ListLayers(c *fiber.Ctx) error {
	layers, err := h.layerService.ListLayers(c.Context())
	if err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, err.Error(), err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Layers retrieved successfully", layers)
}

// GetLayer handles getting a specific layer
func (h *LayerHandler) GetLayer(c *fiber.Ctx) error {
	layerID, err := c.ParamsInt("id")
	if err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid layer ID", err)
	}

	layer, err := h.layerService.GetLayer(c.Context(), int64(layerID))
	if err != nil {
		return utils.SendError(c, fiber.StatusNotFound, err.Error(), err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Layer retrieved successfully", layer)
}

// UpdateLayer handles layer update
func (h *LayerHandler) UpdateLayer(c *fiber.Ctx) error {
	layerID, err := c.ParamsInt("id")
	if err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid layer ID", err)
	}

	var req dto.UpdateLayerRequest
	if err := utils.ParseBody(c, &req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body", err)
	}

	layer, err := h.layerService.UpdateLayer(c.Context(), int64(layerID), &req)
	if err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, err.Error(), err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Layer updated successfully", layer)
}

// PublishLayer handles layer publish/unpublish
func (h *LayerHandler) PublishLayer(c *fiber.Ctx) error {
	layerID, err := c.ParamsInt("id")
	if err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid layer ID", err)
	}

	var req dto.PublishLayerRequest
	if err := utils.ParseBody(c, &req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body", err)
	}

	if err := h.layerService.PublishLayer(c.Context(), int64(layerID), &req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, err.Error(), err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Layer publish status updated successfully", nil)
}

// DeleteLayer handles layer deletion
func (h *LayerHandler) DeleteLayer(c *fiber.Ctx) error {
	layerID, err := c.ParamsInt("id")
	if err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid layer ID", err)
	}

	if err := h.layerService.DeleteLayer(c.Context(), int64(layerID)); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, err.Error(), err)
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Layer deleted successfully", nil)
}
