package api

import (
	"net/http"
	"slices"
)

// routeGroup is routes that share their middlewares, for example the one that
// says who may call them.
type routeGroup struct {
	mux         *http.ServeMux
	middlewares []middleware
	// caller is who has to authenticate for these routes, for the API document.
	caller caller
	// operations collects every route for the API document.
	operations *[]operation
}

// with is a group that also runs the added middleware, after those of this group.
func (group routeGroup) with(added middleware) routeGroup {
	group.middlewares = append(slices.Clone(group.middlewares), added)

	return group
}

// authenticatedBy is a group that only the caller can use whom the middleware
// lets through.
func (group routeGroup) authenticatedBy(caller caller, authenticate middleware) routeGroup {
	group.caller = caller

	return group.with(authenticate)
}

// handle adds a route. The API document takes the types of the body and the
// answer from the handler, so the two can't disagree. The ID is the name of the
// route in generated clients.
func (group routeGroup) handle[Body, Answer any](
	id, pattern string, handle func(request requestWith[Body]) (Answer, error), parameters ...queryParameter,
) {
	next := answer(func(request *http.Request) (any, error) { return handle(requestWith[Body]{Request: request}) })
	for _, wrap := range slices.Backward(group.middlewares) {
		next = wrap(next)
	}

	group.mux.Handle(pattern, next)

	*group.operations = append(*group.operations, operation{
		id: id, pattern: pattern, caller: group.caller, parameters: parameters,
		body: *new(Body), answer: *new(Answer),
	})
}
