package rest

import (
	"net/http"
	"whatsapp-api/internal/handler"
	"whatsapp-api/internal/service"
	"whatsapp-api/model"
	"whatsapp-api/model/constant"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrorResponseMap maps error type to response code and HTTP status
func ErrorResponseMap(err error) (httpStatus int, errResp model.ErrorResponse) {
	var code string

	if serr, ok := err.(*service.ServiceError); ok {
		switch serr.Type {
		case service.ValidationError:
			code = constant.ValidationError
			httpStatus = http.StatusBadRequest
		case service.DeviceDisconnectedError:
			code = constant.DeviceDisconnected
			httpStatus = http.StatusBadRequest
		case service.OtherError:
			code = constant.OtherError
			httpStatus = http.StatusInternalServerError
		}
	} else if gerr, ok := err.(*handler.GrpcError); ok {
		switch gerr.Type {
		case handler.ConnectionError:
			code = constant.GrpcError
			httpStatus = http.StatusServiceUnavailable
		}
	} else if st, ok := status.FromError(err); ok && st.Code() != codes.OK {
		code = constant.GrpcError
		switch st.Code() {
		case codes.InvalidArgument:
			httpStatus = http.StatusBadRequest
		case codes.NotFound:
			httpStatus = http.StatusNotFound
		case codes.Unauthenticated:
			httpStatus = http.StatusUnauthorized
		case codes.PermissionDenied:
			httpStatus = http.StatusForbidden
		case codes.ResourceExhausted:
			httpStatus = http.StatusTooManyRequests
		case codes.DeadlineExceeded:
			httpStatus = http.StatusGatewayTimeout
		case codes.Unavailable:
			httpStatus = http.StatusServiceUnavailable
		case codes.Unimplemented:
			httpStatus = http.StatusNotImplemented
		default:
			httpStatus = http.StatusInternalServerError
		}
	} else {
		code = constant.InternalError
		httpStatus = http.StatusInternalServerError
	}

	return httpStatus, model.ErrorResponse{
		Error: model.Error{
			Code:    code,
			Message: err.Error(),
		},
	}
}
