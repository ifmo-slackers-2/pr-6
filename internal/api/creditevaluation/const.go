package creditevaluation

const (
	evaluationPattern = "POST /v1/credit-applications/evaluate"
	maxRequestBody    = 1024 * 1024
)

const (
	invalidApplicationJSON = "invalid application JSON"
	multipleJSONValues     = "request must contain one JSON object"
	missingApplicationData = "applicationId, applicantId, age, monthlyIncome and requestedAmount are required"
	creditScoreTimeout     = "credit score service timed out"
	creditScoreFailure     = "credit score service failed"
	historyFailure         = "could not save credit evaluation"
)
