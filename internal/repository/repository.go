package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"dataon-org-chart/internal/dto"
	"dataon-org-chart/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrChartNotFound    = errors.New("unit organisasi tidak ditemukan")
	ErrMaxLevelExceeded = errors.New("maksimal kedalaman struktur organisasi adalah 5 level")
	ErrCircularRef      = errors.New("tidak dapat memindahkan unit ke dirinya sendiri atau keturunannya")
)

type OrgChartRepository interface {
	FindAll(ctx context.Context) ([]*model.OrgChart, error)
	Create(ctx context.Context, req dto.CreateOrgChartRequest) error
	Update(ctx context.Context, req dto.UpdateOrgChartRequest) error
	Delete(ctx context.Context, id int) error
	WithTx(tx *gorm.DB) OrgChartRepository
}

type orgChartRepository struct {
	db *gorm.DB
}

func NewOrgChartRepository(db *gorm.DB) OrgChartRepository {
	return &orgChartRepository{db: db}
}

func (r *orgChartRepository) WithTx(tx *gorm.DB) OrgChartRepository {
	return &orgChartRepository{db: tx}
}

func (r *orgChartRepository) FindAll(ctx context.Context) ([]*model.OrgChart, error) {
	var charts []*model.OrgChart
	if err := r.db.WithContext(ctx).
		Order("level ASC, id ASC").
		Find(&charts).Error; err != nil {
		return nil, err
	}
	return charts, nil
}

func (r *orgChartRepository) Create(ctx context.Context, req dto.CreateOrgChartRequest) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var level int8 = 1

		if req.ParentID != nil {
			var parent model.OrgChart
			err := tx.Clauses(clause.Locking{Strength: "SHARE"}).
				Select("level").
				First(&parent, *req.ParentID).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("parent: %w", ErrChartNotFound)
			}
			if err != nil {
				return err
			}
			if parent.Level >= 5 {
				return ErrMaxLevelExceeded
			}
			level = parent.Level + 1
		}

		chart := &model.OrgChart{
			Code:     req.Code,
			Name:     req.Name,
			ParentID: req.ParentID,
			Level:    level,
		}
		return tx.Create(chart).Error
	})
}

func (r *orgChartRepository) Update(ctx context.Context, req dto.UpdateOrgChartRequest) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current model.OrgChart
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, level, parent_id").
			First(&current, req.ID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrChartNotFound
		}
		if err != nil {
			return err
		}

		var newLevel int8 = 1
		var parentVal any

		if req.ParentID != nil {
			if *req.ParentID == req.ID {
				return ErrCircularRef
			}

			var isDescendant bool
			cycleQuery := `
				WITH RECURSIVE subtree AS (
					SELECT id, level FROM org_charts WHERE id = ?
					UNION ALL
					SELECT o.id, o.level FROM org_charts o
					JOIN subtree s ON o.parent_id = s.id
				)
				SELECT EXISTS(SELECT 1 FROM subtree WHERE id = ?)
			`
			if err := tx.Raw(cycleQuery, req.ID, *req.ParentID).Scan(&isDescendant).Error; err != nil {
				return err
			}
			if isDescendant {
				return ErrCircularRef
			}

			var parent model.OrgChart
			err := tx.Clauses(clause.Locking{Strength: "SHARE"}).
				Select("level").
				First(&parent, *req.ParentID).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("parent baru: %w", ErrChartNotFound)
			}
			if err != nil {
				return err
			}
			newLevel = parent.Level + 1
			parentVal = *req.ParentID
		}

		var maxDescendantLevel int
		depthQuery := `
			WITH RECURSIVE subtree AS (
				SELECT id, level FROM org_charts WHERE id = ?
				UNION ALL
				SELECT o.id, o.level FROM org_charts o
				JOIN subtree s ON o.parent_id = s.id
			)
			SELECT COALESCE(MAX(level), ?) FROM subtree
		`
		if err := tx.Raw(depthQuery, req.ID, current.Level).Scan(&maxDescendantLevel).Error; err != nil {
			return err
		}

		levelDiff := int(newLevel) - int(current.Level)
		if maxDescendantLevel+levelDiff > 5 {
			return ErrMaxLevelExceeded
		}

		updates := map[string]any{
			"code":       req.Code,
			"name":       req.Name,
			"parent_id":  parentVal,
			"level":      newLevel,
			"updated_at": time.Now(),
		}
		if err := tx.Model(&model.OrgChart{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
			return err
		}

		if levelDiff != 0 {
			cascadeLevelQuery := `
				WITH RECURSIVE descendants AS (
					SELECT id FROM org_charts WHERE parent_id = ?
					UNION ALL
					SELECT o.id FROM org_charts o
					JOIN descendants d ON o.parent_id = d.id
				)
				UPDATE org_charts
				SET level = level + ?, updated_at = NOW()
				WHERE id IN (SELECT id FROM descendants)
			`
			if err := tx.Exec(cascadeLevelQuery, req.ID, levelDiff).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *orgChartRepository) Delete(ctx context.Context, id int) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.OrgChart{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrChartNotFound
	}
	return nil
}
