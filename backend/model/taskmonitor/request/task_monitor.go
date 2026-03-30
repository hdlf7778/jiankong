package request

// ListRequest 任务列表请求
type ListRequest struct {
	Page                    int    `json:"page"`
	PageSize                int    `json:"page_size"`
	ArticleId               int    `json:"article_id"`
	ArticleTitle            string `json:"article_title"`
	EntryStatus             int8   `json:"entry_status" gorm:"-"`
	AnnouncementParseStatus int8   `json:"announcement_parse_status" gorm:"-"`
	PositionParseStatus     int8   `json:"position_parse_status" gorm:"-"`
	Operator                string `json:"operator"`
	ExamType                int    `json:"exam_type"`
	PublishStartTime        int64  `json:"publish_start_time"`
	PublishEndTime          int64  `json:"publish_end_time"`
	CreateStartTime         int64  `json:"create_start_time"`
	CreateEndTime           int64  `json:"create_end_time"`
}

// SetDefaults 设置默认值，状态字段默认-1表示不筛选
func (r *ListRequest) SetDefaults() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 10
	}
}

// DetailRequest 任务详情请求
type DetailRequest struct {
	TaskId string `json:"task_id" binding:"required"`
}

// StatsRequest 统计请求
type StatsRequest struct{}

// ReparseRequest 重新解析请求
type ReparseRequest struct {
	TaskId        string `json:"task_id" binding:"required"`
	Type          string `json:"type" binding:"required"`
	PromptContent string `json:"prompt_content"`
}

// BatchReparseRequest 批量重新解析请求
type BatchReparseRequest struct {
	TaskIds []string `json:"task_ids" binding:"required"`
	Type    string   `json:"type" binding:"required"`
}
