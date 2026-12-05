package service

import "github.com/ifmo-slackers-2/pr-6/internal/models"

func Evaluate(application models.Application, credit models.CreditInfo) models.Result {
	return models.Result{Decision: models.Approved, Reasons: []models.Reason{}}
}
