package dto

import "dataon-org-chart/internal/model"

type CreateOrgChartRequest struct {
	Code     string `json:"code" validate:"required"`
	Name     string `json:"name" validate:"required"`
	ParentID *int   `json:"parent_id,omitempty"`
}

type UpdateOrgChartRequest struct {
	ID int `json:"-"`
	CreateOrgChartRequest
}

type OrgChartListResponse struct {
	Tree []*model.OrgChart `json:"tree"`
	Flat []*model.OrgChart `json:"flat"`
}
