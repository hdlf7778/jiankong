package system

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"strconv"
	"www.offcn.com/caiji/model/common/response"
	"www.offcn.com/caiji/model/system"
)

type TypeApi struct{}

// GetType 获取考试类型
func (t *TypeApi) GetType(c *gin.Context) {
	types, err := typeService.GetType()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(types, c)
}

// AddType 添加考试类型
func (t *TypeApi) AddType(c *gin.Context) {
	var typeJob system.Type
	c.ShouldBindJSON(&typeJob)

	fmt.Println(typeJob)
	err := typeService.AddType(&typeJob)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
	}

	response.OkWithMessage("操作成功", c)
}

// DelType 删除一个考试类型
func (t *TypeApi) DelType(c *gin.Context) {
	tid := c.Query("id")
	id, _ := strconv.Atoi(tid)

	if id == 0 {
		response.FailWithMessage("参数错误", c)
		return
	}

	err := typeService.DelType(id)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功", c)
}
