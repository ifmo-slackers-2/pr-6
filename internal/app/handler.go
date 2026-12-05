package app

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	"github.com/ifmo-slackers-2/pr-6/internal/api/creditevaluation"
	"github.com/ifmo-slackers-2/pr-6/internal/client/creditscore"
	"github.com/ifmo-slackers-2/pr-6/internal/repository/evaluationhistory"
	"github.com/ifmo-slackers-2/pr-6/internal/service/creditdecision"
	"github.com/ifmo-slackers-2/pr-6/internal/usecase/evaluate"
)

func NewHandler(db *pgxpool.Pool, creditScoreConn grpc.ClientConnInterface) http.Handler {
	useCase := evaluate.New(creditscore.New(creditScoreConn), creditdecision.Service{}, evaluationhistory.New(db), 2*time.Second)

	return creditevaluation.NewHandler(useCase)
}
