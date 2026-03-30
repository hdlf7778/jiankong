package system

import (
	"www.offcn.com/caiji/service"
)

type ApiGroup struct {
	DBApi
	JwtApi
	BaseApi
	SystemApi
	CasbinApi
	AutoCodeApi
	SystemApiApi
	AuthorityApi
	DictionaryApi
	AuthorityMenuApi
	OperationRecordApi
	AutoCodeHistoryApi
	DictionaryDetailApi
	AuthorityBtnApi
	CaijiApi
	AreaApi
	TypeApi
	StatApi
	CatApi
	KeywordApi
	DisUseApi
	AdoptWordApi
	YearsApi
}

var (
	apiService              = service.ServiceGroupApp.SystemServiceGroup.ApiService
	jwtService              = service.ServiceGroupApp.SystemServiceGroup.JwtService
	menuService             = service.ServiceGroupApp.SystemServiceGroup.MenuService
	userService             = service.ServiceGroupApp.SystemServiceGroup.UserService
	initDBService           = service.ServiceGroupApp.SystemServiceGroup.InitDBService
	casbinService           = service.ServiceGroupApp.SystemServiceGroup.CasbinService
	autoCodeService         = service.ServiceGroupApp.SystemServiceGroup.AutoCodeService
	baseMenuService         = service.ServiceGroupApp.SystemServiceGroup.BaseMenuService
	authorityService        = service.ServiceGroupApp.SystemServiceGroup.AuthorityService
	dictionaryService       = service.ServiceGroupApp.SystemServiceGroup.DictionaryService
	systemConfigService     = service.ServiceGroupApp.SystemServiceGroup.SystemConfigService
	operationRecordService  = service.ServiceGroupApp.SystemServiceGroup.OperationRecordService
	autoCodeHistoryService  = service.ServiceGroupApp.SystemServiceGroup.AutoCodeHistoryService
	dictionaryDetailService = service.ServiceGroupApp.SystemServiceGroup.DictionaryDetailService
	authorityBtnService     = service.ServiceGroupApp.SystemServiceGroup.AuthorityBtnService
	caijiService            = service.ServiceGroupApp.SystemServiceGroup.CaijiService
	AreaService             = service.ServiceGroupApp.SystemServiceGroup.AreaService
	typeService             = service.ServiceGroupApp.SystemServiceGroup.TypeService
	statService             = service.ServiceGroupApp.SystemServiceGroup.StatService
	catService              = service.ServiceGroupApp.SystemServiceGroup.CatService
	keywordService          = service.ServiceGroupApp.SystemServiceGroup.KeywordService
	disUseService           = service.ServiceGroupApp.SystemServiceGroup.DisUseService
	adoptWordService        = service.ServiceGroupApp.SystemServiceGroup.AdoptWordService
	yearsService            = service.ServiceGroupApp.SystemServiceGroup.YearsService
)
