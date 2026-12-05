package evaluate

import (
	"context"
	"fmt"
	"time"

	"github.com/ifmo-slackers-2/pr-6/internal/models"
)

type UseCase struct {
	creditScore     CreditScore
	decisionService DecisionService
	history         History
	lookupTimeout   time.Duration
}

func New(creditScore CreditScore, decisionService DecisionService, history History, lookupTimeout time.Duration) *UseCase {
	return &UseCase{
		creditScore:     creditScore,
		decisionService: decisionService,
		history:         history,
		lookupTimeout:   lookupTimeout,
	}
}

func (u *UseCase) Evaluate(ctx context.Context, application models.Application) (models.Result, error) {
	lookupCtx, cancel := context.WithTimeout(ctx, u.lookupTimeout)
	info, err := u.creditScore.GetCreditInfo(lookupCtx, application.ApplicantID)

	cancel()

	if err != nil {
		return models.Result{}, err
	}

	result := u.decisionService.Evaluate(application, info)

	evaluation := models.Evaluation{
		ApplicationID: application.ApplicationID,
		ApplicantID:   application.ApplicantID,
		Result:        result,
	}

	saveCtx, cancelSave := context.WithTimeout(ctx, historyWriteTimeout)
	defer cancelSave()

	if err := u.history.Save(saveCtx, evaluation); err != nil {
		return models.Result{}, fmt.Errorf("%w: %w", ErrSaveEvaluation, err)
	}

	return result, nil
}
