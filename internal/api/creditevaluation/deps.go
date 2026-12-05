package creditevaluation

import (
	"context"

	"github.com/ifmo-slackers-2/pr-6/internal/models"
)

type Evaluator interface {
	Evaluate(ctx context.Context, application models.Application) (models.Result, error)
}
