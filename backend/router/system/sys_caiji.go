package system

import (
	"github.com/gin-gonic/gin"
	v1 "www.offcn.com/caiji/api/v1"
	"www.offcn.com/caiji/middleware"
)

type CaijiRouter struct{}

func (s *CaijiRouter) InitCaijiRouter(Router *gin.RouterGroup) {
	caijiRouter := Router.Group("caiji").Use(middleware.OperationRecord())
	userRouterWithoutRecord := Router.Group("caiji")
	caijiApi := v1.ApiGroupApp.SystemApiGroup.CaijiApi
	{
		caijiRouter.POST("editCaijiAdopt", caijiApi.EditCaijiAdopt) // 修改认领栏目
		caijiRouter.POST("deleteNews", caijiApi.DeleteNews)         // 删除采集的文章
		caijiRouter.GET("deleteNode", caijiApi.DeleteNode)          // 删除节点
		caijiRouter.POST("deleteBackup", caijiApi.DeleteBackup)     // 删除备用库文章
		caijiRouter.POST("pushBackup", caijiApi.PushBackup)         // 推送备用库文章
		caijiRouter.POST("caijiAdopt", caijiApi.CaijiAdopt)         // 认领 / 取消认领
		caijiRouter.POST("saveNodeInfo", caijiApi.SaveNodeInfo)     // 保存规则配置
		caijiRouter.GET("joinList", caijiApi.JoinList)              // 加入抓取队列
		caijiRouter.POST("recovery", caijiApi.CaijiRecovery)        // 已弃用恢复
	}
	{
		userRouterWithoutRecord.POST("getNodeList", caijiApi.GetCaijiNodeList)   // 获取网站库列表
		userRouterWithoutRecord.POST("getCaijiList", caijiApi.GetCaijiList)      // 获取文章列表
		userRouterWithoutRecord.GET("getCaijiContent", caijiApi.GetCaijiContent) // 获取文章内容
		userRouterWithoutRecord.GET("getNodeInfo", caijiApi.GetNodeInfo)         // 获取文章内容
		userRouterWithoutRecord.POST("checkContent", caijiApi.CheckContent)      //检测敏感词
		userRouterWithoutRecord.POST("getBackupList", caijiApi.BackupList)       // 获取备用库文章列表
		userRouterWithoutRecord.POST("exportNodeList", caijiApi.ExportNodeList)  // 导出网站列表
	}

	// 地区管理接口
	AreaRouter := Router.Group("area")
	areaApi := v1.ApiGroupApp.SystemApiGroup.AreaApi
	{
		AreaRouter.GET("getProvince", areaApi.GetProvince) // 获取省份地区列表
		AreaRouter.GET("getCity", areaApi.GetCity)         // 获取省份地区列表
		AreaRouter.GET("getAll", areaApi.GetAll)           // 获取省份地区列表

		AreaRouter.POST("addArea", areaApi.AddArea)   // 增加地区
		AreaRouter.GET("delArea", areaApi.DelArea)    // 删除地区
		AreaRouter.POST("editArea", areaApi.EditArea) // 修改地区
	}

	// 考试类型接口
	TypeRouter := Router.Group("type")
	typeApi := v1.ApiGroupApp.SystemApiGroup.TypeApi
	{
		TypeRouter.GET("getType", typeApi.GetType)  // 获取考试类型列表
		TypeRouter.POST("addType", typeApi.AddType) // 添加考试类型列表
		TypeRouter.GET("delType", typeApi.DelType)  // 删除考试类型列表
	}

	// 统计接口
	StatRouter := Router.Group("stat")
	statApi := v1.ApiGroupApp.SystemApiGroup.StatApi
	{
		StatRouter.POST("getTimeStat", statApi.GetTimeStat)
		StatRouter.POST("getCountStat", statApi.GetCountStat)
	}

	// 栏目管理接口
	CatRouter := Router.Group("cat")
	catApi := v1.ApiGroupApp.SystemApiGroup.CatApi
	{
		CatRouter.GET("getCatList", catApi.GetCatList) // 获取栏目列表
		CatRouter.GET("getCatTree", catApi.GetCatTree) // 获取栏目树
		//CatRouter.POST("getCatTreeLevel", catApi.GetCatTreeLevel) // 获取栏目树
		CatRouter.POST("saveCat", catApi.SaveCat)          // 获取栏目树
		CatRouter.GET("getCatExist", catApi.GetCatExist)   // 检查栏目是否存在
		CatRouter.GET("deleteCat", catApi.DeleteCat)       // 删除栏目
		CatRouter.GET("getParentCat", catApi.GetParentCat) // 获取父级栏目
		CatRouter.GET("hide", catApi.Hide)                 // 弃用栏目
	}

	//关键词管理接口
	KwRouter := Router.Group("keyword")
	keywordApi := v1.ApiGroupApp.SystemApiGroup.KeywordApi
	{
		KwRouter.POST("getKeywordList", keywordApi.GetKeywordList)   // 获取关键词列表
		KwRouter.POST("saveKeyword", keywordApi.SaveKeyword)         // 保存数据
		KwRouter.GET("deleteKeyword", keywordApi.DeleteKeyword)      // 删除关键词
		KwRouter.POST("getKeywordByCat", keywordApi.GetKeywordByCat) // 根据栏目获取关键词
	}

	//弃用词管理
	DisuseRouter := Router.Group("disUseKeyword")
	disUseKeywordApi := v1.ApiGroupApp.SystemApiGroup.DisUseApi
	{
		DisuseRouter.POST("list", disUseKeywordApi.List)                  //获取列表
		DisuseRouter.POST("edit", disUseKeywordApi.Edit)                  //修改
		DisuseRouter.POST("add", disUseKeywordApi.Add)                    //添加
		DisuseRouter.POST("del", disUseKeywordApi.Del)                    //删除
		DisuseRouter.GET("getInfoByName", disUseKeywordApi.GetInfoByName) //查找关键词是否存在
	}

	//认领词管理
	AdoptWordRouter := Router.Group("adoptWord")
	adoptWordApi := v1.ApiGroupApp.SystemApiGroup.AdoptWordApi
	{
		AdoptWordRouter.POST("list", adoptWordApi.GetWordList)
		AdoptWordRouter.POST("addWord", adoptWordApi.AddWord)
		AdoptWordRouter.POST("editWord", adoptWordApi.EditWord)
		AdoptWordRouter.POST("delWord", adoptWordApi.DelWord)
		AdoptWordRouter.POST("listorder", adoptWordApi.Listorder) //排序
	}

	//年份管理
	YearsRouter := Router.Group("years")
	yearsApi := v1.ApiGroupApp.SystemApiGroup.YearsApi
	{
		YearsRouter.GET("list", yearsApi.List)               // 列表
		YearsRouter.POST("add", yearsApi.Add)                // 添加
		YearsRouter.PUT("edit", yearsApi.Edit)               // 修改
		YearsRouter.GET("isExistName", yearsApi.IsExistName) // 判断年份是否存在
	}
}

func (s *CaijiRouter) InitCaijiRouterPublic(Router *gin.RouterGroup) {
	// 栏目管理接口
	CatRouter := Router.Group("cat")
	catApi := v1.ApiGroupApp.SystemApiGroup.CatApi
	{
		CatRouter.POST("getCatTreeLevel", catApi.GetCatTreeLevel) // 获取栏目树
	}
}
