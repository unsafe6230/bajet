// Package httpcontract validates real HTTP exchanges against api/openapi.yaml.
// It lives in production code only so both tests and future tooling can reuse
// the loader; no middleware is installed in the server.
package httpcontract

import (
	"context"
	"fmt"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

type Validator struct {
	doc    *openapi3.T
	router routers.Router
}

func Load(path string) (*Validator, error) {
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = false
	doc, err := loader.LoadFromFile(path)
	if err != nil {
		return nil, fmt.Errorf("load spec: %w", err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		return nil, fmt.Errorf("validate spec: %w", err)
	}
	router, err := gorillamux.NewRouter(doc)
	if err != nil {
		return nil, fmt.Errorf("build router: %w", err)
	}
	return &Validator{doc: doc, router: router}, nil
}

// Check validates one request/response pair against the document. Security is
// not re-authenticated here; handlers already enforce it.
func (v *Validator) Check(request *http.Request, response *http.Response) error {
	route, pathParams, err := v.router.FindRoute(request)
	if err != nil {
		return fmt.Errorf("route %s %s: %w", request.Method, request.URL.Path, err)
	}
	options := &openapi3filter.Options{
		AuthenticationFunc: openapi3filter.NoopAuthenticationFunc,
	}
	requestInput := &openapi3filter.RequestValidationInput{
		Request:    request,
		PathParams: pathParams,
		Route:      route,
		Options:    options,
	}
	if err := openapi3filter.ValidateRequest(request.Context(), requestInput); err != nil {
		return fmt.Errorf("request: %w", err)
	}
	responseInput := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: requestInput,
		Status:                 response.StatusCode,
		Header:                 response.Header,
		Options:                options,
		Body:                   response.Body,
	}
	if err := openapi3filter.ValidateResponse(request.Context(), responseInput); err != nil {
		return fmt.Errorf("response: %w", err)
	}
	return nil
}
