package middleware

import (
	"context"
	"time"

	"dift_backend_go/notification-service/internal/wrapper"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func Audit(logger *wrapper.Logger) grpc.UnaryServerInterceptor {
	if logger == nil {
		logger = wrapper.NewJSONLogger(wrapper.LevelInfo)
	}
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		st := status.Convert(err)
		logger.Info("grpc_audit",
			wrapper.LogField("method", info.FullMethod),
			wrapper.LogField("code", st.Code().String()),
			wrapper.LogField("latency_ms", time.Since(start).Milliseconds()),
		)
		return resp, err
	}
}
