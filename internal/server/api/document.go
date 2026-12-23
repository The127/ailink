package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strings"

	"github.com/gofrs/uuid/v5"
	"github.com/swaggest/jsonschema-go"
	"github.com/swaggest/openapi-go"
	"github.com/swaggest/openapi-go/openapi31"
)

// caller is who has to authenticate for a route. It is empty for a route that
// anyone may call.
type caller string

const (
	userCaller  caller = "user"
	agentCaller caller = "agent"
)

// noBody is the body of a request that has none.
type noBody struct{}

// queryParameter is an ID that a caller may add to the path.
type queryParameter struct {
	name        string
	description string
}

// operation is what the API document says about a route.
type operation struct {
	id         string
	pattern    string
	caller     caller
	parameters []queryParameter
	body       any
	answer     any
}

var pathParameterPattern = regexp.MustCompile(`{(\w+)}`)

// Document describes the API as OpenAPI 3.1, in JSON.
func Document() ([]byte, error) {
	reflector := newReflector()
	for _, described := range (server{}).addRoutes(http.NewServeMux()) {
		if err := addOperation(reflector, described); err != nil {
			return nil, fmt.Errorf("describing %s: %w", described.pattern, err)
		}
	}

	return json.MarshalIndent(reflector.Spec, "", "  ")
}

func newReflector() *openapi31.Reflector {
	reflector := openapi31.NewReflector()
	reflector.Spec.Info.WithTitle("ailink").WithVersion("1")
	reflector.Spec.SetHTTPBearerTokenSecurity(string(userCaller), "JWT", "The JWT access token of a person")
	reflector.Spec.SetHTTPBearerTokenSecurity(string(agentCaller), "", "The token an AI got for its invite code")

	idSchema := jsonschema.Schema{}
	idSchema.WithType(jsonschema.String.Type()).WithFormat("uuid")
	reflector.AddTypeMapping(uuid.UUID{}, idSchema)

	reflector.DefaultOptions = append(reflector.DefaultOptions,
		jsonschema.InterceptDefName(func(described reflect.Type, _ string) string { return described.Name() }),
		// A list is never null, see toWireList.
		jsonschema.InterceptNullability(func(params jsonschema.InterceptNullabilityParams) {
			if params.NullAdded && params.Type.Kind() == reflect.Slice {
				params.Schema.WithType(jsonschema.Array.Type())
			}
		}),
		jsonschema.InterceptProp(requireUnlessOmitted),
	)

	return reflector
}

// requireUnlessOmitted says that a field is always there, unless its JSON tag
// lets it be left out.
func requireUnlessOmitted(params jsonschema.InterceptPropParams) error {
	tag, isJSON := params.Field.Tag.Lookup("json")
	if params.Processed && isJSON && !strings.Contains(tag, ",omitempty") {
		params.ParentSchema.Required = append(params.ParentSchema.Required, params.Name)
	}

	return nil
}

func addOperation(reflector *openapi31.Reflector, described operation) error {
	method, path, _ := strings.Cut(described.pattern, " ")

	documented, err := reflector.NewOperationContext(method, path)
	if err != nil {
		return err
	}

	documented.SetID(described.id)

	if described.caller != "" {
		documented.AddSecurity(string(described.caller))
	}

	if parameters := urlParameters(path, described.parameters); parameters != nil {
		documented.AddReqStructure(parameters)
	}

	if described.body != any(noBody{}) {
		documented.AddReqStructure(described.body, func(unit *openapi.ContentUnit) { unit.Customize = requireBody })
	}

	documented.AddRespStructure(described.answer)
	documented.AddRespStructure("", openapi.WithContentType("text/plain"), func(unit *openapi.ContentUnit) {
		unit.IsDefault = true
		unit.Description = "Why the request was refused, in one line"
	})

	return reflector.AddOperation(documented)
}

func requireBody(content openapi.ContentOrReference) {
	if body, isBody := content.(*openapi31.RequestBodyOrReference); isBody {
		body.RequestBodyEns().WithRequired(true)
	}
}

// urlParameters is a struct with a field for each parameter in the path and the
// query, which is how the library wants them. All of them are IDs.
func urlParameters(path string, queryParameters []queryParameter) any {
	var fields []reflect.StructField

	for _, found := range pathParameterPattern.FindAllStringSubmatch(path, -1) {
		fields = append(fields, idField(found[1], fmt.Sprintf("path:%q", found[1])))
	}

	for _, parameter := range queryParameters {
		fields = append(fields, idField(parameter.name, fmt.Sprintf("query:%q description:%q", parameter.name, parameter.description)))
	}

	if fields == nil {
		return nil
	}

	return reflect.New(reflect.StructOf(fields)).Interface()
}

func idField(name, tag string) reflect.StructField {
	return reflect.StructField{
		Name: strings.ToUpper(name[:1]) + name[1:], Type: reflect.TypeFor[uuid.UUID](), Tag: reflect.StructTag(tag),
	}
}
