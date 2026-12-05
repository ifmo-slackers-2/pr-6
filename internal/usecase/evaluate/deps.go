package evaluate

import (
	"context"

	"github.com/ifmo-slackers-2/pr-6/internal/models"
)

type CreditScore interface {
	GetCreditInfo(ctx context.Context, applicantID string) (models.CreditInfo, error)
}

type DecisionService interface {
	Evaluate(application models.Application, credit models.CreditInfo) models.Result
}

type History interface {
	Save(ctx context.Context, evaluation models.Evaluation) error
}
