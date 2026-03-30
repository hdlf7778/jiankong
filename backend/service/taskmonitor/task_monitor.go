package taskmonitor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/taskmonitor"
	"www.offcn.com/caiji/model/taskmonitor/request"
	"www.offcn.com/caiji/model/taskmonitor/response"
)

type TaskMonitorService struct{}

// List 获取任务列表
func (s *TaskMonitorService) List(req request.ListRequest) (list []response.ListItem, total int64, err error) {
	req.SetDefaults()
	list = make([]response.ListItem, 0)

	// 构建 WHERE 条件（Count 和 Find 共用）
	countDb := global.GVA_DB.Model(&taskmonitor.TaskMonitor{})

	if req.ArticleId > 0 {
		countDb = countDb.Where("article_id = ?", req.ArticleId)
	}
	if req.ArticleTitle != "" {
		countDb = countDb.Where("article_title LIKE ?", "%"+req.ArticleTitle+"%")
	}
	if req.EntryStatus != nil {
		countDb = countDb.Where("entry_status = ?", *req.EntryStatus)
	}
	if req.AnnouncementParseStatus != nil {
		countDb = countDb.Where("announcement_parse_status = ?", *req.AnnouncementParseStatus)
	}
	if req.PositionParseStatus != nil {
		countDb = countDb.Where("position_parse_status = ?", *req.PositionParseStatus)
	}
	if req.Operator != "" {
		countDb = countDb.Where("operator LIKE ?", "%"+req.Operator+"%")
	}
	if req.ExamType > 0 {
		countDb = countDb.Where("exam_type = ?", req.ExamType)
	}
	if req.PublishStartTime > 0 {
		countDb = countDb.Where("publish_time >= ?", req.PublishStartTime)
	}
	if req.PublishEndTime > 0 {
		countDb = countDb.Where("publish_time <= ?", req.PublishEndTime)
	}
	if req.CreateStartTime > 0 {
		countDb = countDb.Where("created_at >= ?", req.CreateStartTime)
	}
	if req.CreateEndTime > 0 {
		countDb = countDb.Where("created_at <= ?", req.CreateEndTime)
	}

	// Count 不带 JOIN，避免 GORM 嵌套子查询问题
	err = countDb.Count(&total).Error
	if err != nil {
		return
	}
	if total == 0 {
		return
	}

	// Find 带 JOIN 获取考试类型名称
	offset := (req.Page - 1) * req.PageSize
	findDb := global.GVA_DB.Table("task_monitor").
		Select("task_monitor.*, IFNULL(type_job.name, '') as exam_type_name").
		Joins("LEFT JOIN type_job ON task_monitor.exam_type = type_job.id")

	// 复制相同的 WHERE 条件
	if req.ArticleId > 0 {
		findDb = findDb.Where("task_monitor.article_id = ?", req.ArticleId)
	}
	if req.ArticleTitle != "" {
		findDb = findDb.Where("task_monitor.article_title LIKE ?", "%"+req.ArticleTitle+"%")
	}
	if req.EntryStatus != nil {
		findDb = findDb.Where("task_monitor.entry_status = ?", *req.EntryStatus)
	}
	if req.AnnouncementParseStatus != nil {
		findDb = findDb.Where("task_monitor.announcement_parse_status = ?", *req.AnnouncementParseStatus)
	}
	if req.PositionParseStatus != nil {
		findDb = findDb.Where("task_monitor.position_parse_status = ?", *req.PositionParseStatus)
	}
	if req.Operator != "" {
		findDb = findDb.Where("task_monitor.operator LIKE ?", "%"+req.Operator+"%")
	}
	if req.ExamType > 0 {
		findDb = findDb.Where("task_monitor.exam_type = ?", req.ExamType)
	}
	if req.PublishStartTime > 0 {
		findDb = findDb.Where("task_monitor.publish_time >= ?", req.PublishStartTime)
	}
	if req.PublishEndTime > 0 {
		findDb = findDb.Where("task_monitor.publish_time <= ?", req.PublishEndTime)
	}
	if req.CreateStartTime > 0 {
		findDb = findDb.Where("task_monitor.created_at >= ?", req.CreateStartTime)
	}
	if req.CreateEndTime > 0 {
		findDb = findDb.Where("task_monitor.created_at <= ?", req.CreateEndTime)
	}

	err = findDb.Order("task_monitor.created_at DESC").Offset(offset).Limit(req.PageSize).Find(&list).Error
	return
}

// GetDetail 获取任务详情
func (s *TaskMonitorService) GetDetail(taskId string) (detail response.DetailResponse, err error) {
	var task taskmonitor.TaskMonitor
	err = global.GVA_DB.Where("task_id = ?", taskId).First(&task).Error
	if err != nil {
		return
	}
	detail.TaskMonitor = task

	// LEFT JOIN type_job 获取考试类型名称
	var examTypeName string
	global.GVA_DB.Raw("SELECT name FROM type_job WHERE id = ?", task.ExamType).Scan(&examTypeName)
	detail.ExamTypeName = examTypeName

	// 查询状态变更日志
	var logs []taskmonitor.TaskStatusLog
	err = global.GVA_DB.Where("task_id = ?", taskId).Order("created_at ASC").Find(&logs).Error
	if err != nil {
		return
	}
	detail.Logs = logs
	return
}

// GetStats 获取今日统计
func (s *TaskMonitorService) GetStats() (stats response.StatsResponse, err error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()
	tomorrowStart := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location()).Unix()

	db := global.GVA_DB.Model(&taskmonitor.TaskMonitor{}).
		Where("created_at >= ? AND created_at < ?", todayStart, tomorrowStart)

	err = db.Count(&stats.TotalCount).Error
	if err != nil {
		return
	}

	err = global.GVA_DB.Model(&taskmonitor.TaskMonitor{}).
		Where("created_at >= ? AND created_at < ? AND entry_status = ?", todayStart, tomorrowStart, 2).
		Count(&stats.EntrySuccessCount).Error
	if err != nil {
		return
	}

	err = global.GVA_DB.Model(&taskmonitor.TaskMonitor{}).
		Where("created_at >= ? AND created_at < ? AND entry_status = ?", todayStart, tomorrowStart, 3).
		Count(&stats.EntryFailCount).Error
	if err != nil {
		return
	}

	err = global.GVA_DB.Model(&taskmonitor.TaskMonitor{}).
		Where("created_at >= ? AND created_at < ? AND announcement_parse_status = ? AND position_parse_status = ?", todayStart, tomorrowStart, 2, 2).
		Count(&stats.ParseSuccessCount).Error
	if err != nil {
		return
	}

	err = global.GVA_DB.Model(&taskmonitor.TaskMonitor{}).
		Where("created_at >= ? AND created_at < ? AND (announcement_parse_status = ? OR position_parse_status = ?)", todayStart, tomorrowStart, 3, 3).
		Count(&stats.ParseFailCount).Error
	return
}

// Reparse 重新解析
func (s *TaskMonitorService) Reparse(req request.ReparseRequest, operator string) error {
	var task taskmonitor.TaskMonitor
	if err := global.GVA_DB.Where("task_id = ?", req.TaskId).First(&task).Error; err != nil {
		return fmt.Errorf("任务不存在: %w", err)
	}

	if task.EntryStatus != 2 {
		return fmt.Errorf("录入未成功，无法重新解析")
	}

	now := time.Now().Unix()
	updates := map[string]interface{}{
		"operator":   operator,
		"updated_at": now,
	}

	var operationType string
	switch req.Type {
	case "announcement":
		operationType = "announcement_parse"
		updates["announcement_parse_status"] = 1
		if req.PromptContent != "" {
			updates["announcement_prompt_content"] = req.PromptContent
		}
	case "position":
		operationType = "position_parse"
		updates["position_parse_status"] = 1
		if req.PromptContent != "" {
			updates["position_prompt_content"] = req.PromptContent
		}
	default:
		return fmt.Errorf("无效的解析类型: %s", req.Type)
	}

	if err := global.GVA_DB.Model(&taskmonitor.TaskMonitor{}).Where("task_id = ?", req.TaskId).Updates(updates).Error; err != nil {
		return fmt.Errorf("更新任务状态失败: %w", err)
	}

	// 创建状态变更日志
	log := taskmonitor.TaskStatusLog{
		TaskId:        req.TaskId,
		OperationType: operationType,
		Status:        1,
		Operator:      operator,
		CreatedAt:     now,
	}
	if err := global.GVA_DB.Create(&log).Error; err != nil {
		global.GVA_LOG.Error("创建状态日志失败", zap.Error(err))
	}

	// 异步调用ERP重新解析
	go func() {
		if err := s.callERPReparse(req.TaskId, req.Type, req.PromptContent); err != nil {
			global.GVA_LOG.Error("调用ERP重新解析失败", zap.String("taskId", req.TaskId), zap.Error(err))
		}
	}()

	return nil
}

// BatchReparse 批量重新解析
func (s *TaskMonitorService) BatchReparse(req request.BatchReparseRequest, operator string) error {
	var tasks []taskmonitor.TaskMonitor
	if err := global.GVA_DB.Where("task_id IN ? AND entry_status = ?", req.TaskIds, 2).Find(&tasks).Error; err != nil {
		return fmt.Errorf("查询任务失败: %w", err)
	}

	if len(tasks) == 0 {
		return fmt.Errorf("没有符合条件的任务")
	}

	now := time.Now().Unix()

	var operationType string
	updates := map[string]interface{}{
		"operator":   operator,
		"updated_at": now,
	}
	switch req.Type {
	case "announcement":
		operationType = "announcement_parse"
		updates["announcement_parse_status"] = 1
	case "position":
		operationType = "position_parse"
		updates["position_parse_status"] = 1
	default:
		return fmt.Errorf("无效的解析类型: %s", req.Type)
	}

	for _, task := range tasks {
		if err := global.GVA_DB.Model(&taskmonitor.TaskMonitor{}).Where("task_id = ?", task.TaskId).Updates(updates).Error; err != nil {
			global.GVA_LOG.Error("批量更新任务状态失败", zap.String("taskId", task.TaskId), zap.Error(err))
			continue
		}

		log := taskmonitor.TaskStatusLog{
			TaskId:        task.TaskId,
			OperationType: operationType,
			Status:        1,
			Operator:      operator,
			CreatedAt:     now,
		}
		if err := global.GVA_DB.Create(&log).Error; err != nil {
			global.GVA_LOG.Error("创建状态日志失败", zap.String("taskId", task.TaskId), zap.Error(err))
		}

		go func(taskId string) {
			if err := s.callERPReparse(taskId, req.Type, ""); err != nil {
				global.GVA_LOG.Error("调用ERP重新解析失败", zap.String("taskId", taskId), zap.Error(err))
			}
		}(task.TaskId)
	}

	return nil
}

// GenerateTaskId 生成任务ID
func (s *TaskMonitorService) GenerateTaskId() (string, error) {
	today := time.Now().Format("20060102")
	prefix := "T" + today

	var count int64
	if err := global.GVA_DB.Model(&taskmonitor.TaskMonitor{}).Where("task_id LIKE ?", prefix+"%").Count(&count).Error; err != nil {
		return "", fmt.Errorf("查询任务数量失败: %w", err)
	}

	taskId := fmt.Sprintf("%s%03d", prefix, count+1)
	return taskId, nil
}

// CreateTask 创建任务
func (s *TaskMonitorService) CreateTask(task taskmonitor.TaskMonitor) error {
	taskId, err := s.GenerateTaskId()
	if err != nil {
		return fmt.Errorf("生成任务ID失败: %w", err)
	}
	task.TaskId = taskId

	now := time.Now().Unix()
	task.CreatedAt = now
	task.UpdatedAt = now

	return global.GVA_DB.Create(&task).Error
}

// UpdateTaskStatus 更新任务状态
func (s *TaskMonitorService) UpdateTaskStatus(taskId string, field string, status int8, errorContent string, operator string) error {
	now := time.Now().Unix()

	updates := map[string]interface{}{
		field:        status,
		"operator":   operator,
		"updated_at": now,
	}

	// 根据字段设置对应的错误内容字段
	switch field {
	case "entry_status":
		updates["entry_error"] = errorContent
	case "announcement_parse_status":
		updates["announcement_parse_error"] = errorContent
	case "position_parse_status":
		updates["position_parse_error"] = errorContent
	}

	if err := global.GVA_DB.Model(&taskmonitor.TaskMonitor{}).Where("task_id = ?", taskId).Updates(updates).Error; err != nil {
		return fmt.Errorf("更新任务状态失败: %w", err)
	}

	// 确定操作类型
	var operationType string
	switch field {
	case "entry_status":
		operationType = "entry"
	case "announcement_parse_status":
		operationType = "announcement_parse"
	case "position_parse_status":
		operationType = "position_parse"
	default:
		operationType = field
	}

	log := taskmonitor.TaskStatusLog{
		TaskId:        taskId,
		OperationType: operationType,
		Status:        status,
		Operator:      operator,
		ErrorReason:   errorContent,
		CreatedAt:     now,
	}
	return global.GVA_DB.Create(&log).Error
}

// callERPReparse 调用ERP重新解析接口
func (s *TaskMonitorService) callERPReparse(taskId string, parseType string, promptContent string) error {
	domain := global.GVA_CONFIG.Erp.GetErpRequestConfig()
	erpURL := domain + "/api/reparse"

	reqBody := map[string]interface{}{
		"task_id":    taskId,
		"parse_type": parseType,
	}
	if promptContent != "" {
		reqBody["prompt_content"] = promptContent
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("序列化请求参数失败: %w", err)
	}

	req, err := http.NewRequest("POST", erpURL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return fmt.Errorf("创建HTTP请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("调用ERP接口失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ERP接口返回异常状态码: %d", resp.StatusCode)
	}

	global.GVA_LOG.Info("调用ERP重新解析成功", zap.String("taskId", taskId), zap.String("parseType", parseType))
	return nil
}
