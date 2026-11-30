package auth

import (
	"net/http"

	"github.com/wunlight/bifrost/internal/user"
)

type Module struct {
	handler *Handler
}

func NewModule(userSvc *user.Service, jwtSecret string) *Module {
	svc := NewService(userSvc, jwtSecret)
	return &Module{handler: NewHandler(svc)}
}

func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /register", m.handler.Register)
}
