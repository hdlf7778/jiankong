package system

import (
	"github.com/gin-gonic/gin"
	"strconv"
	"www.offcn.com/caiji/model/common/response"
	"www.offcn.com/caiji/model/system"
	"www.offcn.com/caiji/model/system/request"
	"www.offcn.com/caiji/utils"
)

type KeywordApi struct {
}

// GetKeywordByCat 根据栏目获取关键词
func (k *KeywordApi) GetKeywordByCat(c *gin.Context) {
	var params request.KeywordSearch
	c.ShouldBindJSON(&params)

	if params.Typeid == 0 {
		response.FailWithMessage("参数错误", c)
		return
	}

	keywords := keywordService.GetKeywordByCat(params)
	response.OkWithData(keywords, c)
}

// GetKeywordList 关键词管理列表
func (k *KeywordApi) GetKeywordList(c *gin.Context) {
	var params request.KeywordList
	c.ShouldBindJSON(&params)

	pageInfo := params.PageInfo
	err := utils.Verify(pageInfo, utils.PageInfoVerify)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := keywordService.GetKeywordList(params)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(response.PageResult{
		List:     list,
		Page:     params.Page,
		PageSize: params.PageSize,
		Total:    total,
	}, "查询成功", c)
}

// SaveKeyword 修改/增加关键词
func (k *KeywordApi) SaveKeyword(c *gin.Context) {
	var keyword system.KeywordList
	c.ShouldBindJSON(&keyword)
	if len(keyword.Keywords) == 0 {
		response.FailWithMessage("关键词不能为空", c)
		return
	}

	err := keywordService.SaveKeyword(keyword)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("保存成功", c)
}

// DeleteKeyword 删除成功
func (k *KeywordApi) DeleteKeyword(c *gin.Context) {
	idstr := c.Query("id")
	id, _ := strconv.Atoi(idstr)

	err := keywordService.DeleteKeyword(id)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}
