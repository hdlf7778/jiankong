package announcement_detail

import (
	"github.com/gin-gonic/gin"
	v1 "www.offcn.com/caiji/api/v1"
)

type AnnouncementDetailRouter struct {
}

func (a *AnnouncementDetailRouter) InitAnnouncementDetailRouter(Router *gin.RouterGroup) {
	announcementDetailRouter := Router.Group("announcementDetail")
	announcementDetailApi := v1.ApiGroupApp.AnnouncementDetailApiGroup.AnnouncementDetailApi
	{
		announcementDetailRouter.POST("list", announcementDetailApi.List)
	}
}
