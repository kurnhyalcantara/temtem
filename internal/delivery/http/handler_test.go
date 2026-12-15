package httpdelivery_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kurnhyalcantara/kingler/pkg/apperror"
	"github.com/kurnhyalcantara/kingler/pkg/errcatalog"
	"github.com/kurnhyalcantara/kingler/pkg/httpapi"
	_validator "github.com/kurnhyalcantara/kingler/pkg/platform/validator"

	httpdelivery "github.com/kurnhyalcantara/temtem/internal/delivery/http"
	"github.com/kurnhyalcantara/temtem/internal/domain"
	"github.com/kurnhyalcantara/temtem/internal/usecase"
	"github.com/kurnhyalcantara/temtem/internal/validator"
)

const knownID = "6f1c1d0e-8c53-4a7e-9d0f-0c3b2f6a9e11"

// fakeUsecase serves one known example and reports everything else as not
// found, the way the real usecase does.
type fakeUsecase struct{ usecase.Usecase }

func (fakeUsecase) Get(_ context.Context, id string) (*domain.Example, error) {
	if id != knownID {
		return nil, apperror.NotFound("example not found").WithBiz(domain.ErrCodeExampleNotFound, domain.ClientBack)
	}
	return &domain.Example{ID: id, Name: "demo", CreatedAt: time.Unix(0, 0), UpdatedAt: time.Unix(0, 0)}, nil
}

func (fakeUsecase) Delete(_ context.Context, id string) error {
	if id != knownID {
		return apperror.NotFound("example not found").WithBiz(domain.ErrCodeExampleNotFound, domain.ClientBack)
	}
	return nil
}

func testCatalog() errcatalog.Catalog {
	return errcatalog.Static{General: map[string]errcatalog.Message{
		domain.ErrCodeExampleNotFound: {Title: "Data tidak ditemukan", Desc: "Data yang dicari tidak ditemukan."},
		domain.ErrCodeBadRequest:      {Title: "Permintaan tidak valid", Desc: "Periksa kembali data yang Anda kirim."},
		"00":                          {Title: "Berhasil", Desc: "Permintaan berhasil diproses."},
	}}
}

// newServer runs the real REST stack end to end: chi router with the httpapi
// middleware -> generated strict server -> handler -> validator/usecase ->
// httpapi Renderer.
func newServer(t *testing.T, callers ...string) *httptest.Server {
	t.Helper()

	rend := httpdelivery.Renderer(testCatalog())
	router := httpapi.NewRouter(httpapi.RouterConfig{
		Renderer: rend,
		Callers:  httpapi.CallerConfig{Allowed: callers},
	})
	httpdelivery.Register(router, httpdelivery.NewHandler(fakeUsecase{}, validator.New(_validator.New())), rend)

	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)
	return srv
}

func call(t *testing.T, method, url, body string, headers ...string) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, _ := io.ReadAll(resp.Body)
	out := map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("body is not JSON: %q", raw)
	}
	return resp.StatusCode, out
}

func TestRESTNotFoundIsBusinessError(t *testing.T) {
	srv := newServer(t)

	status, body := call(t, http.MethodGet, srv.URL+"/api/v1/examples/0b5c2a1e-1111-4222-8333-444455556666", "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%v)", status, body)
	}
	if body["code"] != domain.ErrCodeExampleNotFound || body["code_client"] != domain.ClientBack {
		t.Fatalf("unexpected codes: %v", body)
	}
	if body["title"] != "Data tidak ditemukan" || body["detail"] == "" || body["instance"] != "/api/v1/examples/0b5c2a1e-1111-4222-8333-444455556666" {
		t.Fatalf("problem fields missing: %v", body)
	}
}

func TestRESTValidationErrorIsBusinessError(t *testing.T) {
	srv := newServer(t)

	status, body := call(t, http.MethodGet, srv.URL+"/api/v1/examples/not-a-uuid", "")

	if status != http.StatusOK || body["code"] != domain.ErrCodeBadRequest {
		t.Fatalf("status=%d body=%v", status, body)
	}
}

func TestRESTMalformedBodyUsesBadRequestCode(t *testing.T) {
	srv := newServer(t)

	status, body := call(t, http.MethodPost, srv.URL+"/api/v1/examples", `{"name": }`)

	if status != http.StatusOK || body["code"] != domain.ErrCodeBadRequest || body["code_client"] != domain.ClientBack {
		t.Fatalf("status=%d body=%v", status, body)
	}
}

func TestRESTSuccessIsEnvelopeWithSnakeCaseData(t *testing.T) {
	srv := newServer(t)

	status, body := call(t, http.MethodGet, srv.URL+"/api/v1/examples/"+knownID, "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, body=%v", status, body)
	}
	if body["code"] != "00" || body["code_client"] != "00" || body["title"] != "Berhasil" || body["detail"] != "Permintaan berhasil diproses." {
		t.Fatalf("unexpected envelope: %v", body)
	}
	data, _ := body["data"].(map[string]any)
	example, _ := data["example"].(map[string]any)
	if example["id"] != knownID {
		t.Fatalf("unexpected body: %v", body)
	}
	if _, ok := example["created_at"]; !ok {
		t.Fatalf("expected snake_case field created_at: %v", example)
	}
}

func TestRESTMalformedQueryParamIsBusinessError(t *testing.T) {
	srv := newServer(t)

	status, body := call(t, http.MethodGet, srv.URL+"/api/v1/examples?page_size=abc", "")

	if status != http.StatusOK || body["code"] != domain.ErrCodeBadRequest || body["code_client"] != domain.ClientBack {
		t.Fatalf("status=%d body=%v", status, body)
	}
}

func TestRESTDeleteReturnsEmptyData(t *testing.T) {
	srv := newServer(t)

	status, body := call(t, http.MethodDelete, srv.URL+"/api/v1/examples/"+knownID, "")

	if status != http.StatusOK || body["code"] != "00" {
		t.Fatalf("status=%d body=%v", status, body)
	}
	if data, ok := body["data"].(map[string]any); !ok || len(data) != 0 {
		t.Fatalf("data = %v, want {}", body["data"])
	}
}

func TestRESTRejectsCallerNotOnAllowlist(t *testing.T) {
	const bff = "spiffe://cluster.local/ns/corporate-portal/sa/bff"
	srv := newServer(t, bff)

	status, body := call(t, http.MethodGet, srv.URL+"/api/v1/examples/"+knownID, "",
		httpapi.HeaderXFCC, "By=spiffe://cluster.local/ns/temtem/sa/temtem;URI=spiffe://cluster.local/ns/payments/sa/payments")
	if status != http.StatusForbidden || body["code"] != httpapi.DefaultAccessDeniedCode {
		t.Fatalf("other service: status=%d body=%v", status, body)
	}

	status, body = call(t, http.MethodGet, srv.URL+"/api/v1/examples/"+knownID, "",
		httpapi.HeaderXFCC, "By=spiffe://cluster.local/ns/temtem/sa/temtem;URI="+bff)
	if status != http.StatusOK || body["code"] != "00" {
		t.Fatalf("bff: status=%d body=%v", status, body)
	}
}
