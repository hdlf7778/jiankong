/*
@Time : 2023/9/26 15:03
@Author : yhb
@File : adopt_word
@Software: GoLand
*/
package system

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"strings"
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/common/response"
	"www.offcn.com/caiji/model/system/request"
	response2 "www.offcn.com/caiji/model/system/response"
	"www.offcn.com/caiji/utils"
)

type AdoptWordApi struct{}

// Listorder 排序
func (a *AdoptWordApi) Listorder(c *gin.Context) {
	var param request.AdoptWord
	c.ShouldBindJSON(&param)
	if param.ID == 0 {
		response.FailWithMessage("参数错误，ID不能为空！", c)
		return
	}

	if err := adoptWordService.Listorder(param); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.Ok(c)
}

func (a *AdoptWordApi) GetWordList(c *gin.Context) {
	var param request.AdoptWord
	c.ShouldBindJSON(&param)
	list, total := adoptWordService.GetWordList(param)

	var res []response2.AdoptWord
	for _, v := range list {
		catName := ""
		for _, item := range v.AdoptRelates {
			cStr := ""
			cat := catService.GetParentCat(int(item.CatId))
			for _, cInfo := range cat {
				cStr += cInfo.Name + "-"
			}
			cStr = strings.Trim(cStr, "-")
			catName += cStr + " "
		}

		catName = strings.Trim(catName, " ")
		res = append(res, response2.AdoptWord{v, catName})
	}
	response.OkWithDetailed(response.PageResult{
		List:     res,
		Page:     param.Page,
		PageSize: param.PageSize,
		Total:    total,
	}, "查询成功", c)
}

func (a *AdoptWordApi) AddWord(c *gin.Context) {
	var adoptData request.AdoptWord
	c.ShouldBindJSON(&adoptData)

	if adoptData.Name == "" {
		response.FailWithMessage("认领词不能为空", c)
		return
	}
	if len(adoptData.CatId) == 0 {
		response.FailWithMessage("关联栏目不能为空", c)
		return
	}

	if err := adoptWordService.AddWord(adoptData); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	a.updateFile()

	response.Ok(c)
}

// updateFile 将认领库的词更新到cms后台的文件里，用于文本检测
func (a *AdoptWordApi) updateFile() {
	cmsHeader := make(http.Header)
	cmsHeader.Set("Content-Type", "application/json")
	cmsRequest := utils.NewRequest(global.GVA_CONFIG.System.CmsHost+"api.php?op=caijiAdoptFile", "GET", "", cmsHeader)
	_, err := utils.SendRequest(cmsRequest)
	if err != nil {
		global.GVA_LOG.Error("更新认领库文件失败", zap.Error(err))
	}
}

func (a *AdoptWordApi) EditWord(c *gin.Context) {
	var adoptData request.AdoptWord
	c.ShouldBindJSON(&adoptData)

	if adoptData.Name == "" {
		response.FailWithMessage("认领词不能为空", c)
		return
	}
	if len(adoptData.CatId) == 0 {
		response.FailWithMessage("关联栏目不能为空", c)
		return
	}

	if err := adoptWordService.EditWord(adoptData); err != nil {
		response.FailWithMessage("修改失败"+err.Error(), c)
	}

	a.updateFile()

	response.Ok(c)
}

func (a *AdoptWordApi) DelWord(c *gin.Context) {
	var ids []int
	c.ShouldBindJSON(&ids)

	if len(ids) == 0 {
		response.FailWithMessage("参数错误", c)
		return
	}

	if err := adoptWordService.DelWord(ids); err != nil {
		response.FailWithMessage("删除失败"+err.Error(), c)
		return
	}

	a.updateFile()

	response.Ok(c)
}
