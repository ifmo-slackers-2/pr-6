package creditevaluation

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/ifmo-slackers-2/pr-6/internal/usecase/evaluate"
)

func writeEvaluationError(ctx context.Context, w http.ResponseWriter, err error) {
	if errors.Is(err, evaluate.ErrSaveEvaluation) {
		slog.ErrorContext(ctx, "persist credit evaluation", "error", err)
		writeError(w, http.StatusInternalServerError, historyFailure)

		return
	}

	if errors.Is(err, context.DeadlineExceeded) {
		writeError(w, http.StatusGatewayTimeout, creditScoreTimeout)
		return
	}

	writeError(w, http.StatusBadGateway, creditScoreFailure)
}

func writeError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, errorResponse{Error: message})
}
