package main

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"dataon-org-chart/internal/model"
	"dataon-org-chart/pkg/driver/database/postgre"
)

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Seed organization hierarchy data (insert-only, safe to re-run)",
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := postgre.Init("")
		if err != nil {
			return err
		}
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		defer func() {
			if closeErr := sqlDB.Close(); closeErr != nil {
				log.Printf("gagal menutup koneksi database: %v", closeErr)
			}
		}()

		if err := seedOrgCharts(db); err != nil {
			return err
		}
		fmt.Println("org-chart: seed complete")
		return nil
	},
}

type orgChartSeed struct {
	Code       string
	Name       string
	ParentCode string // kosong "" artinya Root (Level 1)
	Level      int8
}

// Urutan wajib dari parent (Level 1) ke child (Level 5)
var seedOrgChartData = []orgChartSeed{
	// Level 1
	{"BOD00001", "Board of Directors", "", 1},

	// Level 2
	{"DVS00001", "Information Technology", "BOD00001", 2},
	{"DVS00014", "Human Resource", "BOD00001", 2},
	{"DVS00003", "Marketing and Sales", "BOD00001", 2},
	{"DVS00015", "Finance", "BOD00001", 2},
	{"SPRJT0001", "Special Project", "BOD00001", 2},

	// Level 3
	{"ITSDERP", "ERP Development", "DVS00001", 3},
	{"DVS00007", "IT Support", "DVS00001", 3},
	{"IMPOVS", "Implementation - AT", "DVS00001", 3},
	{"ITSFERP", "ERP Implementation", "DVS00001", 3},
	{"ITQA", "HR Development", "DVS00014", 3},
	{"DVS00013", "General Affairs", "DVS00014", 3},
	{"DVS00016", "Training", "DVS00014", 3},
	{"DVS00017", "Sales", "DVS00003", 3},
	{"PURC", "Purchasing", "DVS00003", 3},
	{"PMJ0001", "PM Jakarta", "SPRJT0001", 3},
	{"DKR0001", "Dekorey", "SPRJT0001", 3},

	// Level 4
	{"DVS00005", "Tech Development", "ITSDERP", 4},

	// Level 5
	{"DVS00008", "Software Maintenance", "DVS00005", 5},
	{"DVS00012", "Quality Assurance", "DVS00005", 5},
}

func seedOrgCharts(db *gorm.DB) error {
	for _, n := range seedOrgChartData {
		var parentID *int
		if n.ParentCode != "" {
			var parent model.OrgChart
			if err := db.Where("code = ?", n.ParentCode).First(&parent).Error; err != nil {
				return fmt.Errorf("parent %s untuk %s tidak ditemukan: %w", n.ParentCode, n.Code, err)
			}
			id := parent.ID
			parentID = &id
		}

		var row model.OrgChart
		if err := db.Where(model.OrgChart{Code: n.Code}).
			Attrs(model.OrgChart{
				Name:     n.Name,
				ParentID: parentID,
				Level:    n.Level,
			}).
			FirstOrCreate(&row).Error; err != nil {
			return err
		}
	}
	return nil
}
