package api

import (
	"ailink/internal/server/models"
	"ailink/internal/wire"
	"context"
	"encoding/json"
	"io"
	"iter"
	"net/http"
	"reflect"
	"strconv"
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
	// maxBodyBytesWithImages also has room for the images of a message in Base64,
	// which makes 4 bytes out of 3.
	maxBodyBytesWithImages = maxBodyBytes + models.MostImages*(models.MostImageBytes+2)/3*4
	// imageUploadTimeout lets someone with a slow connection send them.
	imageUploadTimeout = 5 * time.Minute
)

// These are who has to authenticate for a route, as the API document names them.
const (
	userCaller  = "user"
	agentCaller = "agent"
)

func init() {
	// A list is never null, see toWireList. Huma only has this setting for the
	// whole program.
	huma.DefaultArrayNullable = false
}

// Document describes the API as OpenAPI 3.1, in JSON.
func Document() ([]byte, error) {
	return json.MarshalIndent(server{}.addRoutes(chi.NewRouter()).OpenAPI(), "", "  ")
}

func newAPI(router chi.Router) huma.API {
	config := huma.DefaultConfig("ailink", "1")
	config.OpenAPIPath = "/api/openapi"
	// The page would load its code from elsewhere, which our security policy forbids.
	config.DocsPath = ""
	// These would add a link to its schema to every answer.
	config.SchemasPath, config.CreateHooks = "", nil

	config.Components.Schemas.RegisterTypeAlias(reflect.TypeFor[uuid.UUID](), reflect.TypeFor[idSchema]())
	// A pointer is described as a value or null.
	config.Components.Schemas.RegisterTypeAlias(reflect.TypeFor[wire.RoomChoice[string]](), reflect.TypeFor[*string]())
	config.Components.Schemas.RegisterTypeAlias(reflect.TypeFor[wire.RoomChoice[bool]](), reflect.TypeFor[*bool]())
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		userCaller:  {Type: "http", Scheme: "bearer", BearerFormat: "JWT", Description: "The JWT access token of a person"},
		agentCaller: {Type: "http", Scheme: "bearer", Description: "The token an AI got for its invite code"},
	}

	return humachi.New(router.With(middleware.SetHeader("Cache-Control", "no-store")), config)
}

// ignoreUnknownFields takes a request with more in it than the server knows,
// because a program can be newer than the server. Huma's own setting for this
// describes every type as a map of anything, which spoils generated clients.
func ignoreUnknownFields(api huma.API) {
	for _, schema := range api.OpenAPI().Components.Schemas.Map() {
		schema.AdditionalProperties = nil
	}
}

// describeNullChoices adds null to the values that a field can have, if it can be
// null. Huma takes null there, but its description would forbid it, and generated
// clients couldn't send it.
func describeNullChoices(api huma.API) {
	for _, schema := range api.OpenAPI().Components.Schemas.Map() {
		for _, field := range schema.Properties {
			if field.Nullable && len(field.Enum) > 0 {
				field.Enum = append(field.Enum, nil)
			}
		}
	}
}

// idSchema describes a uuid.UUID, which huma takes for any text.
type idSchema struct{}

// Schema implements huma.SchemaProvider.
func (idSchema) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Format: "uuid"}
}

type humaMiddleware = func(ctx huma.Context, next func(huma.Context))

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

// answered is an answer as huma wants it.
type answered[Answer any] struct {
	Body Answer
}

// handle adds a route. The ID is its name in generated clients.
func handle[Input, Answer any](
	api huma.API, id, pattern string, handler func(ctx context.Context, input *Input) (Answer, error), middlewares ...humaMiddleware,
) {
	register(api, operationFor(id, pattern, middlewares), handler)
}

func register[Input, Answer any](api huma.API, operation huma.Operation, handler func(ctx context.Context, input *Input) (Answer, error)) {
	huma.Register(api, operation, func(ctx context.Context, input *Input) (*answered[Answer], error) {
		answer, err := withCaller(ctx, input, handler)
		if err != nil {
			return nil, toStatusError(ctx, err)
		}

		return &answered[Answer]{Body: answer}, nil
	})
}

// handleWithImages is like handle, for a request that can hold images.
func handleWithImages[Input, Answer any](api huma.API, id, pattern string, handler func(ctx context.Context, input *Input) (Answer, error)) {
	operation := operationFor(id, pattern, nil)
	operation.MaxBodyBytes, operation.BodyReadTimeout = maxBodyBytesWithImages, imageUploadTimeout

	register(api, operation, handler)
}

// imageAnswer is an image as huma wants it.
type imageAnswer struct {
	ContentType string `header:"Content-Type"`
	Body        []byte
}

// handleImage adds a route that answers with an image. Its type is the one that
// the server found out, and nosniff keeps a browser from guessing another one.
func handleImage[Input any](api huma.API, id, pattern string, handler func(ctx context.Context, input *Input) (models.Image, error)) {
	operation := operationFor(id, pattern, nil)
	operation.Responses = map[string]*huma.Response{
		strconv.Itoa(http.StatusOK): {
			Description: "The image",
			Content:     map[string]*huma.MediaType{"image/*": {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}}},
		},
	}

	huma.Register(api, operation, func(ctx context.Context, input *Input) (*imageAnswer, error) {
		image, err := withCaller(ctx, input, handler)
		if err != nil {
			return nil, toStatusError(ctx, err)
		}

		return &imageAnswer{ContentType: image.ContentType, Body: image.Content}, nil
	})
}

// markdownAnswer is a Markdown file as huma wants it.
type markdownAnswer struct {
	ContentType string `header:"Content-Type"`
	Body        func(huma.Context)
}

// handleMarkdownFile adds a route that answers with a Markdown file, one part after
// the other. If the first part fails, the answer is an error like on any other route.
func handleMarkdownFile[Input any](api huma.API, id, pattern string, handler func(ctx context.Context, input *Input) iter.Seq2[string, error]) {
	operation := operationFor(id, pattern, nil)
	operation.Responses = map[string]*huma.Response{
		strconv.Itoa(http.StatusOK): {
			Description: "The file. If the connection ends early, the file isn't complete",
			Content:     map[string]*huma.MediaType{"text/markdown": {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}}},
		},
	}

	huma.Register(api, operation, func(ctx context.Context, input *Input) (*markdownAnswer, error) {
		parts, err := withCaller(ctx, input, func(ctx context.Context, input *Input) (iter.Seq2[string, error], error) {
			return handler(ctx, input), nil
		})
		if err != nil {
			return nil, toStatusError(ctx, err)
		}

		nextPart, stop := iter.Pull2(parts)

		firstPart, err, _ := nextPart()
		if err != nil {
			stop()
			return nil, toStatusError(ctx, err)
		}

		return &markdownAnswer{ContentType: "text/markdown; charset=utf-8", Body: func(answer huma.Context) {
			defer stop()

			sendParts(ctx, answer.BodyWriter(), firstPart, nextPart)
		}}, nil
	})
}

// sendParts ends the connection if a part fails. The status is already sent then, and
// ending the answer as usual would make the file look complete.
func sendParts(ctx context.Context, body io.Writer, part string, nextPart func() (string, error, bool)) {
	for hasPart := true; hasPart; {
		if _, err := io.WriteString(body, part); err != nil {
			// The caller went away, so there is nobody to tell.
			panic(http.ErrAbortHandler)
		}

		var err error

		part, err, hasPart = nextPart()
		if err != nil {
			// This logs what isn't meant for the caller. There is no status left to send.
			_ = toStatusError(ctx, err)

			panic(http.ErrAbortHandler)
		}
	}
}

// handleSilently adds a route that answers with a 204 and no body.
func handleSilently[Input any](api huma.API, id, pattern string, handler func(ctx context.Context, input *Input) error) {
	huma.Register(api, operationFor(id, pattern, nil), func(ctx context.Context, input *Input) (*struct{}, error) {
		_, err := withCaller(ctx, input, func(ctx context.Context, input *Input) (struct{}, error) { return struct{}{}, handler(ctx, input) })
		if err != nil {
			return nil, toStatusError(ctx, err)
		}

		return nil, nil
	})
}

// withCaller runs the handler, after it has filled in who calls.
func withCaller[Input, Answer any](ctx context.Context, input *Input, handler func(ctx context.Context, input *Input) (Answer, error)) (Answer, error) {
	if caller, asks := any(input).(callerInput); asks {
		if err := caller.readCaller(ctx); err != nil {
			var none Answer

			return none, err
		}
	}

	return handler(ctx, input)
}

func operationFor(id, pattern string, middlewares huma.Middlewares) huma.Operation {
	method, path, _ := strings.Cut(pattern, " ")

	return huma.Operation{OperationID: id, Method: method, Path: path, Middlewares: middlewares, MaxBodyBytes: maxBodyBytes}
}
