package request

type List struct {
	ExamType    uint32 `json:"exam_type"`
	Type        uint32 `json:"type"`
	PhaseStatus uint32 `json:"phase_status"`
	DbStatus    uint32 `json:"db_status"`
	Page        int    `json:"page"`
	PageSize    int    `json:"page_size"`
}

type ListDetail struct {
	PromptId int `json:"prompt_id" binding:"required"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

type Add struct {
	Type     uint32   `json:"type" binding:"required"`
	Content  string   `json:"content" binding:"required"`
	ExamType uint32   `json:"exam_type"`
	Date     []string `json:"date" binding:"required"`
	Num      uint32   `json:"num" binding:"required"`
	Username string   `json:"username" binding:"required"`
}

type Edit struct {
	Id       uint32 `json:"id" binding:"required"`
	Content  string `json:"content"`
	ExamType uint32 `json:"exam_type"`
}

type Exec struct {
	Id    uint32 `json:"id" binding:"required"`
	Year  uint32 `json:"year"`
	Mouth uint32 `json:"mouth"`
}

type UpdateAIGCReq struct {
	PromptId             int    `json:"prompt_id" binding:"required"`
	ArticleId            int    `json:"article_id"`
	AnalysisContent      string `json:"analysis_content"`
	PositionBaseDetailId int    `json:"position_base_detail_id"`
}
