package creditdecision_test

import (
	"math"
	"slices"
	"testing"

	"github.com/ifmo-slackers-2/pr-6/internal/models"
	"github.com/ifmo-slackers-2/pr-6/internal/service/creditdecision"
)

func TestEvaluate(t *testing.T) {
	rules := creditdecision.Service{}
	validApplication := models.Application{
		ApplicationID:   "application-101",
		ApplicantID:     "applicant-101",
		Age:             35,
		MonthlyIncome:   30000,
		RequestedAmount: 100000,
	}
	validCreditInfo := models.CreditInfo{CreditScore: 600}

	cases := []struct {
		name     string
		change   func(*models.Application, *models.CreditInfo)
		decision models.Decision
		reasons  []models.Reason
	}{
		{"valid_application", nil, models.Approved, []models.Reason{}},
		{"age_20", func(a *models.Application, _ *models.CreditInfo) { a.Age = 20 }, models.Rejected, []models.Reason{models.AgeOutOfRange}},
		{"age_21", func(a *models.Application, _ *models.CreditInfo) { a.Age = 21 }, models.Approved, []models.Reason{}},
		{"age_65", func(a *models.Application, _ *models.CreditInfo) { a.Age = 65 }, models.Approved, []models.Reason{}},
		{"age_66", func(a *models.Application, _ *models.CreditInfo) { a.Age = 66 }, models.Rejected, []models.Reason{models.AgeOutOfRange}},
		{"income_below_minimum", func(a *models.Application, _ *models.CreditInfo) { a.MonthlyIncome = 29999 }, models.Rejected, []models.Reason{models.IncomeTooLow}},
		{"income_at_minimum", func(a *models.Application, _ *models.CreditInfo) { a.MonthlyIncome = 30000 }, models.Approved, []models.Reason{}},
		{"negative_amount", func(a *models.Application, _ *models.CreditInfo) { a.RequestedAmount = -1 }, models.Rejected, []models.Reason{models.InvalidAmount}},
		{"zero_amount", func(a *models.Application, _ *models.CreditInfo) { a.RequestedAmount = 0 }, models.Rejected, []models.Reason{models.InvalidAmount}},
		{"smallest_positive_amount", func(a *models.Application, _ *models.CreditInfo) { a.RequestedAmount = 1 }, models.Approved, []models.Reason{}},
		{"amount_at_limit", func(a *models.Application, _ *models.CreditInfo) { a.RequestedAmount = 360000 }, models.Approved, []models.Reason{}},
		{"amount_above_limit", func(a *models.Application, _ *models.CreditInfo) { a.RequestedAmount = 360001 }, models.Rejected, []models.Reason{models.AmountTooHigh}},
		{
			name: "zero_amount_exceeds_negative_income_limit",
			change: func(a *models.Application, _ *models.CreditInfo) {
				a.MonthlyIncome = -1
				a.RequestedAmount = 0
			},
			decision: models.Rejected,
			reasons:  []models.Reason{models.IncomeTooLow, models.InvalidAmount, models.AmountTooHigh},
		},
		{
			name: "negative_amount_at_negative_income_limit",
			change: func(a *models.Application, _ *models.CreditInfo) {
				a.MonthlyIncome = -1
				a.RequestedAmount = -12
			},
			decision: models.Rejected,
			reasons:  []models.Reason{models.IncomeTooLow, models.InvalidAmount},
		},
		{
			name: "negative_amount_exceeds_negative_income_limit",
			change: func(a *models.Application, _ *models.CreditInfo) {
				a.MonthlyIncome = -1
				a.RequestedAmount = -11
			},
			decision: models.Rejected,
			reasons:  []models.Reason{models.IncomeTooLow, models.InvalidAmount, models.AmountTooHigh},
		},
		{"score_below_minimum", func(_ *models.Application, c *models.CreditInfo) { c.CreditScore = 599 }, models.Rejected, []models.Reason{models.LowCreditScore}},
		{"score_at_minimum", func(_ *models.Application, c *models.CreditInfo) { c.CreditScore = 600 }, models.Approved, []models.Reason{}},
		{"overdue_debt", func(_ *models.Application, c *models.CreditInfo) { c.HasOverdueDebt = true }, models.Rejected, []models.Reason{models.OverdueDebt}},
		{
			name: "all_applicable_reasons_at_once",
			change: func(a *models.Application, c *models.CreditInfo) {
				a.Age = 20
				a.MonthlyIncome = 29999
				a.RequestedAmount = 360001
				c.CreditScore = 599
				c.HasOverdueDebt = true
			},
			decision: models.Rejected,
			reasons:  []models.Reason{models.AgeOutOfRange, models.IncomeTooLow, models.AmountTooHigh, models.LowCreditScore, models.OverdueDebt},
		},
		{
			name: "large_income_does_not_overflow_the_limit",
			change: func(a *models.Application, _ *models.CreditInfo) {
				a.MonthlyIncome = math.MaxInt64
				a.RequestedAmount = math.MaxInt64
			},
			decision: models.Approved,
			reasons:  []models.Reason{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			application, creditInfo := validApplication, validCreditInfo
			if tc.change != nil {
				tc.change(&application, &creditInfo)
			}

			got := rules.Evaluate(application, creditInfo)
			wantReasons := slices.Clone(tc.reasons)
			slices.Sort(wantReasons)

			gotReasons := slices.Clone(got.Reasons)
			slices.Sort(gotReasons)

			if got.Decision != tc.decision || got.Reasons == nil || !slices.Equal(gotReasons, wantReasons) {
				t.Fatalf("Evaluate() = %+v, want decision %s and reasons %v", got, tc.decision, tc.reasons)
			}
		})
	}
}

func TestEvaluateIsRepeatable(t *testing.T) {
	rules := creditdecision.Service{}
	application := models.Application{Age: 20, MonthlyIncome: 29999, RequestedAmount: 100000}
	creditInfo := models.CreditInfo{CreditScore: 599, HasOverdueDebt: true}

	first := rules.Evaluate(application, creditInfo)
	second := rules.Evaluate(application, creditInfo)

	if first.Decision != second.Decision || !slices.Equal(first.Reasons, second.Reasons) {
		t.Fatalf("same input produced different results: %+v and %+v", first, second)
	}
}
