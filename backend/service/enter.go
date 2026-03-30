package service

import (
	"www.offcn.com/caiji/service/announcement_detail"
	"www.offcn.com/caiji/service/articles"
	"www.offcn.com/caiji/service/attachment"
	"www.offcn.com/caiji/service/example"
	"www.offcn.com/caiji/service/prompt"
	"www.offcn.com/caiji/service/system"
	"www.offcn.com/caiji/service/taskmonitor"
)

type ServiceGroup struct {
	SystemServiceGroup      system.ServiceGroup
	ExampleServiceGroup     example.ServiceGroup
	ArticleServiceGroup     articles.ServiceGroup
	AttachmentServiceGroup  attachment.ServiceGroup
	PromptServiceGroup      prompt.ServiceGroup
	AnnouncementDetailGroup announcement_detail.ServiceGroup
	TaskMonitorGroup        taskmonitor.ServiceGroup
}

var ServiceGroupApp = new(ServiceGroup)
