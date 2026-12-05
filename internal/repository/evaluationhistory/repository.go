package evaluationhistory

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ifmo-slackers-2/pr-6/internal/models"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Save(ctx context.Context, evaluation models.Evaluation) error {
	const query = `
		INSERT INTO evaluation_history (application_id, applicant_id, decision, reasons)
		VALUES ($1, $2, $3, $4)
	`

	reasons := make([]string, len(evaluation.Result.Reasons))
	for i, reason := range evaluation.Result.Reasons {
		reasons[i] = string(reason)
	}

	_, err := r.db.Exec(ctx, query, evaluation.ApplicationID, evaluation.ApplicantID, string(evaluation.Result.Decision), reasons)

	return err
}
