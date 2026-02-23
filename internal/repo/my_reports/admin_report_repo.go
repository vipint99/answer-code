package my_reports

import (
	"context"
    "fmt"

	"github.com/apache/answer/internal/base/data"
	"github.com/apache/answer/internal/base/reason"
	"github.com/apache/answer/internal/entity"
	"github.com/apache/answer/internal/schema"
	"github.com/apache/answer/internal/service/service_reports"
	"github.com/segmentfault/pacman/errors"
)

// AdminReportRepo admin report repository
type AdminReportRepo struct {
	data *data.Data
}

// NewAdminReportRepo new repository
// This returns the interface defined in your service layer to satisfy Wire
func NewAdminReportRepo(data *data.Data) service_reports.AdminReportRepo {
	return &AdminReportRepo{
		data: data,
	}
}

// GetStatistics fetches counts from different tables using XORM session context
func (ar *AdminReportRepo) GetStatistics(ctx context.Context) (res *schema.GetAdminReportRes, err error) {
	res = &schema.GetAdminReportRes{}

	// 1. Count Questions
	res.QuestionCount, err = ar.data.DB.Context(ctx).Count(&entity.Question{})
	if err != nil {
		return nil, errors.InternalServer(reason.DatabaseError).WithError(err).WithStack()
	}

	// 2. Count Users
	res.UserCount, err = ar.data.DB.Context(ctx).Count(&entity.User{})
	if err != nil {
		return nil, errors.InternalServer(reason.DatabaseError).WithError(err).WithStack()
	}

	// 3. Count Answers
	res.AnswerCount, err = ar.data.DB.Context(ctx).Count(&entity.Answer{})
	if err != nil {
		return nil, errors.InternalServer(reason.DatabaseError).WithError(err).WithStack()
	}

	return res, nil
}

// GetHotQuestions fetches the top 5 hot questions
func (ar *AdminReportRepo) GetHotQuestions(ctx context.Context) (res []schema.HotQuestionItem, err error) {
	// Prefix with schema.
	res = make([]schema.HotQuestionItem, 0)

	sql := `
        SELECT 
            title, 
            view_count, 
            answer_count, 
            vote_count, 
            hot_score 
        FROM question 
        ORDER BY hot_score DESC 
        LIMIT 5
    `

	// Execute raw SQL and map results to the 'res' slice
	err = ar.data.DB.Context(ctx).SQL(sql).Find(&res)
	if err != nil {
		return nil, errors.InternalServer(reason.DatabaseError).WithError(err).WithStack()
	}

	return res, nil
}

// GetTopUsers fetches the top 20 users based on question counts in different time periods
func (ar *AdminReportRepo) GetTopUsers(ctx context.Context) (res []schema.TopUserItem, err error) {
	// Prefix with schema.
	res = make([]schema.TopUserItem, 0)

	// sql := `
    //     SELECT
    //         u.display_name AS "Name",
    //         COUNT(q.id) FILTER (WHERE q.created_at >= NOW() - INTERVAL '1 day') AS "Daily",
    //         COUNT(q.id) FILTER (WHERE q.created_at >= NOW() - INTERVAL '7 days') AS "Weekly",
    //         COUNT(q.id) FILTER (WHERE q.created_at >= NOW() - INTERVAL '30 days') AS "Monthly",
    //         COUNT(q.id) AS "Total (Till Now)"
    //     FROM "user" u
    //     JOIN question q ON u.id = q.user_id
    //     GROUP BY u.id, u.display_name
    //     ORDER BY "Monthly" DESC
    //     LIMIT 20;
   // `
    sql_lite := `
        SELECT
            u.display_name AS "Name",
            COUNT(CASE WHEN q.created_at >= strftime('%s', 'now', '-1 day') THEN q.id END) AS "Daily",
            COUNT(CASE WHEN q.created_at >= strftime('%s', 'now', '-7 days') THEN q.id END) AS "Weekly",
            COUNT(CASE WHEN q.created_at >= strftime('%s', 'now', '-30 days') THEN q.id END) AS "Monthly",
            COUNT(q.id) AS "Total (Till Now)"
        FROM "user" u
        JOIN question q ON u.id = q.user_id
        GROUP BY u.id, u.display_name
        ORDER BY "Monthly" DESC
        LIMIT 20;
`
 

	// Execute raw SQL and map results to the 'res' slice
	err = ar.data.DB.Context(ctx).SQL(sql_lite).Find(&res)
    // --- DEBUG PRINT START ---
    fmt.Printf("DEBUG: Found %d users in DB\n", len(res))
    for i, user := range res {
        fmt.Printf("User[%d]: %+v\n", i, user)
    }
    // --- DEBUG PRINT END ---
	if err != nil {
		return nil, errors.InternalServer(reason.DatabaseError).WithError(err).WithStack()
	}

	return res, nil
}

// GetTopResponder fetches the top 20 users based on answer counts in different time periods
func (ar *AdminReportRepo) GetTopResponder(ctx context.Context) (res []schema.TopResponderItem, err error) {
	// Prefix with schema.
	res = make([]schema.TopResponderItem, 0)

    // sql := `
    //     SELECT
    //         u.display_name AS "Name",
    //         COUNT(a.id) FILTER (WHERE a.created_at >= NOW() - INTERVAL '1 day') AS "Daily",
    //         COUNT(a.id) FILTER (WHERE a.created_at >= NOW() - INTERVAL '7 days') AS "Weekly",
    //         COUNT(a.id) FILTER (WHERE a.created_at >= NOW() - INTERVAL '30 days') AS "Monthly",
    //         COUNT(a.id) AS "Total (Till Now)"
    //     FROM "user" u
    //     JOIN "answer" a ON u.id = a.user_id
    //     GROUP BY u.id, u.display_name
    //     ORDER BY "Monthly" DESC
    //     LIMIT 20;
    // `

    sql_lite := `
        SELECT
            u.display_name AS "username",
            COUNT(CASE WHEN a.created_at >= strftime('%s', 'now', '-1 day') THEN a.id END) AS "daily",
            COUNT(CASE WHEN a.created_at >= strftime('%s', 'now', '-7 days') THEN a.id END) AS "weekly",
            COUNT(CASE WHEN a.created_at >= strftime('%s', 'now', '-30 days') THEN a.id END) AS "monthly",
            COUNT(a.id) AS "total"
        FROM "user" u
        JOIN "answer" a ON u.id = a.user_id
        GROUP BY u.id, u.display_name
        ORDER BY "monthly" DESC
        LIMIT 20;

`
	// Execute raw SQL and map results to the 'res' slice
	err = ar.data.DB.Context(ctx).SQL(sql_lite).Find(&res)
    // --- DEBUG PRINT START ---
    fmt.Printf("DEBUG: Found %d users in DB\n", len(res))
    for i, user := range res {
        fmt.Printf("User[%d]: %+v\n", i, user)
    }
    // --- DEBUG PRINT END ---
	if err != nil {
		return nil, errors.InternalServer(reason.DatabaseError).WithError(err).WithStack()
	}

	return res, nil
}


// GetTopUsersAccepted fetches the top 20 users based on accepted answer counts in different time periods
func (ar *AdminReportRepo) GetTopUsersAccepted(ctx context.Context) (res []schema.TopUsersAcceptedItem, err error) {
	// Prefix with schema.
	res = make([]schema.TopUsersAcceptedItem, 0)

    // sql := `
        // SELECT
        //     u.display_name AS "Name",
        //     COUNT(a.id) FILTER (WHERE q.created_at >= NOW() - INTERVAL '7 days') AS "Weekly Accepted",
        //     COUNT(a.id) FILTER (WHERE q.created_at >= NOW() - INTERVAL '30 days') AS "Monthly Accepted",
        //     COUNT(a.id) AS "Total Accepted (Till Now)"
        // FROM "user" u
        // JOIN "answer" a ON u.id = a.user_id
        // JOIN "question" q ON a.id = q.accepted_answer_id
        // GROUP BY u.id, u.display_name
        // ORDER BY "Monthly Accepted" DESC
        // LIMIT 20;
    // `

    sql_lite := `
        SELECT
            u.display_name AS Name,
            COUNT(CASE WHEN q.created_at >= strftime('%s', 'now', '-7 days') THEN a.id END) AS "Weekly Accepted",
            COUNT(CASE WHEN q.created_at >= strftime('%s', 'now', '-30 days') THEN a.id END) AS "Monthly Accepted",
            COUNT(a.id) AS "Total Accepted (Till Now)"
        FROM "user" u
        JOIN "answer" a ON u.id = a.user_id
        JOIN "question" q ON a.id = q.accepted_answer_id
        GROUP BY u.id, u.display_name
        ORDER BY "Monthly Accepted" DESC
        LIMIT 20;

`
	// Execute raw SQL and map results to the 'res' slice
	err = ar.data.DB.Context(ctx).SQL(sql_lite).Find(&res)
    // --- DEBUG PRINT START ---
    fmt.Printf("DEBUG: Found %d users in DB\n", len(res))
    for i, user := range res {
        fmt.Printf("User[%d]: %+v\n", i, user)
    }
    // --- DEBUG PRINT END ---
	if err != nil {
		return nil, errors.InternalServer(reason.DatabaseError).WithError(err).WithStack()
	}

	return res, nil
}



// GetTopTags fetches the top 20 tags based on question counts in different time periods
func (ar *AdminReportRepo) GetTopTags(ctx context.Context) (res []schema.TopTagsItem, err error) {
	// Prefix with schema.
	res = make([]schema.TopTagsItem, 0)
    sql_lite := `
        SELECT
            t.display_name AS tag_name,
            COUNT(tr.object_id) AS question_count
        FROM tag t
        JOIN tag_rel tr ON t.id = tr.tag_id
        GROUP BY t.id, t.display_name
        ORDER BY question_count DESC;
`

	// Execute raw SQL and map results to the 'res' slice
	err = ar.data.DB.Context(ctx).SQL(sql_lite).Find(&res)
    // --- DEBUG PRINT START ---
    fmt.Printf("DEBUG: Found %d tags in DB\n", len(res))
    for i, tag := range res {
        fmt.Printf("Tag[%d]: %+v\n", i, tag)
    }
    // --- DEBUG PRINT END ---
	if err != nil {
		return nil, errors.InternalServer(reason.DatabaseError).WithError(err).WithStack()
	}

	return res, nil
}

