package evaluate

import (
	"context"
	"time"

	"github.com/ifmo-slackers-2/pr-6/internal/models"
)

type UseCase struct {
	creditScore     CreditScore
	decisionService DecisionService
	lookupTimeout   time.Duration
}

func New(creditScore CreditScore, decisionService DecisionService, lookupTimeout time.Duration) *UseCase {
	return &UseCase{
		creditScore:     creditScore,
		decisionService: decisionService,
		lookupTimeout:   lookupTimeout,
	}
}

func (u *UseCase) Evaluate(ctx context.Context, application models.Application) (models.Result, error) {
	lookupCtx, cancel := context.WithTimeout(ctx, u.lookupTimeout)
	defer cancel()

	info, err := u.creditScore.GetCreditInfo(lookupCtx, application.ApplicantID)
	if err != nil {
		return models.Result{}, err
	}

	return u.decisionService.Evaluate(application, info), nil
}
