package api

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gofrs/uuid/v5"
)

const (
	// maxBodyBytes is how long the body of a request can be.
	maxBodyBytes = 64 << 10
	// bodyReadTimeout is how long a caller can take to send the body.
	bodyReadTimeout = 30 * time.Second
)

// These are who has to authenticate for a route, as the API document names them.
const (
	userCaller  = "user"
	agentCaller = "agent"
)

// Huma only has these settings for the whole program.
func init() {
	huma.NewError = newRefusal
	huma.NewErrorWithContext = refuseRequest
	// A list is never null, see toWireList.
	huma.DefaultArrayNullable = false
}

// Document describes the API as OpenAPI 3.1, in JSON.
func Document() ([]byte, error) {
	described := server{}.addRoutes(chi.NewRouter()).OpenAPI()

	// Huma says that nothing else may be in a body. We take what we don't know, so
	// that a program can be newer than the server.
	for _, schema := range described.Components.Schemas.Map() {
		schema.AdditionalProperties = nil
	}

	return json.MarshalIndent(described, "", "  ")
}

// newAPI is a huma API without the pages that huma adds by itself.
func newAPI(router chi.Router) huma.API {
	config := huma.DefaultConfig("ailink", "1")
	config.OpenAPIPath, config.DocsPath, config.SchemasPath = "", "", ""
	config.CreateHooks = nil
	config.Formats = map[string]huma.Format{"application/json": huma.DefaultJSONFormat, "text/plain": refusalFormat}

	config.Components.Schemas = huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer)
	config.Components.Schemas.RegisterTypeAlias(reflect.TypeFor[uuid.UUID](), reflect.TypeFor[idSchema]())
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		userCaller:  {Type: "http", Scheme: "bearer", BearerFormat: "JWT", Description: "The JWT access token of a person"},
		agentCaller: {Type: "http", Scheme: "bearer", Description: "The token an AI got for its invite code"},
	}

	return humachi.New(router.With(speakOnlyJSON, middleware.SetHeader("Cache-Control", "no-store")), config)
}

// speakOnlyJSON hides the headers by which huma would choose another format.
func speakOnlyJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		request = request.Clone(request.Context())
		request.Header.Del("Accept")
		request.Header.Del("Content-Type")
		next.ServeHTTP(response, request)
	})
}

// idSchema describes a uuid.UUID, which huma takes for any text.
type idSchema struct{}

// Schema implements huma.SchemaProvider.
func (idSchema) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Format: "uuid"}
}

// authenticatedBy is a group of routes that only the caller can use whom the
// middleware lets through.
func authenticatedBy(api huma.API, caller string, authenticate humaMiddleware) *huma.Group {
	group := huma.NewGroup(api)
	group.UseMiddleware(authenticate)
	group.UseSimpleModifier(func(operation *huma.Operation) {
		operation.Security = []map[string][]string{{caller: {}}}
	})

	return group
}

type humaMiddleware = func(ctx huma.Context, next func(huma.Context))

// done is the answer of a route that has nothing to say.
type done struct{}

// Schema implements huma.SchemaProvider.
func (done) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Description: "Nothing that a caller needs"}
}

// answered is an answer as huma wants it.
type answered[Answer any] struct {
	Body Answer
}

// handle adds a route. The ID is its name in generated clients.
func handle[Input, Answer any](
	api huma.API, id, pattern string, handler func(ctx context.Context, input *Input) (Answer, error), middlewares ...humaMiddleware,
) {
	method, path, _ := strings.Cut(pattern, " ")
	operation := huma.Operation{
		OperationID: id, Method: method, Path: path, Middlewares: middlewares,
		MaxBodyBytes: maxBodyBytes, BodyReadTimeout: bodyReadTimeout,
		// The handlers do that, and say in our words what is wrong.
		SkipValidateBody: true,
	}

	huma.Register(api, operation, func(ctx context.Context, input *Input) (*answered[Answer], error) {
		answer, err := handler(ctx, input)
		if err != nil {
			return nil, toRefusal(ctx, err)
		}

		return &answered[Answer]{Body: answer}, nil
	})
}
