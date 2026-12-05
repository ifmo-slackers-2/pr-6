package creditevaluation

import (
	"context"
	"errors"
	"net/http"
)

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
