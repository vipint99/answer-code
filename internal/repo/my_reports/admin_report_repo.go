package my_reports

import (
    "context"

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