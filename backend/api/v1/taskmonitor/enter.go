package taskmonitor

import "www.offcn.com/caiji/service"

type ApiGroup struct {
	TaskMonitorApi
}

var taskMonitorService = service.ServiceGroupApp.TaskMonitorGroup.TaskMonitorService
