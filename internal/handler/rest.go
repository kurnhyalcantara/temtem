package handler

import (
	"context"
	"fmt"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	examplev1 "github.com/kurnhyalcantara/probopass/gen/go/probopass/example/v1"
	"google.golang.org/grpc"

	"github.com/kurnhyalcantara/kingler/pkg/errcatalog"
	"github.com/kurnhyalcantara/kingler/pkg/middleware"

	"github.com/kurnhyalcantara/temtem/internal/domain"
)

// ErrorPolicy is how REST renders responses. Successful responses are
// wrapped in the success envelope (code "00", title/detail from the catalog,
// the response message under "data"). Business errors become HTTP 200 as
// RFC 7807 problem documents, except the codes that keep a real status. A
// malformed request body rejected by the gateway itself is reported as
// ErrCodeBadRequest. Pass the result to middleware.GatewayOptions.
func ErrorPolicy(catalog errcatalog.Catalog) middleware.GatewayConfig {
	return middleware.GatewayConfig{
		Catalog:              catalog,
		BadRequestCode:       domain.ErrCodeBadRequest,
		BadRequestClientCode: domain.ClientBack,
	}
}

// RegisterREST wires ExampleService's REST routes (from the proto http
// annotations) into the gateway mux, forwarding over the given connection.
func RegisterREST(ctx context.Context, mux *runtime.ServeMux, conn *grpc.ClientConn) error {
	if err := examplev1.RegisterExampleServiceHandler(ctx, mux, conn); err != nil {
		return fmt.Errorf("example rest: register gateway handler: %w", err)
	}
	return nil
}
