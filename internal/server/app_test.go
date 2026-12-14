package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dataon-org-chart/views"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"gorm.io/gorm"
)

func TestNewApp_RequiresInternalKeyOnOrgCharts(t *testing.T) {
	app := New(&gorm.DB{})

	req := httptest.NewRequest(http.MethodGet, "/org-charts", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", resp.StatusCode)
	}
}

func TestEmbeddedViewsRenderIndex(t *testing.T) {
	engine := html.NewFileSystem(http.FS(views.FS), ".html")
	app := fiber.New(fiber.Config{Views: engine})
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Render("index", fiber.Map{
			"InternalKey": "test-key",
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body failed: %v", err)
	}
	body := string(raw)
	if !strings.Contains(body, "Struktur Organisasi Perusahaan") {
		t.Fatalf("expected rendered HTML title in body")
	}
}
