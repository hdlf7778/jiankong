/*
@Time : 2023/9/7 10:04
@Author : yhb
@File : disuse
@Software: GoLand
*/
package system

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"time"
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/common/response"
	"www.offcn.com/caiji/model/system"
	"www.offcn.com/caiji/model/system/request"
	"www.offcn.com/caiji/utils"
)

type DisUseApi struct{}

// GetInfoByName 查找排除词是否存在
func (d *DisUseApi) GetInfoByName(c *gin.Context) {
	k := c.Query("keywords")

	if len(k) == 0 {
		response.FailWithMessage("参数错误", c)
		return
	}

	info := disUseService.GetInfoByName(k)
	response.OkWithData(info, c)
}

// Add 添加排除词
func (d *DisUseApi) Add(c *gin.Context) {
	var info system.DisUseKeyword
	c.ShouldBindJSON(&info)

	if len(info.Keywords) == 0 {
		response.FailWithMessage("关键词不能为空", c)
		return
	}

	if info.Inputtime == 0 {
		info.Inputtime = int(time.Now().Unix())
	}
	if err := disUseService.Add(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 更新文件
	d.updateFile()

	response.Ok(c)
}

// Edit 修改排除词
func (d *DisUseApi) Edit(c *gin.Context) {
	var keywords system.DisUseKeyword
	c.ShouldBindJSON(&keywords)

	if keywords.Id == 0 {
		response.FailWithMessage("ID参数错误", c)
		return
	}
	if len(keywords.Keywords) == 0 {
		response.FailWithMessage("关键词不能为空", c)
		return
	}

	if err := disUseService.Edit(keywords); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 更新文件
	d.updateFile()

	response.Ok(c)
}

// Del 删除
func (d *DisUseApi) Del(c *gin.Context) {
	var ids []int
	c.ShouldBindJSON(&ids)

	if len(ids) == 0 {
		response.FailWithMessage("参数不能为空", c)
		return
	}

	if err := disUseService.Del(ids); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 更新文件
	d.updateFile()

	response.Ok(c)
}

// List 弃用词列表
func (d *DisUseApi) List(c *gin.Context) {
	var disUseRequest request.DisUseSearch
	c.ShouldBindJSON(&disUseRequest)
	list, total, err := disUseService.List(disUseRequest)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(response.PageResult{
		List:     list,
		Page:     disUseRequest.Page,
		PageSize: disUseRequest.PageSize,
		Total:    total,
	}, "查询成功", c)
}

func (d *DisUseApi) updateFile() {
	cmsHeader := make(http.Header)
	cmsHeader.Set("Content-Type", "application/json")
	cmsRequest := utils.NewRequest("http://cms.offcn.com:88/api.php?op=updateCaijiDisUseWord", "GET", "", cmsHeader)
	_, err := utils.SendRequest(cmsRequest)
	if err != nil {
		global.GVA_LOG.Error("更新文件内容失败", zap.Error(err))
	}
}