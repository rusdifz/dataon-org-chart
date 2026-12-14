package model

import "time"

type OrgChart struct {
	ID        int         `gorm:"primaryKey;autoIncrement" json:"id"`
	Code      string      `gorm:"type:varchar(50);not null;uniqueIndex" json:"code"`
	Name      string      `gorm:"type:varchar(150);not null" json:"name"`
	ParentID  *int        `gorm:"column:parent_id;index" json:"parent_id,omitempty"`
	Level     int8        `gorm:"not null" json:"level"`
	Children  []*OrgChart `gorm:"-" json:"children,omitempty"`
	CreatedAt time.Time   `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time   `gorm:"autoUpdateTime" json:"updated_at"`
}

func (OrgChart) TableName() string { return "org_charts" }
