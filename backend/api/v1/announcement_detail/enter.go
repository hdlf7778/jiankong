package announcement_detail

import "www.offcn.com/caiji/service"

type ApiGroup struct {
	AnnouncementDetailApi
}

var (
	AnnouncementDetailService = service.ServiceGroupApp.AnnouncementDetailGroup.AnnouncementDetailService
)
