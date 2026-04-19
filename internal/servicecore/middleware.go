package servicecore

import (
	coremid "dift_backend_go/notification-service/internal/servicecore/middleware"
	"dift_backend_go/notification-service/internal/wrapper"

	"google.golang.org/grpc"
)

func DefaultUnaryInterceptors(logger *wrapper.Logger) []grpc.UnaryServerInterceptor {
	return []grpc.UnaryServerInterceptor{
		coremid.Context(),
		coremid.Audit(logger),
		coremid.Permission(),
		coremid.Idempotency(),
		coremid.Validation(),
	}
}
