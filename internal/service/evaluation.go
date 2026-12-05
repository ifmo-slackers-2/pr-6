package service

import "github.com/ifmo-slackers-2/pr-6/internal/models"

const (
	minAge          = 21
	maxAge          = 65
	minIncome       = 30000
	minCreditScore  = 600
	maxIncomeMonths = 12
)

func Evaluate(application models.Application, credit models.CreditInfo) models.Result {
	reasons := []models.Reason{}
	if application.Age < minAge || application.Age > maxAge {
		reasons = append(reasons, models.AgeOutOfRange)
	}
	if application.MonthlyIncome < minIncome {
		reasons = append(reasons, models.IncomeTooLow)
	}
	if application.RequestedAmount <= 0 {
		reasons = append(reasons, models.InvalidAmount)
	}
	requiredIncome := application.RequestedAmount / maxIncomeMonths
	if application.RequestedAmount%maxIncomeMonths > 0 {
		requiredIncome++
	}
	if application.MonthlyIncome < requiredIncome {
		reasons = append(reasons, models.AmountTooHigh)
	}
	if credit.CreditScore < minCreditScore {
		reasons = append(reasons, models.LowCreditScore)
	}
	if credit.HasOverdueDebt {
		reasons = append(reasons, models.OverdueDebt)
	}
	if len(reasons) > 0 {
		return models.Result{Decision: models.Rejected, Reasons: reasons}
	}
	return models.Result{Decision: models.Approved, Reasons: reasons}
}
