package controller

import (
	"errors"
	"strconv"
	"strings"

	"dataon-org-chart/internal/dto"
	"dataon-org-chart/internal/repository"
	"dataon-org-chart/internal/service"
	"dataon-org-chart/pkg/middleware"
	"dataon-org-chart/pkg/web"

	"github.com/gofiber/fiber/v2"
)

type OrgChartHandler struct {
	svc         service.OrgChartService
	internalKey string
}

func NewOrgChartHandler(svc service.OrgChartService, internalKey string) *OrgChartHandler {
	return &OrgChartHandler{
		svc:         svc,
		internalKey: internalKey,
	}
}

// RegisterRoutes mounts the HTML entry page and the unified /org-charts endpoints
// protected by X-Internal-Key for both browser fetch() and Postman callers.
func RegisterRoutes(router fiber.Router, svc service.OrgChartService, internalKey string) {
	h := NewOrgChartHandler(svc, internalKey)

	router.Get("/", h.Index)

	orgCharts := router.Group("/org-charts", middleware.InternalKeyMiddleware(internalKey))
	orgCharts.Get("", h.List)
	orgCharts.Post("", h.Create)
	orgCharts.Post("/:id/update", h.Update)
	orgCharts.Put("/:id", h.Update)
	orgCharts.Post("/:id/delete", h.Delete)
	orgCharts.Delete("/:id", h.Delete)
}

func (h *OrgChartHandler) Index(c *fiber.Ctx) error {
	tree, flat, err := h.svc.GetTreeAndFlat(c.UserContext())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Gagal memuat data: " + err.Error())
	}

	return c.Render("index", fiber.Map{
		"Tree":        tree,
		"Flat":        flat,
		"Error":       c.Query("error"),
		"Success":     c.Query("success"),
		"InternalKey": h.internalKey,
	})
}

func (h *OrgChartHandler) List(c *fiber.Ctx) error {
	tree, flat, err := h.svc.GetTreeAndFlat(c.UserContext())
	if err != nil {
		return web.ResponseError(c, err)
	}
	return web.ResponseSuccess(c, "Berhasil memuat struktur organisasi", dto.OrgChartListResponse{
		Tree: tree,
		Flat: flat,
	})
}

func (h *OrgChartHandler) Create(c *fiber.Ctx) error {
	req, err := parseOrgChartRequest(c)
	if err != nil {
		return web.ResponseError(c, err)
	}
	if err := h.svc.Create(c.UserContext(), req); err != nil {
		return respondServiceError(c, err)
	}
	return web.ResponseSuccess(c, "Unit berhasil ditambahkan", nil)
}

func (h *OrgChartHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return web.ResponseError(c, &web.ErrorCustom{
			StatusCode: fiber.StatusBadRequest,
			CustomCode: web.ErrInvalidBodyRequest,
			CodeName:   "INVALID_ID",
			Message:    "ID unit tidak valid",
		})
	}

	body, err := parseOrgChartRequest(c)
	if err != nil {
		return web.ResponseError(c, err)
	}

	req := dto.UpdateOrgChartRequest{
		ID:                    id,
		CreateOrgChartRequest: body,
	}
	if err := h.svc.Update(c.UserContext(), req); err != nil {
		return respondServiceError(c, err)
	}
	return web.ResponseSuccess(c, "Unit berhasil diperbarui", nil)
}

func (h *OrgChartHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return web.ResponseError(c, &web.ErrorCustom{
			StatusCode: fiber.StatusBadRequest,
			CustomCode: web.ErrInvalidBodyRequest,
			CodeName:   "INVALID_ID",
			Message:    "ID unit tidak valid",
		})
	}
	if err := h.svc.Delete(c.UserContext(), id); err != nil {
		return respondServiceError(c, err)
	}
	return web.ResponseSuccess(c, "Unit berhasil dihapus", nil)
}

func parseOrgChartRequest(c *fiber.Ctx) (dto.CreateOrgChartRequest, error) {
	var req dto.CreateOrgChartRequest
	if strings.Contains(strings.ToLower(c.Get("Content-Type")), "application/json") {
		if err := c.BodyParser(&req); err != nil {
			return req, web.BadRequest(web.ErrInvalidBodyRequest)
		}
	} else {
		parentID, err := parseOptionalID(c.FormValue("parent_id"))
		if err != nil {
			return req, &web.ErrorCustom{
				StatusCode: fiber.StatusBadRequest,
				CustomCode: web.ErrInvalidBodyRequest,
				CodeName:   "INVALID_PARENT_ID",
				Message:    "Parent ID tidak valid",
			}
		}
		req = dto.CreateOrgChartRequest{
			Code:     c.FormValue("code"),
			Name:     c.FormValue("name"),
			ParentID: parentID,
		}
	}

	if err := web.ValidateStruct(req); err != nil {
		return req, err
	}
	return req, nil
}

func respondServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, repository.ErrChartNotFound):
		return web.ResponseError(c, &web.ErrorCustom{
			StatusCode: fiber.StatusNotFound,
			CustomCode: web.ErrNotFound,
			CodeName:   "NOT_FOUND",
			Message:    err.Error(),
		})
	case errors.Is(err, repository.ErrMaxLevelExceeded), errors.Is(err, repository.ErrCircularRef), errors.Is(err, service.ErrInvalidInput):
		return web.ResponseError(c, &web.ErrorCustom{
			StatusCode: fiber.StatusBadRequest,
			CustomCode: web.ErrValidationFailed,
			CodeName:   "BAD_REQUEST",
			Message:    err.Error(),
		})
	default:
		return web.ResponseError(c, err)
	}
}

func parseOptionalID(val string) (*int, error) {
	if val == "" {
		return nil, nil
	}
	id, err := strconv.Atoi(val)
	if err != nil {
		return nil, err
	}
	return &id, nil
}
