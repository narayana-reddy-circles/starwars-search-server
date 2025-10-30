package graphql

import (
	"github.com/narayan/starwars-search-server/internal/core"
)

type Resolver struct {
	service *core.Service
}

func NewResolver(service *core.Service) *Resolver {
	return &Resolver{
		service: service,
	}
}

