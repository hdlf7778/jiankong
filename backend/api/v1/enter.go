package v1

import (
	"www.offcn.com/caiji/api/v1/announcement_detail"
	"www.offcn.com/caiji/api/v1/articles"
	"www.offcn.com/caiji/api/v1/attachment"
	"www.offcn.com/caiji/api/v1/example"
	"www.offcn.com/caiji/api/v1/prompt"
	"www.offcn.com/caiji/api/v1/system"
	"www.offcn.com/caiji/api/v1/taskmonitor"
)

type ApiGroup struct {
	SystemApiGroup             system.ApiGroup
	ExampleApiGroup            example.ApiGroup
	ArticlesApiGroup           articles.ApiGroup
	AttachmentApiGroup         attachment.ApiGroup
	PromptApiGroup             prompt.ApiGroup
	AnnouncementDetailApiGroup announcement_detail.ApiGroup
	TaskMonitorApiGroup        taskmonitor.ApiGroup
}

var ApiGroupApp = new(ApiGroup)
