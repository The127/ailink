package api

import (
	"net/http"
	"slices"
)

// handler returns what to answer, or an error.
type handler func(request *http.Request) (any, error)

// routeGroup is routes that share their middlewares, for example the one that
// says who may call them.
type routeGroup struct {
	mux         *http.ServeMux
	middlewares []middleware
}

// with is a group that also runs the added middleware, after those of this group.
func (group routeGroup) with(added middleware) routeGroup {
	return routeGroup{mux: group.mux, middlewares: append(slices.Clone(group.middlewares), added)}
}

func (group routeGroup) handle(pattern string, handle handler) {
	next := answer(handle)
	for _, wrap := range slices.Backward(group.middlewares) {
		next = wrap(next)
	}

	group.mux.Handle(pattern, next)
}
