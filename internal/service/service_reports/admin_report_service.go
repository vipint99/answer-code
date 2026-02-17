package service_reports

import (
	"context"

	"github.com/apache/answer/internal/schema"
)

type AdminReportRepo interface {
	GetStatistics(ctx context.Context) (res *schema.GetAdminReportRes, err error)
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
