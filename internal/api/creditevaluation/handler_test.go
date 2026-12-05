package creditevaluation_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ifmo-slackers-2/pr-6/internal/api/creditevaluation"
	"github.com/ifmo-slackers-2/pr-6/internal/models"
	"github.com/ifmo-slackers-2/pr-6/internal/service/creditdecision"
	"github.com/ifmo-slackers-2/pr-6/internal/usecase/evaluate"
)

const evaluatePath = "/v1/credit-applications/evaluate"

const validApplication = `{
	"applicationId": "application-101",
	"applicantId": "applicant-101",
	"age": 35,
	"monthlyIncome": 30000,
	"requestedAmount": 100000
}`

type creditScoreFunc func(context.Context, string) (models.CreditInfo, error)

func (f creditScoreFunc) GetCreditInfo(ctx context.Context, applicantID string) (models.CreditInfo, error) {
	return f(ctx, applicantID)
}

type historyFunc func(context.Context, models.Evaluation) error

func (f historyFunc) Save(ctx context.Context, evaluation models.Evaluation) error {
	return f(ctx, evaluation)
}

func newHandler(lookup creditScoreFunc, timeout time.Duration) http.Handler {
	history := historyFunc(func(context.Context, models.Evaluation) error { return nil })

	return creditevaluation.NewHandler(evaluate.New(lookup, creditdecision.Service{}, history, timeout))
}

func TestEvaluationAPI(t *testing.T) {
	t.Run("a1_approves_and_returns_same_decision_on_repeat", func(t *testing.T) {
		var lookedUp []string

		lookup := creditScoreFunc(func(_ context.Context, applicantID string) (models.CreditInfo, error) {
			lookedUp = append(lookedUp, applicantID)
			return models.CreditInfo{CreditScore: 600}, nil
		})

		handler := newHandler(lookup, time.Second)
		for range 2 {
			assertDecision(t, submit(t.Context(), handler, validApplication), models.Approved, []models.Reason{})
		}

		if !slices.Equal(lookedUp, []string{"applicant-101", "applicant-101"}) {
			t.Fatalf("credit lookups = %v, want the same applicant in both requests", lookedUp)
		}
	})

	t.Run("a2_rejects_with_all_applicable_reasons", func(t *testing.T) {
		cases := []struct {
			name    string
			info    models.CreditInfo
			reasons []models.Reason
		}{
			{"low_score", models.CreditInfo{CreditScore: 599}, []models.Reason{models.LowCreditScore}},
			{"overdue_debt", models.CreditInfo{CreditScore: 600, HasOverdueDebt: true}, []models.Reason{models.OverdueDebt}},
			{"low_score_and_overdue_debt", models.CreditInfo{CreditScore: 599, HasOverdueDebt: true}, []models.Reason{models.LowCreditScore, models.OverdueDebt}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				lookup := creditScoreFunc(func(context.Context, string) (models.CreditInfo, error) {
					return tc.info, nil
				})
				handler := newHandler(lookup, time.Second)
				assertDecision(t, submit(t.Context(), handler, validApplication), models.Rejected, tc.reasons)
			})
		}
	})

	t.Run("a3_rejects_missing_age_without_credit_lookup", func(t *testing.T) {
		lookup := creditScoreFunc(func(context.Context, string) (models.CreditInfo, error) {
			t.Fatal("credit score lookup called for an invalid request")
			return models.CreditInfo{}, nil
		})
		handler := newHandler(lookup, time.Second)
		body := strings.Replace(validApplication, `"age": 35,`, "", 1)

		assertError(t, submit(t.Context(), handler, body), http.StatusBadRequest)
	})

	t.Run("a4_returns_gateway_timeout_without_decision", func(t *testing.T) {
		lookup := creditScoreFunc(func(context.Context, string) (models.CreditInfo, error) {
			return models.CreditInfo{}, context.DeadlineExceeded
		})
		handler := newHandler(lookup, time.Second)
		assertError(t, submit(t.Context(), handler, validApplication), http.StatusGatewayTimeout)
	})

	t.Run("enforces_credit_lookup_deadline", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		parentDeadline, _ := ctx.Deadline()
		lookup := creditScoreFunc(func(ctx context.Context, _ string) (models.CreditInfo, error) {
			deadline, ok := ctx.Deadline()
			if !ok || !deadline.Before(parentDeadline) {
				t.Fatal("lookup context has no dedicated deadline")
			}

			<-ctx.Done()

			return models.CreditInfo{}, ctx.Err()
		})
		handler := newHandler(lookup, 20*time.Millisecond)
		assertError(t, submit(ctx, handler, validApplication), http.StatusGatewayTimeout)
	})

	t.Run("returns_bad_gateway_when_credit_score_is_unavailable", func(t *testing.T) {
		lookup := creditScoreFunc(func(context.Context, string) (models.CreditInfo, error) {
			return models.CreditInfo{}, errors.New("credit score unavailable")
		})
		handler := newHandler(lookup, time.Second)
		assertError(t, submit(t.Context(), handler, validApplication), http.StatusBadGateway)
	})

	t.Run("enforces_history_write_deadline_and_returns_internal_error", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()

		requestDeadline, _ := ctx.Deadline()
		lookup := creditScoreFunc(func(context.Context, string) (models.CreditInfo, error) {
			return models.CreditInfo{CreditScore: 600}, nil
		})
		history := historyFunc(func(ctx context.Context, _ models.Evaluation) error {
			deadline, ok := ctx.Deadline()
			if !ok || !deadline.Before(requestDeadline) {
				t.Fatal("history write has no dedicated deadline")
			}

			return context.DeadlineExceeded
		})

		handler := creditevaluation.NewHandler(evaluate.New(lookup, creditdecision.Service{}, history, time.Second))
		assertError(t, submit(ctx, handler, validApplication), http.StatusInternalServerError)
	})

	t.Run("passes_explicit_zero_values_to_domain_rules", func(t *testing.T) {
		lookup := creditScoreFunc(func(context.Context, string) (models.CreditInfo, error) {
			return models.CreditInfo{CreditScore: 600}, nil
		})
		handler := newHandler(lookup, time.Second)
		body := strings.Replace(validApplication, `"age": 35`, `"age": 0`, 1)
		body = strings.Replace(body, `"requestedAmount": 100000`, `"requestedAmount": 0`, 1)

		assertDecision(t, submit(t.Context(), handler, body), models.Rejected, []models.Reason{models.AgeOutOfRange, models.InvalidAmount})
	})

	t.Run("rejects_invalid_request_without_credit_lookup", func(t *testing.T) {
		cases := []struct {
			name string
			body string
		}{
			{"malformed_json", `{"age":`},
			{"multiple_json_values", validApplication + " {}"},
			{"null_income", strings.Replace(validApplication, `"monthlyIncome": 30000`, `"monthlyIncome": null`, 1)},
			{"blank_applicant_id", strings.Replace(validApplication, `"applicant-101"`, `" "`, 1)},
			{"missing_application_id", strings.Replace(validApplication, `"applicationId": "application-101",`, "", 1)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				lookup := creditScoreFunc(func(context.Context, string) (models.CreditInfo, error) {
					return models.CreditInfo{}, errors.New("credit score lookup called for an invalid request")
				})
				handler := newHandler(lookup, time.Second)

				assertError(t, submit(t.Context(), handler, tc.body), http.StatusBadRequest)
			})
		}
	})
}

func submit(ctx context.Context, handler http.Handler, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequestWithContext(ctx, http.MethodPost, evaluatePath, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	return response
}

func assertDecision(t *testing.T, response *httptest.ResponseRecorder, decision models.Decision, reasons []models.Reason) {
	t.Helper()
	assertJSONResponse(t, response, http.StatusOK)

	var got struct {
		Decision models.Decision `json:"decision"`
		Reasons  []models.Reason `json:"reasons"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}

	slices.Sort(got.Reasons)

	want := slices.Clone(reasons)
	slices.Sort(want)

	if got.Decision != decision || got.Reasons == nil || !slices.Equal(got.Reasons, want) {
		t.Fatalf("got %+v, want decision %s and reasons %v", got, decision, reasons)
	}
}

func assertError(t *testing.T, response *httptest.ResponseRecorder, code int) {
	t.Helper()
	assertJSONResponse(t, response, code)

	var body map[string]json.RawMessage
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	if _, ok := body["decision"]; ok {
		t.Fatalf("error response contains a decision: %s", response.Body)
	}

	if _, ok := body["error"]; !ok {
		t.Fatalf("error response has no error: %s", response.Body)
	}
}

func assertJSONResponse(t *testing.T, response *httptest.ResponseRecorder, code int) {
	t.Helper()

	if response.Code != code {
		t.Fatalf("HTTP %d, want %d; body: %s", response.Code, code, response.Body)
	}

	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
}
