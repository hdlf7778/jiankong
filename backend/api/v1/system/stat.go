package system

import (
	"github.com/gin-gonic/gin"
	"www.offcn.com/caiji/model/common/response"
	"www.offcn.com/caiji/model/system/request"
)

type StatApi struct {
}

// GetTimeStat 获取消耗时间
func (s *StatApi) GetTimeStat(c *gin.Context) {
	var param request.TimeStat
	c.ShouldBindJSON(&param)

	list, total, err := statService.GetTimeStatList(param)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(response.PageResult{
		Page:     param.Page,
		PageSize: param.PageSize,
		List:     list,
		Total:    total,
	}, "获取成功", c)
}

func (s *StatApi) GetCountStat(c *gin.Context) {
	var param request.CountStat
	c.ShouldBindJSON(&param)

	list, total, err := statService.GetCountStatList(param)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(response.PageResult{
		Page:     param.Page,
		PageSize: param.PageSize,
		List:     list,
		Total:    total,
	}, "获取成功", c)
}
