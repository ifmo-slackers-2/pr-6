package creditevaluation

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/ifmo-slackers-2/pr-6/internal/models"
)

func NewHandler(evaluator Evaluator) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(evaluationPattern, func(w http.ResponseWriter, r *http.Request) {
		var req applicationRequest

		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBody))
		if err := decoder.Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, invalidApplicationJSON)
			return
		}

		if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
			writeError(w, http.StatusBadRequest, multipleJSONValues)
			return
		}

		if strings.TrimSpace(req.ApplicationID) == "" || strings.TrimSpace(req.ApplicantID) == "" ||
			req.Age == nil || req.MonthlyIncome == nil || req.RequestedAmount == nil {
			writeError(w, http.StatusBadRequest, missingApplicationData)
			return
		}

		application := models.Application{
			ApplicationID:   req.ApplicationID,
			ApplicantID:     req.ApplicantID,
			Age:             *req.Age,
			MonthlyIncome:   *req.MonthlyIncome,
			RequestedAmount: *req.RequestedAmount,
		}

		result, err := evaluator.Evaluate(r.Context(), application)
		if err != nil {
			writeEvaluationError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, evaluationResponse{Decision: result.Decision, Reasons: result.Reasons})
	})

	return mux
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func writeEvaluationError(w http.ResponseWriter, err error) {
	if errors.Is(err, context.DeadlineExceeded) {
		writeError(w, http.StatusGatewayTimeout, creditScoreTimeout)
		return
	}

	writeError(w, http.StatusBadGateway, creditScoreFailure)
}

func writeError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, errorResponse{Error: message})
}
