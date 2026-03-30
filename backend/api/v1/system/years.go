package system

import (
	"time"

	"github.com/gin-gonic/gin"
	"www.offcn.com/caiji/model/common/response"
	"www.offcn.com/caiji/model/system"
)

type YearsApi struct{}

func (y *YearsApi) List(c *gin.Context) {
	list, err := yearsService.List()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(list, c)
}

// Add 添加
func (y *YearsApi) Add(c *gin.Context) {
	var info system.Years
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage("参数解析失败 "+err.Error(), c)
		return
	}
	if info.Add_time == 0 {
		info.Add_time = int(time.Now().Unix())
	}
	if err := yearsService.Add(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.Ok(c)
}

// Edit 修改
func (y *YearsApi) Edit(c *gin.Context) {
	var info system.Years
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage("参数格式错误！"+err.Error(), c)
		return
	}

	if info.Id == 0 {
		response.FailWithMessage("ID不能为空！", c)
		return
	}

	if err := yearsService.Edit(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
}

// IsExistName 判断年份是否存在
func (y *YearsApi) IsExistName(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		response.FailWithMessage("参数不能为空！", c)
		return
	}

	status := yearsService.IsExistName(name)
	response.OkWithData(status, c)
}
