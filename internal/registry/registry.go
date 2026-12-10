package registry

import (
	"nbl/internal/backend"
	"nbl/internal/backend/apt"
)

// all elenca i backend ufficiali, indicizzati per nome.
var all = map[string]backend.Backend{
	"apt": apt.Apt{},
}

// Get restituisce il backend con quel nome.
func Get(name string) (backend.Backend, bool) {
	b, ok := all[name]
	return b, ok
}
