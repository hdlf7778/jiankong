package response

import "www.offcn.com/caiji/model/taskmonitor"

// StatsResponse 统计响应
type StatsResponse struct {
	TotalCount        int64 `json:"total_count"`
	EntrySuccessCount int64 `json:"entry_success_count"`
	EntryFailCount    int64 `json:"entry_fail_count"`
	ParseSuccessCount int64 `json:"parse_success_count"`
	ParseFailCount    int64 `json:"parse_fail_count"`
}

// DetailResponse 任务详情响应
type DetailResponse struct {
	taskmonitor.TaskMonitor
	ExamTypeName string                   `json:"exam_type_name"`
	Logs         []taskmonitor.TaskStatusLog `json:"logs"`
}
