package taskmonitor

import (
	"github.com/gin-gonic/gin"
	v1 "www.offcn.com/caiji/api/v1"
)

type TaskMonitorRouter struct{}

func (r *TaskMonitorRouter) InitTaskMonitorRouter(Router *gin.RouterGroup) {
	tmRouter := Router.Group("taskMonitor")
	tmApi := v1.ApiGroupApp.TaskMonitorApiGroup.TaskMonitorApi
	{
		tmRouter.POST("list", tmApi.List)
		tmRouter.POST("detail", tmApi.Detail)
		tmRouter.POST("stats", tmApi.Stats)
		tmRouter.POST("reparse", tmApi.Reparse)
		tmRouter.POST("batchReparse", tmApi.BatchReparse)
	}
}
