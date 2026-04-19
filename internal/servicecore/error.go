package servicecore

import "dift_backend_go/notification-service/internal/wrapper"

type ServiceError = wrapper.BaseError

func NewServiceError(code string, status int, message string) *ServiceError {
	return wrapper.NewBaseError(code, status, message)
}
