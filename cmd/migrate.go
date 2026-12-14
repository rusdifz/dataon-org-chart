package main

import (
	"errors"
	"fmt"
	"log"

	"dataon-org-chart/pkg/driver/database/postgre"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Apply org-chart database migrations (up)",
	RunE: func(cmd *cobra.Command, args []string) error {
		dsn, err := postgre.DSN("")
		if err != nil {
			return err
		}

		m, err := migrate.New("file://migrations", dsn)
		if err != nil {
			return err
		}
		defer func() {
			sourceErr, dbErr := m.Close()
			if sourceErr != nil {
				log.Printf("peringatan: gagal menutup source migrasi: %v", sourceErr)
			}
			if dbErr != nil {
				log.Printf("peringatan: gagal menutup koneksi migrasi: %v", dbErr)
			}
		}()

		if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return err
		}
		fmt.Println("org-chart: migrations applied")
		return nil
	},
}
