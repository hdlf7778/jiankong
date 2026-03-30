package taskmonitor

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"www.offcn.com/caiji/model/common/response"
	"www.offcn.com/caiji/model/taskmonitor/request"
	"www.offcn.com/caiji/utils"
)

type TaskMonitorApi struct{}

// getOperator 从 JWT claims 中提取操作人，格式: "姓名(mis号)"
func getOperator(c *gin.Context) string {
	userInfo := utils.GetUserInfo(c)
	if userInfo == nil {
		return ""
	}
	if userInfo.Username != "" {
		return fmt.Sprintf("%s(%s)", userInfo.NickName, userInfo.Username)
	}
	return userInfo.NickName
}

// List 获取任务列表
func (a *TaskMonitorApi) List(c *gin.Context) {
	var req request.ListRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	list, total, err := taskMonitorService.List(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "获取成功!", c)
}

// Detail 获取任务详情
func (a *TaskMonitorApi) Detail(c *gin.Context) {
	var req request.DetailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	detail, err := taskMonitorService.GetDetail(req.TaskId)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(detail, "获取成功!", c)
}

// Stats 获取今日统计
func (a *TaskMonitorApi) Stats(c *gin.Context) {
	stats, err := taskMonitorService.GetStats()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(stats, "获取成功!", c)
}

// Reparse 重新解析
func (a *TaskMonitorApi) Reparse(c *gin.Context) {
	var req request.ReparseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	operator := getOperator(c)

	if err := taskMonitorService.Reparse(req, operator); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("操作成功!", c)
}

// BatchReparse 批量重新解析
func (a *TaskMonitorApi) BatchReparse(c *gin.Context) {
	var req request.BatchReparseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误: "+err.Error(), c)
		return
	}

	operator := getOperator(c)

	if err := taskMonitorService.BatchReparse(req, operator); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("操作成功!", c)
}
