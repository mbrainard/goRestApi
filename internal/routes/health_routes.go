package routes

import (
	"net/http"

	"github.com/mbrainard/goRestApi/internal/handlers"
)

func SetupHealthRoute(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("/health", handler.HealthHandler())
}
