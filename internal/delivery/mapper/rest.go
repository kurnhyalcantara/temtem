package mapper

import (
	"strconv"
	"time"

	examplerestv1 "github.com/kurnhyalcantara/probopass/gen/rest/example/v1"

	"github.com/kurnhyalcantara/kingler/pkg/apperror"

	"github.com/kurnhyalcantara/temtem/internal/delivery/dto"
	"github.com/kurnhyalcantara/temtem/internal/domain"
	"github.com/kurnhyalcantara/temtem/internal/usecase"
)

// The REST contract carries every scalar as a string: numbers are decimal
// strings and timestamps are RFC 3339.

func ToRESTExample(e *domain.Example) examplerestv1.Example {
	return examplerestv1.Example{
		Id:          e.ID,
		Name:        e.Name,
		Description: e.Description,
		CreatedAt:   e.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt:   e.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func FromRESTCreateExample(req *examplerestv1.CreateExampleRequest) dto.CreateExampleInput {
	return dto.CreateExampleInput{
		Name:        req.Name,
		Description: deref(req.Description),
	}
}

func FromRESTUpdateExample(id string, req *examplerestv1.UpdateExampleRequest) dto.UpdateExampleInput {
	return dto.UpdateExampleInput{
		ID:          id,
		Name:        deref(req.Name),
		Description: deref(req.Description),
	}
}

// FromRESTListExamples parses the string query parameters. A page_size that
// is not a decimal integer is a business error (ErrCodeBadRequest), like any
// other invalid input.
func FromRESTListExamples(params examplerestv1.ListExamplesParams) (dto.ListExamplesInput, error) {
	in := dto.ListExamplesInput{PageToken: deref(params.PageToken)}
	if s := deref(params.PageSize); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil {
			return in, apperror.Invalid("page_size must be a decimal integer").WithBiz(domain.ErrCodeBadRequest, domain.ClientBack)
		}
		in.PageSize = n
	}
	return in, nil
}

func ToRESTExamplePage(list *usecase.ExampleList) examplerestv1.ExamplePage {
	examples := make([]examplerestv1.Example, 0, len(list.Examples))
	for _, e := range list.Examples {
		examples = append(examples, ToRESTExample(e))
	}
	return examplerestv1.ExamplePage{
		Examples:      examples,
		NextPageToken: list.NextPageToken,
		TotalSize:     strconv.FormatInt(list.TotalSize, 10),
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
