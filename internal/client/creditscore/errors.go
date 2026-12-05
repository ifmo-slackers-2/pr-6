package creditscore

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	errDifferentApplicant = status.Error(codes.DataLoss, "credit score response is for a different applicant")
	errIncompleteResponse = status.Error(codes.DataLoss, "credit score response is incomplete")
)

func lookupError(err error) error {
	if status.Code(err) == codes.DeadlineExceeded {
		return errors.Join(context.DeadlineExceeded, err)
	}

	return err
}
