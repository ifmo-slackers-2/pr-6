package creditevaluation

import "github.com/ifmo-slackers-2/pr-6/internal/models"

type applicationRequest struct {
	ApplicationID   string `json:"applicationId"`
	ApplicantID     string `json:"applicantId"`
	Age             *int   `json:"age"`
	MonthlyIncome   *int64 `json:"monthlyIncome"`
	RequestedAmount *int64 `json:"requestedAmount"`
}

type evaluationResponse struct {
	Decision models.Decision `json:"decision"`
	Reasons  []models.Reason `json:"reasons"`
}

type errorResponse struct {
	Error string `json:"error"`
}
