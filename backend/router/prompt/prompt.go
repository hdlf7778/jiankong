package prompt

import (
	"github.com/gin-gonic/gin"
	v1 "www.offcn.com/caiji/api/v1"
	"www.offcn.com/caiji/utils"
)

type PromptRouter struct{}

func (a *PromptRouter) InitPromptRouter(Router *gin.RouterGroup) {
	//promptRouter := Router.Group("prompt").Use(middleware.OperationRecord())
	promptRouter := Router.Group("prompt")
	promptApi := v1.ApiGroupApp.PromptApiGroup.PromptApi
	{
		promptRouter.POST("add", promptApi.Add)               //提示词列表
		promptRouter.POST("list", promptApi.List)             //提示词列表
		promptRouter.POST("listDetail", promptApi.ListDetail) //提示词列表
		promptRouter.POST("edit", promptApi.Edit)             //编辑
		promptRouter.POST("toGraph", promptApi.ToGraph)       //编辑
		promptRouter.POST("delete", promptApi.Delete)         //删除
		promptRouter.POST("exec", promptApi.Exec)             // 执行
		//promptRouter.POST("updateAIGC", promptApi.UpdateAIGC) // 修改提示词解析后的公告，职位数据
		// 修改提示词解析后的公告，职位数据
		promptRouter.POST("updateAIGC", func(c *gin.Context) {
			utils.ForwardERPRequest(c, "/api/caiJi/updateAIGC")
		})
		// 获取专业数据,使用封装好的 ForwardERPRequest 函数
		promptRouter.POST("getMajorList", func(c *gin.Context) {
			utils.ForwardERPRequest(c, "/api/caiJi/majors/list")
		})
		// 获取地区树形结构
		promptRouter.POST("getDistrictTreeList", func(c *gin.Context) {
			utils.ForwardERPRequest(c, "/api/caiJi/districtTree/list")
		})
		// 获取通用配置（除专业，地点，考试类型外）
		promptRouter.POST("getCommonConfig", func(c *gin.Context) {
			utils.ForwardERPRequest(c, "/api/caiJi/getCommonConfig")
		})
		// 获取匹配的职位列表
		promptRouter.POST("graphPosition", func(c *gin.Context) {
			utils.ForwardERPRequest(c, "/api/caiJi/position/graphPosition")
		})
		// 获取资格证书
		promptRouter.POST("getAllQualificationCertificate", func(c *gin.Context) {
			utils.ForwardERPRequest(c, "/api/caiJi/getAllQualificationCertificate")
		})
	}
}
