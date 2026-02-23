package service_reports

import (
	"context"

	"github.com/apache/answer/internal/schema"
)

type AdminReportRepo interface {
	GetStatistics(ctx context.Context) (res *schema.GetAdminReportRes, err error)
	// Add this line
	GetHotQuestions(ctx context.Context) (res []schema.HotQuestionItem, err error)
	GetTopUsers(ctx context.Context) (res []schema.TopUserItem, err error)
	GetTopResponder(ctx context.Context) (res []schema.TopResponderItem, err error)
	GetTopUsersAccepted(ctx context.Context) (res []schema.TopUsersAcceptedItem, err error)
	GetTopTags(ctx context.Context) (res []schema.TopTagsItem, err error)
}

type AdminReportService struct {
	adminReportRepo AdminReportRepo
}

func NewAdminReportService(adminReportRepo AdminReportRepo) *AdminReportService {
	return &AdminReportService{adminReportRepo: adminReportRepo}
}

func (as *AdminReportService) GetReport(ctx context.Context) (*schema.GetAdminReportRes, error) {
	return as.adminReportRepo.GetStatistics(ctx)
}

func (as *AdminReportService) GetTopHotQuestions(ctx context.Context) (resp *schema.GetHotQuestionsRes, err error) {
	list, err := as.adminReportRepo.GetHotQuestions(ctx)
	if err != nil {
		return nil, err
	}
	return &schema.GetHotQuestionsRes{List: list}, nil
}

func (as *AdminReportService) GetTopUsers(ctx context.Context) (resp *schema.GetTopUsersRes, err error) {
	// For now, we can return an empty list or mock data. You can implement this later.
	// 1. Call the Repo (this will trigger your SQL and your Debug prints)
	list, err := as.adminReportRepo.GetTopUsers(ctx)
	if err != nil {
		return nil, err
	}

	// 2. Return the actual data found in the DB
	return &schema.GetTopUsersRes{List: list}, nil
}

func (as *AdminReportService) GetTopResponder(ctx context.Context) (resp *schema.GetTopRespondersRes, err error) {
	list, err := as.adminReportRepo.GetTopResponder(ctx)
	if err != nil {
		return nil, err
	}
	return &schema.GetTopRespondersRes{List: list}, nil
}

func (as *AdminReportService) GetTopUsersAccepted(ctx context.Context) (resp *schema.GetTopUsersAccepted, err error) {
	list, err := as.adminReportRepo.GetTopUsersAccepted(ctx)
	if err != nil {
		return nil, err
	}
	return &schema.GetTopUsersAccepted{List: list}, nil
}

func (as *AdminReportService) GetTopTags(ctx context.Context) (resp *schema.GetTopTagsRes, err error) {
	list, err := as.adminReportRepo.GetTopTags(ctx)
	if err != nil {
		return nil, err
	}
	return &schema.GetTopTagsRes{List: list}, nil
}	