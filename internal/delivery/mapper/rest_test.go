package mapper

import (
	"testing"
	"time"

	examplerestv1 "github.com/kurnhyalcantara/probopass/gen/rest/example/v1"

	"github.com/kurnhyalcantara/temtem/internal/domain"
	"github.com/kurnhyalcantara/temtem/internal/usecase"
)

func TestToRESTExampleUsesStringScalars(t *testing.T) {
	created := time.Date(2026, 6, 12, 12, 0, 0, 0, time.UTC)
	e := &domain.Example{ID: "id", Name: "name", Description: "desc", CreatedAt: created, UpdatedAt: created.Add(time.Hour)}

	got := ToRESTExample(e)
	if got.Id != "id" || got.Name != "name" || got.Description != "desc" {
		t.Fatalf("fields not mapped: %+v", got)
	}
	if got.CreatedAt != "2026-06-12T12:00:00Z" || got.UpdatedAt != "2026-06-12T13:00:00Z" {
		t.Fatalf("timestamps = %q, %q", got.CreatedAt, got.UpdatedAt)
	}
}

func TestToRESTExamplePage(t *testing.T) {
	page := ToRESTExamplePage(&usecase.ExampleList{
		Examples:      []*domain.Example{{ID: "a"}},
		NextPageToken: "next",
		TotalSize:     42,
	})
	if len(page.Examples) != 1 || page.NextPageToken != "next" || page.TotalSize != "42" {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestFromRESTListExamples(t *testing.T) {
	size, token := "20", "tok"
	in, err := FromRESTListExamples(examplerestv1.ListExamplesParams{PageSize: &size, PageToken: &token})
	if err != nil || in.PageSize != 20 || in.PageToken != "tok" {
		t.Fatalf("in=%+v err=%v", in, err)
	}

	in, err = FromRESTListExamples(examplerestv1.ListExamplesParams{})
	if err != nil || in.PageSize != 0 || in.PageToken != "" {
		t.Fatalf("defaults: in=%+v err=%v", in, err)
	}

	bad := "abc"
	if _, err := FromRESTListExamples(examplerestv1.ListExamplesParams{PageSize: &bad}); err == nil {
		t.Fatal("non-numeric page_size must fail")
	}
}
