package api

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"dataon-org-chart/internal/server"
	"dataon-org-chart/pkg/driver/database/postgre"

	"github.com/gofiber/fiber/v2/middleware/adaptor"
)

var (
	once    sync.Once
	handler http.HandlerFunc
	initErr error
)

// Handler is the Vercel serverless entrypoint forwarding all requests to Fiber.
func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {
		db, err := postgre.Init("")
		if err != nil {
			initErr = err
			return
		}
		handler = adaptor.FiberApp(server.New(db))
	})

	if initErr != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		if err := json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"message": "Database initialization failed",
			"error":   initErr.Error(),
		}); err != nil {
			log.Printf("gagal menulis response error: %v", err)
		}
		return
	}

	r.RequestURI = r.URL.String()
	handler(w, r)
}
