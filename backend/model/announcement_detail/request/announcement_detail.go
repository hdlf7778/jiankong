package request

type List struct {
	Id             uint32 `json:"id"`
	AnnouncementId uint32 `json:"announcement_id"`
	Title          string `json:"title"`
	Status         uint32 `json:"status"`
	Page           int    `json:"page"`
	PageSize       int    `json:"page_size"`
}
