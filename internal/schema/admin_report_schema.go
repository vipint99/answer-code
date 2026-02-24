package schema

type GetAdminReportRes struct {
	QuestionCount int64 `json:"question_count"`
	UserCount     int64 `json:"user_count"`
	AnswerCount   int64 `json:"answer_count"`
}

type HotQuestionItem struct {
	Title       string `json:"title" xorm:"title"`
	ViewCount   int    `json:"view_count" xorm:"view_count"`
	AnswerCount int    `json:"answer_count" xorm:"answer_count"`
	VoteCount   int    `json:"vote_count" xorm:"vote_count"`
	HotScore    int    `json:"hot_score" xorm:"hot_score"`
}

type GetHotQuestionsRes struct {
	List []HotQuestionItem `json:"list"`
}

type TopUserItem struct {
	Username string `json:"username" xorm:"name"`
	Daily    int    `json:"daily" xorm:"daily"`
	Weekly   int    `json:"weekly" xorm:"weekly"`
	Monthly  int    `json:"monthly" xorm:"monthly"`
	Total    int    `json:"total" xorm:"total"`
}

type GetTopUsersRes struct {
	List []TopUserItem `json:"list"`
}

type TopResponderItem struct {
	Username string `json:"username" xorm:"name"`
	Daily    int    `json:"daily" xorm:"daily"`
	Weekly   int    `json:"weekly" xorm:"weekly"`
	Monthly  int    `json:"monthly" xorm:"monthly"`
	Total    int    `json:"total" xorm:"total"`
}

type GetTopRespondersRes struct {
	List []TopResponderItem `json:"list"`
}

type TopUsersAcceptedItem struct {
	Username string `json:"username" xorm:"name"`
	Weekly   int    `json:"weekly" xorm:"weekly"`
	Monthly  int    `json:"monthly" xorm:"monthly"`
	Total    int    `json:"total" xorm:"total"`
}

type GetTopUsersAccepted struct {
	List []TopUsersAcceptedItem `json:"list"`
}

type TopTagsItem struct {
	TagName string `json:"tag_name" xorm:"tag_name"`
	Count   int    `json:"question_count" xorm:"question_count"`
}

type GetTopTagsRes struct {
	List []TopTagsItem `json:"list"`
}
