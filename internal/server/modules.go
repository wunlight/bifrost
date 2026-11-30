package server

import (
	"github.com/wunlight/bifrost/internal/auth"
	"github.com/wunlight/bifrost/internal/user"
)

func newModules(deps Deps) []Registrar {
	userMod := user.NewModule(deps.DB)
	authMod := auth.NewModule(userMod.Service(), deps.Config.JWTSecret)

	return []Registrar{
		userMod,
		authMod,
	}
}
