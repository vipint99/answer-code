package controller

import (
	"github.com/apache/answer/internal/base/handler"
	"github.com/apache/answer/internal/service/service_reports" // Use the full path
	"github.com/gin-gonic/gin"
)

type AdminReportController struct {
	adminReportService *service_reports.AdminReportService
}

func NewAdminReportController(adminReportService *service_reports.AdminReportService) *AdminReportController {
	return &AdminReportController{adminReportService: adminReportService}
}

//	func (ac *AdminReportController) GetReportStats(ctx *gin.Context) {
//		res, err := ac.adminReportService.GetReport(ctx)
//		handler.HandleResponse(ctx, err, res)
//	}
// func (ac *AdminReportController) GetReportStats(c *gin.Context) {
// 	// panic("I AM RUNNING") // If you visit the URL and the server crashes, the route is correct!
// 	res, err := ac.adminReportService.GetReport(c.Request.Context())
// 	handler.HandleResponse(c, err, res)
// }

func (ac *AdminReportController) GetReportStats(c *gin.Context) {
    res, err := ac.adminReportService.GetReport(c.Request.Context())

    // Create a list that the React "map" function can understand
    reportList := []gin.H{
        {"label": "Total Questions", "count": res.QuestionCount},
        {"label": "Total Users",     "count": res.UserCount},
        {"label": "Total Answers",   "count": res.AnswerCount},
    }

    handler.HandleResponse(c, err, gin.H{
        "list": reportList, // React is looking for "list"
    })
}

