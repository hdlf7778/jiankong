package attachment

import "www.offcn.com/caiji/service"

type ApiGroup struct {
	AttachmentApi
}

var (
	attachmentService = service.ServiceGroupApp.AttachmentServiceGroup.Service
)
