package request

// ListRequest 任务列表请求
// 状态字段使用 *int8 指针，nil 表示不筛选，避免零值 0 与"待处理"状态冲突
type ListRequest struct {
	Page                    int    `json:"page"`
	PageSize                int    `json:"page_size"`
	ArticleId               int    `json:"article_id"`
	ArticleTitle            string `json:"article_title"`
	EntryStatus             *int8  `json:"entry_status"`
	AnnouncementParseStatus *int8  `json:"announcement_parse_status"`
	PositionParseStatus     *int8  `json:"position_parse_status"`
	Operator                string `json:"operator"`
	ExamType                int    `json:"exam_type"`
	PublishStartTime        int64  `json:"publish_start_time"`
	PublishEndTime          int64  `json:"publish_end_time"`
	CreateStartTime         int64  `json:"create_start_time"`
	CreateEndTime           int64  `json:"create_end_time"`
}

// SetDefaults 设置默认值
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
