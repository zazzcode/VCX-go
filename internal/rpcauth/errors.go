package rpcauth

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// A refusal is one the lab answers a caller: the gRPC code, and the fields of the body the first lab gave a client, which
// the gateway answers again (service-communication, section 9).
type refusal struct {
	code    codes.Code
	status  int32
	message string // what the client is told
	error   string // the first lab's class of the error
	name    string // the API's code of the error
}

var (
	unauthenticated = refusal{codes.Unauthenticated, 401, "Unauthorized", "Unauthorized", "UNAUTHENTICATED"}
	forbidden       = refusal{codes.PermissionDenied, 403, "Forbidden resource", "Forbidden", "FORBIDDEN"}
	internal        = refusal{codes.Internal, 500, "Internal server error", "Internal Server Error", "INTERNAL_SERVER_ERROR"}
)

// plain is the refusal as a status alone.
func (r refusal) plain() error {
	return status.New(r.code, r.message).Err()
}

// detailed is the refusal as a status with the lab's ErrorDetail attached: what a service answers, never a stack.
func (r refusal) detailed() error {
	detail, err := status.New(r.code, r.message).WithDetails(&commonv1.ErrorDetail{
		StatusCode: r.status, Message: r.message, Error: r.error, Code: r.name,
	})
	if err != nil {
		return r.plain()
	}
	return detail.Err()
}
