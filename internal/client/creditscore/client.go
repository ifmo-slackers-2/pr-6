package creditscore

import (
	"context"

	"google.golang.org/grpc"

	creditscorev1 "github.com/ifmo-slackers-2/pr-6/internal/generated/creditscore/v1"
	"github.com/ifmo-slackers-2/pr-6/internal/models"
)

type Client struct {
	rpc creditscorev1.CreditScoreServiceClient
}

func New(conn grpc.ClientConnInterface) *Client {
	return &Client{rpc: creditscorev1.NewCreditScoreServiceClient(conn)}
}

func (c *Client) GetCreditInfo(ctx context.Context, applicantID string) (models.CreditInfo, error) {
	response, err := c.rpc.GetCreditInfo(ctx, &creditscorev1.GetCreditInfoRequest{ApplicantId: applicantID})
	if err != nil {
		return models.CreditInfo{}, lookupError(err)
	}

	if response == nil || response.CreditScore == nil || response.HasOverdueDebt == nil {
		return models.CreditInfo{}, errIncompleteResponse
	}

	if response.GetApplicantId() != applicantID {
		return models.CreditInfo{}, errDifferentApplicant
	}

	return models.CreditInfo{
		CreditScore:    int(response.GetCreditScore()),
		HasOverdueDebt: response.GetHasOverdueDebt(),
	}, nil
}
