package server

import (
	"database/sql"
	"net/http"

	"github.com/wunlight/bifrost/internal/config"
)

type Deps struct {
	DB     *sql.DB
	Config config.Config
}

func NewRouter(deps Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)

	for _, m := range newModules(deps) {
		m.RegisterRoutes(mux)
	}

	return mux
}

type Registrar interface {
	RegisterRoutes(mux *http.ServeMux)
}
