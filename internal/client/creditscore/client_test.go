package creditscore_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/ifmo-slackers-2/pr-6/internal/client/creditscore"
	creditscorev1 "github.com/ifmo-slackers-2/pr-6/internal/generated/creditscore/v1"
	"github.com/ifmo-slackers-2/pr-6/internal/models"
	creditstub "github.com/ifmo-slackers-2/pr-6/pkg/testutil/creditscore"
)

func TestCreditScoreContract(t *testing.T) {
	const applicantID = "applicant-101"

	t.Run("c1_sends_applicant_id_once", func(t *testing.T) {
		requests := make(chan string, 2)
		conn := creditstub.Open(t, func(_ context.Context, req *creditscorev1.GetCreditInfoRequest) (*creditscorev1.GetCreditInfoResponse, error) {
			select {
			case requests <- req.GetApplicantId():
			default:
				return nil, status.Error(codes.Internal, "unexpected extra request")
			}

			return &creditscorev1.GetCreditInfoResponse{
				ApplicantId:    req.GetApplicantId(),
				CreditScore:    proto.Int32(600),
				HasOverdueDebt: proto.Bool(false),
			}, nil
		})

		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()

		if _, err := creditscore.New(conn).GetCreditInfo(ctx, applicantID); err != nil {
			t.Fatal(err)
		}

		if len(requests) != 1 {
			t.Fatalf("got %d gRPC requests, want 1", len(requests))
		}

		if got := <-requests; got != applicantID {
			t.Fatalf("applicant_id = %q, want %q", got, applicantID)
		}
	})

	t.Run("c2_reads_score_and_overdue_debt", func(t *testing.T) {
		cases := []struct {
			name string
			want models.CreditInfo
		}{
			{"score_600_no_overdue_debt", models.CreditInfo{CreditScore: 600}},
			{"score_599_with_overdue_debt", models.CreditInfo{CreditScore: 599, HasOverdueDebt: true}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				conn := creditstub.Open(t, func(_ context.Context, req *creditscorev1.GetCreditInfoRequest) (*creditscorev1.GetCreditInfoResponse, error) {
					return &creditscorev1.GetCreditInfoResponse{
						ApplicantId:    req.GetApplicantId(),
						CreditScore:    proto.Int32(int32(tc.want.CreditScore)),
						HasOverdueDebt: proto.Bool(tc.want.HasOverdueDebt),
					}, nil
				})

				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()

				got, err := creditscore.New(conn).GetCreditInfo(ctx, applicantID)
				if err != nil || got != tc.want {
					t.Fatalf("GetCreditInfo() = %+v, %v; want %+v, nil", got, err, tc.want)
				}
			})
		}
	})

	t.Run("c3_preserves_not_found_for_unknown_applicant", func(t *testing.T) {
		conn := creditstub.Open(t, func(_ context.Context, req *creditscorev1.GetCreditInfoRequest) (*creditscorev1.GetCreditInfoResponse, error) {
			if req.GetApplicantId() == "applicant-102" {
				return &creditscorev1.GetCreditInfoResponse{
					ApplicantId:    "applicant-102",
					CreditScore:    proto.Int32(600),
					HasOverdueDebt: proto.Bool(false),
				}, nil
			}

			return nil, status.Error(codes.NotFound, "unknown applicant")
		})

		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()

		got, err := creditscore.New(conn).GetCreditInfo(ctx, applicantID)
		if status.Code(err) != codes.NotFound || got != (models.CreditInfo{}) {
			t.Fatalf("GetCreditInfo() = %+v, %v; want no credit info and NotFound", got, err)
		}
	})

	t.Run("c4_preserves_unavailable", func(t *testing.T) {
		conn := creditstub.Open(t, func(_ context.Context, _ *creditscorev1.GetCreditInfoRequest) (*creditscorev1.GetCreditInfoResponse, error) {
			return nil, status.Error(codes.Unavailable, "credit score service unavailable")
		})

		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()

		got, err := creditscore.New(conn).GetCreditInfo(ctx, applicantID)
		if status.Code(err) != codes.Unavailable || got != (models.CreditInfo{}) {
			t.Fatalf("GetCreditInfo() = %+v, %v; want no credit info and Unavailable", got, err)
		}
	})

	t.Run("exposes_deadline_without_requiring_grpc_in_callers", func(t *testing.T) {
		conn := creditstub.Open(t, func(_ context.Context, _ *creditscorev1.GetCreditInfoRequest) (*creditscorev1.GetCreditInfoResponse, error) {
			return nil, status.Error(codes.DeadlineExceeded, "credit score timeout")
		})

		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()

		got, err := creditscore.New(conn).GetCreditInfo(ctx, applicantID)
		if !errors.Is(err, context.DeadlineExceeded) || status.Code(err) != codes.DeadlineExceeded || got != (models.CreditInfo{}) {
			t.Fatalf("GetCreditInfo() = %+v, %v; want no credit info and a deadline error with gRPC status", got, err)
		}
	})

	t.Run("rejects_incomplete_or_unrelated_credit_info", func(t *testing.T) {
		cases := []struct {
			name     string
			response *creditscorev1.GetCreditInfoResponse
		}{
			{"different_applicant_id", &creditscorev1.GetCreditInfoResponse{ApplicantId: "applicant-102", CreditScore: proto.Int32(600), HasOverdueDebt: proto.Bool(false)}},
			{"missing_credit_score", &creditscorev1.GetCreditInfoResponse{ApplicantId: applicantID, HasOverdueDebt: proto.Bool(false)}},
			{"missing_overdue_debt", &creditscorev1.GetCreditInfoResponse{ApplicantId: applicantID, CreditScore: proto.Int32(600)}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				conn := creditstub.Open(t, func(_ context.Context, _ *creditscorev1.GetCreditInfoRequest) (*creditscorev1.GetCreditInfoResponse, error) {
					return tc.response, nil
				})

				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()

				got, err := creditscore.New(conn).GetCreditInfo(ctx, applicantID)
				if status.Code(err) != codes.DataLoss || got != (models.CreditInfo{}) {
					t.Fatalf("GetCreditInfo() = %+v, %v; want no credit info and DataLoss", got, err)
				}
			})
		}
	})
}
