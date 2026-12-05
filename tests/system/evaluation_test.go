//go:build system

package system_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/ifmo-slackers-2/pr-6/internal/api/creditevaluation"
	"github.com/ifmo-slackers-2/pr-6/internal/client/creditscore"
	creditscorev1 "github.com/ifmo-slackers-2/pr-6/internal/generated/creditscore/v1"
	"github.com/ifmo-slackers-2/pr-6/internal/repository/evaluationhistory"
	"github.com/ifmo-slackers-2/pr-6/internal/service/creditdecision"
	"github.com/ifmo-slackers-2/pr-6/internal/usecase/evaluate"
	creditstub "github.com/ifmo-slackers-2/pr-6/pkg/testutil/creditscore"
)

const applicantID = "applicant-101"

type evaluationReply struct {
	Decision *string  `json:"decision"`
	Reasons  []string `json:"reasons"`
	Error    string   `json:"error"`
}

func TestEvaluationHistory(t *testing.T) {
	db := openTestDatabase(t)

	t.Run("s1_stores_approval", func(t *testing.T) {
		const applicationID = "application-s1"

		server := openAPI(t, db, func() (int32, error) { return 600, nil })
		code, reply := submitEvaluation(t, server, applicationID)
		assertDecision(t, code, reply, "APPROVED", []string{})

		assertHistory(t, readHistory(t, db, applicationID), []evaluationRecord{
			{ApplicantID: applicantID, Decision: "APPROVED", Reasons: []string{}},
		})
	})

	t.Run("s2_stores_rejection_with_reasons", func(t *testing.T) {
		const applicationID = "application-s2"

		server := openAPI(t, db, func() (int32, error) { return 599, nil })
		code, reply := submitEvaluation(t, server, applicationID)
		assertDecision(t, code, reply, "REJECTED", []string{"LOW_CREDIT_SCORE"})

		assertHistory(t, readHistory(t, db, applicationID), []evaluationRecord{
			{ApplicantID: applicantID, Decision: "REJECTED", Reasons: []string{"LOW_CREDIT_SCORE"}},
		})
	})

	t.Run("s3_does_not_store_a_timed_out_evaluation", func(t *testing.T) {
		const applicationID = "application-s3"

		server := openAPI(t, db, func() (int32, error) {
			return 0, status.Error(codes.DeadlineExceeded, "credit score timeout")
		})
		before := readHistory(t, db, applicationID)
		code, reply := submitEvaluation(t, server, applicationID)

		if code != http.StatusGatewayTimeout || reply.Decision != nil || reply.Error == "" {
			t.Fatalf("got HTTP %d with %+v, want HTTP 504 without a decision", code, reply)
		}

		assertHistory(t, readHistory(t, db, applicationID), before)
	})

	t.Run("s4_keeps_both_evaluations_for_the_same_application", func(t *testing.T) {
		const applicationID = "application-s4"

		var score atomic.Int32
		score.Store(600)

		server := openAPI(t, db, func() (int32, error) { return score.Load(), nil })

		code, reply := submitEvaluation(t, server, applicationID)
		assertDecision(t, code, reply, "APPROVED", []string{})
		score.Store(599)

		code, reply = submitEvaluation(t, server, applicationID)
		assertDecision(t, code, reply, "REJECTED", []string{"LOW_CREDIT_SCORE"})

		assertHistory(t, readHistory(t, db, applicationID), []evaluationRecord{
			{ApplicantID: applicantID, Decision: "APPROVED", Reasons: []string{}},
			{ApplicantID: applicantID, Decision: "REJECTED", Reasons: []string{"LOW_CREDIT_SCORE"}},
		})
	})
}

func openAPI(t *testing.T, db *pgxpool.Pool, score func() (int32, error)) *httptest.Server {
	t.Helper()

	conn := creditstub.Open(t, func(_ context.Context, req *creditscorev1.GetCreditInfoRequest) (*creditscorev1.GetCreditInfoResponse, error) {
		value, err := score()
		if err != nil {
			return nil, err
		}

		return &creditscorev1.GetCreditInfoResponse{
			ApplicantId:    req.GetApplicantId(),
			CreditScore:    proto.Int32(value),
			HasOverdueDebt: proto.Bool(false),
		}, nil
	})

	useCase := evaluate.New(creditscore.New(conn), creditdecision.Service{}, evaluationhistory.New(db), 2*time.Second)
	server := httptest.NewServer(creditevaluation.NewHandler(useCase))
	t.Cleanup(server.Close)

	return server
}

func submitEvaluation(t *testing.T, server *httptest.Server, applicationID string) (int, evaluationReply) {
	t.Helper()

	application := map[string]any{
		"applicationId":   applicationID,
		"applicantId":     applicantID,
		"age":             35,
		"monthlyIncome":   30000,
		"requestedAmount": 100000,
	}

	body, err := json.Marshal(application)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/v1/credit-applications/evaluate", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set("Content-Type", "application/json")

	response, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()

	var reply evaluationReply
	if err := json.NewDecoder(response.Body).Decode(&reply); err != nil {
		t.Fatal(err)
	}

	return response.StatusCode, reply
}

func assertDecision(t *testing.T, code int, reply evaluationReply, decision string, reasons []string) {
	t.Helper()

	if code != http.StatusOK || reply.Decision == nil || *reply.Decision != decision ||
		reply.Reasons == nil || !slices.Equal(reply.Reasons, reasons) {
		t.Fatalf("got HTTP %d with %+v, want HTTP 200, %s and reasons %v", code, reply, decision, reasons)
	}
}

func assertHistory(t *testing.T, got, want []evaluationRecord) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %d history records, want %d", len(got), len(want))
	}

	for i, record := range got {
		expected := want[i]
		if record.ApplicantID != expected.ApplicantID || record.Decision != expected.Decision ||
			record.Reasons == nil || !slices.Equal(record.Reasons, expected.Reasons) {
			t.Fatalf("history record %d = %+v, want %+v", i, record, expected)
		}
	}
}
