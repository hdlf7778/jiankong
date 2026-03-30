package articles

import (
	"github.com/gin-gonic/gin"
	v1 "www.offcn.com/caiji/api/v1"
	"www.offcn.com/caiji/middleware"
)

type ArticleRouter struct{}

func (a *ArticleRouter) InitArticleRouter(Router *gin.RouterGroup) {
	articleRouter := Router.Group("article").Use(middleware.OperationRecord())
	articleRouterNoRecord := Router.Group("article")
	articleApi := v1.ApiGroupApp.ArticlesApiGroup.ArticleApi
	{
		articleRouter.POST("publish", articleApi.Publish) //文章发布
		articleRouter.POST("delete", articleApi.Delete)   //删除文章

		articleRouterNoRecord.POST("list", articleApi.List)                                           //文章列表
		articleRouterNoRecord.GET("getArticleInfo", articleApi.GetArticleData)                        //获取文章数据
		articleRouterNoRecord.POST("getCount", articleApi.ArticleCount)                               // 文章统计
		articleRouterNoRecord.POST("getOssUploadToken", articleApi.GetOssUploadToken)                 // 获取阿里云上传oss token
		articleRouterNoRecord.POST("downloadArticleAttachment", articleApi.DownloadArticleAttachment) //下载附件
		articleRouterNoRecord.POST("uploadArticleAttachment", articleApi.UploadArticleAttachment)     //上传附件
		articleRouterNoRecord.POST("analysis", articleApi.Analysis)
		articleRouterNoRecord.POST("rangeList", articleApi.RangeList) // 离散时间范围查询已解析公告
	}
}
