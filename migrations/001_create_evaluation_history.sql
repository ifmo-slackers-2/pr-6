CREATE TABLE IF NOT EXISTS evaluation_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    application_id text NOT NULL,
    applicant_id text NOT NULL,
    decision text NOT NULL CHECK (decision IN ('APPROVED', 'REJECTED')),
    reasons text[] NOT NULL,
    evaluated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS evaluation_history_application_id_idx
    ON evaluation_history (application_id, id);
