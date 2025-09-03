package routes

import (
	"net/http"

	"github.com/mbrainard/goRestApi/internal/handlers"
)

func SetupRoutes(mux *http.ServeMux, handler *handlers.Handler) {
	SetupHealthRoute(mux, handler)
}
