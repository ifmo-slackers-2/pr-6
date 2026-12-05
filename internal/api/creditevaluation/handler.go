package creditevaluation

import "net/http"

func NewHandler(evaluator Evaluator) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(evaluationPattern, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotImplemented)
	})

	return mux
}
