package taskmonitor

// TaskMonitor 任务监控主表
type TaskMonitor struct {
	Id                      uint64 `gorm:"column:id;primary_key;AUTO_INCREMENT;NOT NULL" json:"id"`
	TaskId                  string `gorm:"column:task_id;uniqueIndex;NOT NULL;comment:'任务ID格式T{YYYYMMDD}{序号}'" json:"task_id"`
	ArticleId               int    `gorm:"column:article_id;NOT NULL;comment:'文章ID'" json:"article_id"`
	ArticleTable            string `gorm:"column:article_table;NOT NULL;comment:'文章所在分表名如coll_news_2026_03'" json:"article_table"`
	ArticleTitle            string `gorm:"column:article_title;NOT NULL;comment:'文章标题'" json:"article_title"`
	ExamType                int    `gorm:"column:exam_type;default:0;NOT NULL;comment:'考试类型ID关联type_job.id'" json:"exam_type"`
	PublishTime             int64  `gorm:"column:publish_time;default:0;NOT NULL;comment:'发布时间Unix时间戳秒'" json:"publish_time"`
	PositionFiles           string `gorm:"column:position_files;type:text;comment:'职位表文件JSON数组'" json:"position_files"`
	EntryStatus             int8   `gorm:"column:entry_status;default:0;NOT NULL;comment:'录入状态0待处理1处理中2成功3失败'" json:"entry_status"`
	EntryError              string `gorm:"column:entry_error;type:text;comment:'录入报错内容'" json:"entry_error"`
	AnnouncementParseStatus int8   `gorm:"column:announcement_parse_status;default:0;NOT NULL;comment:'公告解析状态0待解析1处理中2成功3失败'" json:"announcement_parse_status"`
	AnnouncementParseError  string `gorm:"column:announcement_parse_error;type:text;comment:'公告解析报错内容'" json:"announcement_parse_error"`
	PositionParseStatus     int8   `gorm:"column:position_parse_status;default:0;NOT NULL;comment:'职位解析状态0待解析1处理中2成功3失败'" json:"position_parse_status"`
	PositionParseError      string `gorm:"column:position_parse_error;type:text;comment:'职位解析报错内容'" json:"position_parse_error"`
	EntryPositionCount      int    `gorm:"column:entry_position_count;default:0;NOT NULL;comment:'录入职位数'" json:"entry_position_count"`
	ParsePositionCount      int    `gorm:"column:parse_position_count;default:0;NOT NULL;comment:'解析职位数'" json:"parse_position_count"`
	Operator                string `gorm:"column:operator;NOT NULL;comment:'操作人格式姓名(mis号)'" json:"operator"`
	AnnouncementPromptExecId string `gorm:"column:announcement_prompt_exec_id;comment:'公告解析提示词执行ID'" json:"announcement_prompt_exec_id"`
	AnnouncementPromptContent string `gorm:"column:announcement_prompt_content;type:text;comment:'公告解析提示词内容'" json:"announcement_prompt_content"`
	PositionPromptExecId    string `gorm:"column:position_prompt_exec_id;comment:'职位解析提示词执行ID'" json:"position_prompt_exec_id"`
	PositionPromptContent   string `gorm:"column:position_prompt_content;type:text;comment:'职位解析提示词内容'" json:"position_prompt_content"`
	CreatedAt               int64  `gorm:"column:created_at;NOT NULL;comment:'任务创建时间Unix'" json:"created_at"`
	UpdatedAt               int64  `gorm:"column:updated_at;NOT NULL;comment:'更新时间Unix'" json:"updated_at"`
}

// TableName 表名
func (t *TaskMonitor) TableName() string {
	return "task_monitor"
}

// TaskStatusLog 任务状态变更日志
type TaskStatusLog struct {
	Id            uint64 `gorm:"column:id;primary_key;AUTO_INCREMENT;NOT NULL" json:"id"`
	TaskId        string `gorm:"column:task_id;index;NOT NULL;comment:'任务ID'" json:"task_id"`
	OperationType string `gorm:"column:operation_type;NOT NULL;comment:'操作类型entry/announcement_parse/position_parse'" json:"operation_type"`
	Status        int8   `gorm:"column:status;NOT NULL;comment:'状态值'" json:"status"`
	Operator      string `gorm:"column:operator;NOT NULL;comment:'操作人'" json:"operator"`
	ErrorReason   string `gorm:"column:error_reason;type:text;comment:'错误原因'" json:"error_reason"`
	CreatedAt     int64  `gorm:"column:created_at;NOT NULL;comment:'操作时间Unix'" json:"created_at"`
}

// TableName 表名
func (t *TaskStatusLog) TableName() string {
	return "task_status_log"
}
