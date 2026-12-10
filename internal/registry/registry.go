package registry

import (
	"nbl/internal/backend"
	"nbl/internal/backend/apt"
)

var all = map[string]backend.Backend{
	"apt": apt.Apt{},
}

func Get(name string) (backend.Backend, bool) {
	b, ok := all[name]
	return b, ok
}
