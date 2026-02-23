package controller

import (
	"fmt"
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

// GetHotQuestions godoc
// @Summary Get top hot questions
// @Router /answer/admin/api/data/reports/hot [get]
func (ac *AdminReportController) GetHotQuestions(ctx *gin.Context) {
    resp, err := ac.adminReportService.GetTopHotQuestions(ctx)
    if err != nil {
        handler.HandleResponse(ctx, err, nil)
        return
    }
    handler.HandleResponse(ctx, nil, resp)
}

// GetTopUsers godoc
// @Summary Get top users by activity
// @Router /answer/admin/api/data/reports/top-users [get]
func (ac *AdminReportController) GetTopUsers(ctx *gin.Context) {
    fmt.Println("!!! API CALLED: GetTopUsers !!!") // This should show up in your 'answer run' terminal
    resp, err := ac.adminReportService.GetTopUsers(ctx)
    if err != nil {
        handler.HandleResponse(ctx, err, nil)
        return
    }
    handler.HandleResponse(ctx, nil, resp)
}       

func (ac *AdminReportController) GetTopResponder(ctx *gin.Context) {
    fmt.Println("!!! API CALLED: GetTopResponder !!!") // This should show up in your 'answer run' terminal
    resp, err := ac.adminReportService.GetTopResponder(ctx)
    if err != nil {
        handler.HandleResponse(ctx, err, nil)
        return
    }
    handler.HandleResponse(ctx, nil, resp)
}

func (ac *AdminReportController) GetTopUsersAccepted(ctx *gin.Context) {
    fmt.Println("!!! API CALLED: GetTopUsersAccepted !!!") // This should show up in your 'answer run' terminal
    resp, err := ac.adminReportService.GetTopUsersAccepted(ctx)
    if err != nil {
        handler.HandleResponse(ctx, err, nil)
        return
    }
    handler.HandleResponse(ctx, nil, resp)
}

func (ac *AdminReportController) GetTopTags(ctx *gin.Context) {
    fmt.Println("!!! API CALLED: GetTopTags !!!") // This should show up in your 'answer run' terminal
    resp, err := ac.adminReportService.GetTopTags(ctx)
    if err != nil {
        handler.HandleResponse(ctx, err, nil)
        return
    }
    handler.HandleResponse(ctx, nil, resp)
}   