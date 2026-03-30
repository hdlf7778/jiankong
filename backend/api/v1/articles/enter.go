package articles

import "www.offcn.com/caiji/service"

type ApiGroup struct {
	ArticleApi
}

var (
	articleService = service.ServiceGroupApp.ArticleServiceGroup.ArticleService
	areaService    = service.ServiceGroupApp.SystemServiceGroup.AreaService
	caijiService   = service.ServiceGroupApp.SystemServiceGroup.CaijiService
	catService     = service.ServiceGroupApp.SystemServiceGroup.CatService
	keyService     = service.ServiceGroupApp.SystemServiceGroup.KeywordService
)
