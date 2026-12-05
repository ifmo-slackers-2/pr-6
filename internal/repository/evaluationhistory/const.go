package evaluationhistory

const insertEvaluation = `
	INSERT INTO evaluation_history (application_id, applicant_id, decision, reasons)
	VALUES ($1, $2, $3, $4)
`
