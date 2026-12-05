package models

type Application struct {
	ApplicationID   string
	ApplicantID     string
	Age             int
	MonthlyIncome   int64
	RequestedAmount int64
}

type CreditInfo struct {
	CreditScore    int
	HasOverdueDebt bool
}

type Decision string

const (
	Approved Decision = "APPROVED"
	Rejected Decision = "REJECTED"
)

type Reason string

const (
	AgeOutOfRange  Reason = "AGE_OUT_OF_RANGE"
	IncomeTooLow   Reason = "INCOME_TOO_LOW"
	InvalidAmount  Reason = "INVALID_AMOUNT"
	AmountTooHigh  Reason = "AMOUNT_TOO_HIGH"
	LowCreditScore Reason = "LOW_CREDIT_SCORE"
	OverdueDebt    Reason = "OVERDUE_DEBT"
)

type Result struct {
	Decision Decision
	Reasons  []Reason
}
