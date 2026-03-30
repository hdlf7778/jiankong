package prompt

import "www.offcn.com/caiji/service"

type ApiGroup struct {
	PromptApi
}

var (
	promptService = service.ServiceGroupApp.PromptServiceGroup.PromptService
)
