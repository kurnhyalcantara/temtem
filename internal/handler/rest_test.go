package handler_test

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	examplev1 "github.com/kurnhyalcantara/probopass/gen/go/probopass/example/v1"

	"github.com/kurnhyalcantara/kingler/pkg/apperror"
	"github.com/kurnhyalcantara/kingler/pkg/errcatalog"
	"github.com/kurnhyalcantara/kingler/pkg/middleware"
	_grpc "github.com/kurnhyalcantara/kingler/pkg/platform/grpc"
	_validator "github.com/kurnhyalcantara/kingler/pkg/platform/validator"

	"github.com/kurnhyalcantara/temtem/internal/domain"
	"github.com/kurnhyalcantara/temtem/internal/handler"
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

func testCatalog() errcatalog.Catalog {
	return errcatalog.Static{General: map[string]errcatalog.Message{
		domain.ErrCodeExampleNotFound: {Title: "Data tidak ditemukan", Desc: "Data yang dicari tidak ditemukan."},
		domain.ErrCodeBadRequest:      {Title: "Permintaan tidak valid", Desc: "Periksa kembali data yang Anda kirim."},
		"00":                          {Title: "Berhasil", Desc: "Permintaan berhasil diproses."},
	}}
}

// newGateway runs the real stack end to end: HTTP -> grpc-gateway -> loopback
// gRPC -> AppError interceptor -> handler -> validator/usecase.
func newGateway(t *testing.T) *httptest.Server {
	t.Helper()

	srv, _ := _grpc.NewServer(middleware.AppError())
	examplev1.RegisterExampleServiceServer(srv, handler.NewHandler(fakeUsecase{}, validator.New(_validator.New())))

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := _grpc.NewLoopbackClient(lis.Addr().(*net.TCPAddr).Port)
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	mux := _grpc.NewGatewayMux(middleware.GatewayOptions(handler.ErrorPolicy(testCatalog()))...)
	if err := handler.RegisterREST(context.Background(), mux, conn); err != nil {
		t.Fatalf("register rest: %v", err)
	}

	gw := httptest.NewServer(mux)
	t.Cleanup(gw.Close)
	return gw
}

func call(t *testing.T, method, url, body string) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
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
	gw := newGateway(t)

	status, body := call(t, http.MethodGet, gw.URL+"/v1/examples/0b5c2a1e-1111-4222-8333-444455556666", "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%v)", status, body)
	}
	if body["code"] != domain.ErrCodeExampleNotFound || body["code_client"] != domain.ClientBack {
		t.Fatalf("unexpected codes: %v", body)
	}
	if body["title"] != "Data tidak ditemukan" || body["detail"] == "" || body["instance"] != "/v1/examples/0b5c2a1e-1111-4222-8333-444455556666" {
		t.Fatalf("problem fields missing: %v", body)
	}
}

func TestRESTValidationErrorIsBusinessError(t *testing.T) {
	gw := newGateway(t)

	status, body := call(t, http.MethodGet, gw.URL+"/v1/examples/not-a-uuid", "")

	if status != http.StatusOK || body["code"] != domain.ErrCodeBadRequest {
		t.Fatalf("status=%d body=%v", status, body)
	}
}

func TestRESTMalformedBodyUsesBadRequestCode(t *testing.T) {
	gw := newGateway(t)

	status, body := call(t, http.MethodPost, gw.URL+"/v1/examples", `{"name": }`)

	if status != http.StatusOK || body["code"] != domain.ErrCodeBadRequest || body["code_client"] != domain.ClientBack {
		t.Fatalf("status=%d body=%v", status, body)
	}
}

func TestRESTSuccessIsEnvelopeWithSnakeCaseData(t *testing.T) {
	gw := newGateway(t)

	status, body := call(t, http.MethodGet, gw.URL+"/v1/examples/"+knownID, "")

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
