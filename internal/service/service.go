package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"dataon-org-chart/internal/dto"
	"dataon-org-chart/internal/model"
	"dataon-org-chart/internal/repository"
)

var ErrInvalidInput = errors.New("input tidak valid")

type OrgChartService interface {
	GetTreeAndFlat(ctx context.Context) ([]*model.OrgChart, []*model.OrgChart, error)
	Create(ctx context.Context, req dto.CreateOrgChartRequest) error
	Update(ctx context.Context, req dto.UpdateOrgChartRequest) error
	Delete(ctx context.Context, id int) error
}

type orgChartService struct {
	repo repository.OrgChartRepository
}

func NewOrgChartService(repo repository.OrgChartRepository) OrgChartService {
	return &orgChartService{repo: repo}
}

func (s *orgChartService) GetTreeAndFlat(ctx context.Context) ([]*model.OrgChart, []*model.OrgChart, error) {
	flat, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, nil, err
	}
	return buildTree(flat), flat, nil
}

func buildTree(charts []*model.OrgChart) []*model.OrgChart {
	chartMap := make(map[int]*model.OrgChart, len(charts))
	for _, n := range charts {
		n.Children = nil // Reset agar aman jika dipanggil ulang
		chartMap[n.ID] = n
	}

	var roots []*model.OrgChart
	for _, n := range charts {
		if n.ParentID != nil {
			if parent, ok := chartMap[*n.ParentID]; ok {
				parent.Children = append(parent.Children, n)
				continue
			}
		}
		roots = append(roots, n)
	}
	return roots
}

func validateOrgChartRequest(req *dto.CreateOrgChartRequest) error {
	req.Code = strings.TrimSpace(req.Code)
	req.Name = strings.TrimSpace(req.Name)
	if req.Code == "" || req.Name == "" {
		return fmt.Errorf("%w: kode dan nama unit wajib diisi", ErrInvalidInput)
	}
	if req.ParentID != nil && *req.ParentID <= 0 {
		return fmt.Errorf("%w: parent unit tidak valid", ErrInvalidInput)
	}
	return nil
}

func (s *orgChartService) Create(ctx context.Context, req dto.CreateOrgChartRequest) error {
	if err := validateOrgChartRequest(&req); err != nil {
		return err
	}
	return s.repo.Create(ctx, req)
}

func (s *orgChartService) Update(ctx context.Context, req dto.UpdateOrgChartRequest) error {
	if req.ID <= 0 {
		return fmt.Errorf("%w: id unit tidak valid", ErrInvalidInput)
	}
	if err := validateOrgChartRequest(&req.CreateOrgChartRequest); err != nil {
		return err
	}
	return s.repo.Update(ctx, req)
}

func (s *orgChartService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("%w: id unit tidak valid", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}
