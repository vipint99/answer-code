package schema

type GetAdminReportRes struct {
	QuestionCount int64 `json:"question_count"`
	UserCount     int64 `json:"user_count"`
	AnswerCount   int64 `json:"answer_count"`
}