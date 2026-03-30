package httpx

import "net/http"

type ServiceModule interface {
	RegisterService(mux *http.ServeMux)
}

type Registry struct {
	modules []ServiceModule
}

func (r *Registry) RegisterService(m ServiceModule) {
	r.modules = append(r.modules, m)
}

func (r *Registry) Boot(mux *http.ServeMux) {
	for _, m := range r.modules {
		m.RegisterService(mux)
	}
}
