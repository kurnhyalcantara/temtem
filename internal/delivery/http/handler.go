// Package httpdelivery is the REST inbound adapter: the implementation of the
// oapi-codegen strict server generated from the probopass OpenAPI contract
// (gen/rest/example/v1), mounted on a kingler httpapi chi router. Like the
// gRPC adapter it only validates, maps, and delegates to the usecase.
//
// Handlers return only the payload under Data; the httpapi Envelope
// middleware fills code, code_client, title, and detail. Errors are returned
// as-is and rendered by the httpapi Renderer (business errors as HTTP 200
// RFC 7807 documents).
package httpdelivery

import (
	"context"

	"github.com/go-chi/chi/v5"
	examplerestv1 "github.com/kurnhyalcantara/probopass/gen/rest/example/v1"

	"github.com/kurnhyalcantara/kingler/pkg/errcatalog"
	"github.com/kurnhyalcantara/kingler/pkg/httpapi"

	"github.com/kurnhyalcantara/temtem/internal/delivery/dto"
	"github.com/kurnhyalcantara/temtem/internal/delivery/mapper"
	"github.com/kurnhyalcantara/temtem/internal/domain"
	"github.com/kurnhyalcantara/temtem/internal/usecase"
	"github.com/kurnhyalcantara/temtem/internal/validator"
)

type Handler struct {
	usecase   usecase.Usecase
	validator *validator.Validator
}

var _ examplerestv1.StrictServerInterface = (*Handler)(nil)

func NewHandler(uc usecase.Usecase, val *validator.Validator) *Handler {
	return &Handler{usecase: uc, validator: val}
}

// Renderer is how this service renders REST responses: titles and details
// from the catalog, and a request the server cannot decode (malformed body or
// parameter) reported as ErrCodeBadRequest.
func Renderer(catalog errcatalog.Catalog) httpapi.Renderer {
	return httpapi.Renderer{
		Catalog:              catalog,
		BadRequestCode:       domain.ErrCodeBadRequest,
		BadRequestClientCode: domain.ClientBack,
	}
}

// Register mounts the example routes on r (an httpapi.NewRouter router).
func Register(r chi.Router, h *Handler, rend httpapi.Renderer) {
	strict := examplerestv1.NewStrictHandlerWithOptions(h, nil, examplerestv1.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  rend.RequestError,
		ResponseErrorHandlerFunc: rend.Error,
	})
	examplerestv1.HandlerWithOptions(strict, examplerestv1.ChiServerOptions{
		BaseRouter:       r,
		ErrorHandlerFunc: rend.RequestError,
	})
}

func (h *Handler) CreateExample(ctx context.Context, req examplerestv1.CreateExampleRequestObject) (examplerestv1.CreateExampleResponseObject, error) {
	in := mapper.FromRESTCreateExample(req.Body)
	if err := h.validator.CreateExample(in); err != nil {
		return nil, err
	}

	e, err := h.usecase.Create(ctx, in.Name, in.Description)
	if err != nil {
		return nil, err
	}
	return examplerestv1.CreateExample200JSONResponse{Data: examplerestv1.ExampleResult{Example: mapper.ToRESTExample(e)}}, nil
}

func (h *Handler) GetExample(ctx context.Context, req examplerestv1.GetExampleRequestObject) (examplerestv1.GetExampleResponseObject, error) {
	in := dto.GetExampleInput{ID: req.Id}
	if err := h.validator.GetExample(in); err != nil {
		return nil, err
	}

	e, err := h.usecase.Get(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	return examplerestv1.GetExample200JSONResponse{Data: examplerestv1.ExampleResult{Example: mapper.ToRESTExample(e)}}, nil
}

func (h *Handler) ListExamples(ctx context.Context, req examplerestv1.ListExamplesRequestObject) (examplerestv1.ListExamplesResponseObject, error) {
	in, err := mapper.FromRESTListExamples(req.Params)
	if err != nil {
		return nil, err
	}
	if err := h.validator.ListExamples(in); err != nil {
		return nil, err
	}

	list, err := h.usecase.List(ctx, in.PageSize, in.PageToken)
	if err != nil {
		return nil, err
	}
	return examplerestv1.ListExamples200JSONResponse{Data: mapper.ToRESTExamplePage(list)}, nil
}

func (h *Handler) UpdateExample(ctx context.Context, req examplerestv1.UpdateExampleRequestObject) (examplerestv1.UpdateExampleResponseObject, error) {
	in := mapper.FromRESTUpdateExample(req.Id, req.Body)
	if err := h.validator.UpdateExample(in); err != nil {
		return nil, err
	}

	e, err := h.usecase.Update(ctx, in.ID, in.Name, in.Description)
	if err != nil {
		return nil, err
	}
	return examplerestv1.UpdateExample200JSONResponse{Data: examplerestv1.ExampleResult{Example: mapper.ToRESTExample(e)}}, nil
}

func (h *Handler) DeleteExample(ctx context.Context, req examplerestv1.DeleteExampleRequestObject) (examplerestv1.DeleteExampleResponseObject, error) {
	in := dto.DeleteExampleInput{ID: req.Id}
	if err := h.validator.DeleteExample(in); err != nil {
		return nil, err
	}

	if err := h.usecase.Delete(ctx, in.ID); err != nil {
		return nil, err
	}
	return examplerestv1.DeleteExample200JSONResponse{Data: examplerestv1.Empty{}}, nil
}
