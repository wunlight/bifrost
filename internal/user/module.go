package user

import (
	"database/sql"
	"net/http"
)

type Module struct {
	service *Service
	handler *Handler
}

func NewModule(db *sql.DB) *Module {
	repo := NewRepository(db)
	svc := NewService(repo)
	return &Module{
		service: svc,
		handler: NewHandler(svc),
	}
}

func (m *Module) Service() *Service {
	return m.service
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	// mux.HandleFunc("GET /users/me", m.handler.Me)
}
