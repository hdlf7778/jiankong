package prompt

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	articleRequest "www.offcn.com/caiji/model/articles/request"
	"www.offcn.com/caiji/model/common/response"
	"www.offcn.com/caiji/model/db"
	"www.offcn.com/caiji/model/prompt"
	"www.offcn.com/caiji/model/prompt/request"
	"www.offcn.com/caiji/service/articles"
	"www.offcn.com/caiji/service/position_base"
	"www.offcn.com/caiji/utils"
)

type PromptApi struct {
}

const NoLimit = 100000

func (a *PromptApi) List(c *gin.Context) {

	var requestList request.List
	if err := c.ShouldBindJSON(&requestList); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	condition := map[string]interface{}{}
	page := requestList.Page
	pageSize := requestList.PageSize
	if requestList.Page <= 0 {
		page = 1
	}
	if requestList.PageSize <= 0 {
		pageSize = 10
	}
	//考试类型
	if requestList.ExamType > 0 {
		condition["exam_type"] = requestList.ExamType
	}
	//提示词类型
	if requestList.Type > 0 {
		condition["type"] = requestList.Type
	}
	//解析状态
	if requestList.PhaseStatus > 0 {
		condition["phase_status"] = requestList.PhaseStatus
	}
	//入库状态
	if requestList.DbStatus > 0 {
		condition["db_status"] = []uint32{requestList.DbStatus}
		if requestList.DbStatus == 2 {
			condition["db_status"] = []uint32{requestList.DbStatus, 3}
		}
	}
	condition["status"] = 0
	err, total, info := promptService.List(condition, page, pageSize)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	dealInfo := make([]prompt.PromptManagement, 0)
	if len(info) > 0 {
		for _, v := range info {
			tmpV := v
			if v.DbStatus == 3 {
				tmpV.DbStatus = 2
			}
			dealInfo = append(dealInfo, tmpV)
		}
	}

	response.OkWithDetailed(response.PageResult{
		List:     dealInfo,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, "获取成功!", c)

	return
}

func (a *PromptApi) ListDetail(c *gin.Context) {

	var requestList request.ListDetail
	if err := c.ShouldBindJSON(&requestList); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	condition := map[string]interface{}{
		"id": requestList.PromptId,
	}
	err, _, info := promptService.List(condition, 0, 0)

	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if len(info) == 0 {
		response.FailWithMessage("暂无数据", c)
		return
	}

	examType := info[0].Type
	promptNum := info[0].Num
	promptArticleStartTime, promptArticleEndTime, err := ParseDateJSON(info[0].Date)
	promptExamType := info[0].ExamType
	if err != nil {
		// 处理错误
		log.Printf("Error parsing date: %v", err)
	}
	re := make(map[string]interface{}, 0)
	switch examType {
	case 1:
		//todo 周毅老师逻辑，根据年份等数据库信息查询文章数据，返回文章列表。
		//注意返回数据结构为 list ，total  三个字段。
		re = a.handleArticleCase(info[0], requestList.Page, requestList.PageSize, int(promptNum), int(promptArticleStartTime), int(promptArticleEndTime), int(promptExamType))
	case 2:
		data, err := utils.GetPositionList(requestList)
		if err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
		re["total"] = data.Data["total"]
		re["list"] = data.Data["list"]

	}
	re["type"] = examType
	response.OkWithData(re, c)
	return
}

// ParseDateJSON 解析JSON格式的日期数据，返回开始和结束时间的时间戳
func ParseDateJSON(dateJSON []byte) (startTime, endTime int64, err error) {
	// 解析JSON数据
	var dateData []string
	if err := json.Unmarshal(dateJSON, &dateData); err != nil {
		return 0, 0, fmt.Errorf("failed to unmarshal date JSON: %v", err)
	}

	if len(dateData) == 0 {
		return 0, 0, errors.New("empty date data")
	}

	// 使用本地时区（中国时区 UTC+8）
	loc, _ := time.LoadLocation("Local")

	// 处理第一种格式 ["2025-03"]
	if len(dateData) == 1 && len(dateData[0]) == 7 && strings.Count(dateData[0], "-") == 1 {
		yearMonth := dateData[0]
		startStr := fmt.Sprintf("%s-01 00:00:00", yearMonth)
		endStr := fmt.Sprintf("%s-31 23:59:59", yearMonth)

		start, err := time.ParseInLocation("2006-01-02 15:04:05", startStr, loc)
		if err != nil {
			return 0, 0, fmt.Errorf("failed to parse start time: %v", err)
		}

		end, err := time.ParseInLocation("2006-01-02 15:04:05", endStr, loc)
		if err != nil {
			// 如果31日无效（如2月），尝试获取当月最后一天
			year := start.Year()
			month := start.Month()
			lastDay := time.Date(year, month+1, 0, 0, 0, 0, 0, loc).Day()
			endStr = fmt.Sprintf("%s-%02d 23:59:59", yearMonth, lastDay)
			end, err = time.ParseInLocation("2006-01-02 15:04:05", endStr, loc)
			if err != nil {
				return 0, 0, fmt.Errorf("failed to parse end time: %v", err)
			}
		}

		return start.Unix(), end.Unix(), nil
	}

	// 处理第二种格式 ["2025-03-24 00:00:00", "2025-03-31 23:59:59"]
	if len(dateData) == 2 {
		start, err := time.ParseInLocation("2006-01-02 15:04:05", dateData[0], loc)
		if err != nil {
			return 0, 0, fmt.Errorf("failed to parse start time: %v", err)
		}

		end, err := time.ParseInLocation("2006-01-02 15:04:05", dateData[1], loc)
		if err != nil {
			return 0, 0, fmt.Errorf("failed to parse end time: %v", err)
		}

		return start.Unix(), end.Unix(), nil
	}

	return 0, 0, errors.New("invalid date format")
}

func (a *PromptApi) Add(c *gin.Context) {
	var requestList request.Add
	if err := c.ShouldBindJSON(&requestList); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	promptData := make([]prompt.PromptManagement, 0)

	if len(requestList.Date) > 0 {
		dateJson, _ := json.Marshal(requestList.Date)
		promptDataTmp := prompt.PromptManagement{
			Content:  requestList.Content,
			Type:     requestList.Type,
			Date:     dateJson,
			ExamType: requestList.ExamType,
			Creator:  requestList.Username,
			Num:      requestList.Num,
		}
		promptData = append(promptData, promptDataTmp)

	}

	err := promptService.Insert(promptData)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
	return
}

func (a *PromptApi) Edit(c *gin.Context) {
	var requestList request.Edit
	if err := c.ShouldBindJSON(&requestList); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	condition := map[string]interface{}{
		"id": requestList.Id,
	}
	updateData := make(map[string]interface{}, 0)
	if len(requestList.Content) > 0 {
		updateData["content"] = requestList.Content
	}
	if requestList.ExamType > 0 {
		updateData["exam_type"] = requestList.ExamType
	}

	err := promptService.Update(condition, updateData)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
	return

}

func (a *PromptApi) Delete(c *gin.Context) {
	var requestList request.Edit
	if err := c.ShouldBindJSON(&requestList); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	condition := map[string]interface{}{
		"id": requestList.Id,
	}
	updateData := map[string]interface{}{
		"status": 1,
	}
	err := promptService.Update(condition, updateData)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
	return
}

func (a *PromptApi) ToGraph(c *gin.Context) {
	var requestList request.Edit
	if err := c.ShouldBindJSON(&requestList); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	condition := map[string]interface{}{
		"id":        requestList.Id,
		"db_status": 1, //只能对未入库的数据进行，入库操作。
	}
	err, _, info := promptService.List(condition, 0, 0)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if len(info) == 0 {
		response.FailWithMessage("暂无数据", c)
		return
	}
	updateData := map[string]interface{}{
		"db_status": 2,
	}
	examType := info[0].Type
	switch examType {
	case 1:
		updateData = map[string]interface{}{
			"db_status": 4,
		}
	case 2:
		updateData = map[string]interface{}{
			"db_status": 2,
		}
	}
	err = promptService.Update(condition, updateData)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
	return
}

func (a *PromptApi) Exec(c *gin.Context) {
	var requestList request.Exec
	if err := c.ShouldBindJSON(&requestList); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	promptData := prompt.PromptExeRecord{
		PromptId: requestList.Id,
		Mouth:    requestList.Mouth,
		Year:     requestList.Year,
	}
	promptExecDataSlice := make([]prompt.PromptExeRecord, 0)
	err := promptService.InsertExec(append(promptExecDataSlice, promptData))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
	return
}

func (a *PromptApi) handleArticleCase(info prompt.PromptManagement, page, pageSize, promptNum, promptArticleStartTime, promptArticleEndTime, promptExamType int) map[string]interface{} {
	re := make(map[string]interface{}, 0)

	var requestArticle articleRequest.ArticleList
	requestArticle.TypeId = int(info.ExamType)

	// 解析 Date 字段
	var dateArray []string
	if err := json.Unmarshal(info.Date, &dateArray); err != nil {
		log.Println("解析 Date 字段失败:", err)
	} else if len(dateArray) > 0 {
		// 提取第一个日期字符串
		dateStr := dateArray[0]

		// 尝试第一种格式 "YYYY-MM"
		parts := strings.Split(dateStr, "-")
		if len(parts) == 2 {
			// 检查是否确实是"YYYY-MM"格式（没有时间部分）
			if len(parts[1]) <= 2 && !strings.Contains(dateStr, " ") {
				requestArticle.Year = parts[0]
				requestArticle.Month = parts[1]
			}
		}

		// 尝试第二种格式 "YYYY-MM-DD HH:MM:SS"
		if strings.Contains(dateStr, " ") {
			dateTimeParts := strings.Split(dateStr, " ")
			if len(dateTimeParts) >= 1 {
				dateParts := strings.Split(dateTimeParts[0], "-")
				if len(dateParts) >= 2 {
					requestArticle.Year = dateParts[0]
					requestArticle.Month = dateParts[1]
				} else {
					log.Println("日期格式不正确:", dateStr)
				}
			}
		} else {
			log.Println("无法识别的日期格式:", dateStr)
		}
	} else {
		log.Println("Date 字段为空")
	}

	articleService := new(articles.ArticleService)
	requestArticle.AnalysisStatus = 2
	requestArticle.GGType = -1
	requestArticle.OrderKey = "id"
	requestArticle.Page = page
	requestArticle.PageSize = pageSize
	if promptArticleStartTime > 0 && promptArticleEndTime > 0 {
		requestArticle.StartTime = promptArticleStartTime
		requestArticle.EndTime = promptArticleEndTime
	}
	if promptExamType > 0 {
		requestArticle.TypeId = promptExamType
	}
	articleList, articleTotal, articleErr := articleService.GetList(requestArticle)
	if articleErr == nil {
		// 遍历 articleList，为每个对象添加 originalAnalysisContent 字段
		for i := range articleList {
			article := &articleList[i]
			content, err := articleService.GetArticleContent(article.Id, requestArticle.Year, requestArticle.Month)
			if err != nil {
				log.Printf("获取文章内容失败: %v", err)
				continue
			}

			// 格式化日期
			formattedDate := time.Unix(int64(article.Inputtime), 0).Format("2006-01-02")

			// 移除 HTML 标签
			re := regexp.MustCompile("<[^>]*>")
			cleanContent := re.ReplaceAllString(content.Content, "")

			// 生成 originalAnalysisContent 字段
			articleList[i].OriginalAnalysisContent = fmt.Sprintf("%s\n%s      发布时间：%s\n%s", article.Title, article.Url, formattedDate, cleanContent)
			articleList[i].AnnouncementId, _ = generateAnnouncementID(requestArticle.Year, requestArticle.Month, article.Id)
			// 处理 AnalysisContent (db.JSON 类型)
			var analysisContent map[string]interface{}
			if len(article.AnalysisContent) > 0 {
				if err := json.Unmarshal(article.AnalysisContent, &analysisContent); err != nil {
					log.Printf("解析AnalysisContent失败: %v", err)
					analysisContent = make(map[string]interface{})
				}
			} else {
				analysisContent = make(map[string]interface{})
			}

			// 格式化分析内容
			if err := formatAnalysisContent(analysisContent); err != nil {
				log.Printf("格式化AnalysisContent失败: %v", err)
			}

			// 将格式化后的内容重新序列化为 db.JSON
			formattedContent, err := json.Marshal(analysisContent)
			if err != nil {
				log.Printf("序列化AnalysisContent失败: %v", err)
				continue
			}
			articleList[i].AnalysisContent = db.JSON(formattedContent)
		}
		re["list"] = articleList
		re["total"] = a.adjustArticleTotal(promptNum, int(articleTotal))
	}

	return re
}

// adjustArticleTotal 根据promptNum调整articleTotal的值
func (a *PromptApi) adjustArticleTotal(promptNum, originalTotal int) int {
	switch promptNum {
	case 1:
		return 10
	case 2:
		return 100
	case 0, 3:
		return originalTotal
	default:
		return originalTotal
	}
}

func formatAnalysisContent(data map[string]interface{}) error {
	if data == nil {
		return fmt.Errorf("expected a map for data")
	}

	template := getFormatAnalysisContentTemplate()

	positionInfo, ok := data["positionInformation"].(map[string]interface{})
	if !ok {
		positionInfo = make(map[string]interface{})
		data["positionInformation"] = positionInfo
	}

	// 只有当 recruitment_methods_deal 不存在时，才进行处理
	if _, exists := positionInfo["recruitment_methods_deal"]; !exists {
		recruitmentMethods := ""
		if rm, exists := positionInfo["recruitment_methods"]; exists {
			recruitmentMethods = fmt.Sprintf("%v", rm)
		}

		recruitmentMethodMap := getRecruitmentMethodMap()
		if id, exists := recruitmentMethodMap[recruitmentMethods]; exists {
			positionInfo["recruitment_methods_deal"] = id
		} else {
			positionInfo["recruitment_methods_deal"] = NoLimit
		}
	}

	ensureTemplateFields(data, template)

	return nil
}

func getFormatAnalysisContentTemplate() map[string]interface{} {
	return map[string]interface{}{
		"examtime": map[string]interface{}{
			"examtime_spec":   "",
			"examtime_Public": "",
		},
		"Announcemen": map[string]interface{}{
			"url":         "",
			"title":       "",
			"Examyear":    "",
			"releasedate": "",
		},
		"Examination": map[string]interface{}{
			"examscore_time":                     "",
			"paymentTime_end":                    "",
			"reviewTime_time":                    "",
			"ticketTime_time":                    "",
			"paymentTime_time":                   "",
			"paymentTime_start":                  "",
			"applicationWebsite":                 "",
			"applicationTime_end":                "",
			"applicationTime_time":               "",
			"applicationTime_start":              "",
			"examscorecalculation_name":          "",
			"comprehensivescorecalculation_name": "",
		},
		"Writtensubject": map[string]interface{}{
			"Writtensubject_LanguageTest":        "",
			"Writtensubject_Publicsubject":       "",
			"Writtensubject_Professionalsubject": "",
		},
		"Positionrequirement": map[string]interface{}{
			"workExperience": "",
		},
		"Restrictionsapplication": map[string]interface{}{
			"Restrictionsapplication_name": []interface{}{},
		},
		"positionInformation": map[string]interface{}{
			"recruitment_methods":      "不限",
			"recruitment_methods_deal": NoLimit,
		},
	}
}

func getRecruitmentMethodMap() map[string]int {
	return map[string]int{
		"社招": 1,
		"校招": 2,
		"不限": NoLimit,
	}
}

func ensureTemplateFields(b map[string]interface{}, template map[string]interface{}) {
	for key, templateValue := range template {
		if subTemplate, isMap := templateValue.(map[string]interface{}); isMap {
			// Handle nested maps
			if _, exists := b[key]; !exists {
				b[key] = make(map[string]interface{})
			}

			if subB, ok := b[key].(map[string]interface{}); ok {
				ensureTemplateFields(subB, subTemplate)
			}
		} else {
			// Handle simple values
			if _, exists := b[key]; !exists {
				b[key] = templateValue
			}
		}
	}
}

func (a *PromptApi) UpdateAIGC(c *gin.Context) {

	var requestUpdateAIGCReq request.UpdateAIGCReq
	if err := c.ShouldBindJSON(&requestUpdateAIGCReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	condition := map[string]interface{}{
		"id": requestUpdateAIGCReq.PromptId,
	}
	err, _, info := promptService.List(condition, 0, 0)

	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if len(info) == 0 {
		response.FailWithMessage("暂无数据", c)
		return
	}

	promptType := info[0].Type
	re := make(map[string]interface{}, 0)
	switch promptType {
	case 1:
		//todo 修改文章解析内容
		//注意返回数据结构为 list ，total  三个字段。
		isSuccess, err := a.updateArticleAnalysisContent(info[0], requestUpdateAIGCReq.ArticleId, requestUpdateAIGCReq.AnalysisContent)
		if err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
		re["isSuccess"] = isSuccess
	case 2:
		//todo 修改职位解析内容
		// 修改职位解析内容
		isSuccess, err := a.updatePositionPhaseData(info[0], requestUpdateAIGCReq.PositionBaseDetailId, requestUpdateAIGCReq.AnalysisContent)
		if err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
		re["isSuccess"] = isSuccess
	}
	response.OkWithData(re, c)
	return
}

func (a *PromptApi) updateArticleAnalysisContent(info prompt.PromptManagement, articleId int, analysisContent string) (isSuccess bool, err error) {
	year := ""
	month := ""
	// 解析 Date 字段
	var dateArray []string
	if err := json.Unmarshal(info.Date, &dateArray); err != nil {
		log.Println("解析 Date 字段失败:", err)
	} else if len(dateArray) > 0 {
		// 提取第一个日期字符串
		dateStr := dateArray[0]
		parts := strings.Split(dateStr, "-")
		if len(parts) == 2 {
			year = parts[0]
			month = parts[1]
		} else {
			log.Println("日期格式不正确:", dateStr)
		}
	} else {
		log.Println("Date 字段为空")
	}

	articleService := new(articles.ArticleService)
	// 直接将 analysisContent 作为 JSON 字符串传递，不需要再次序列化
	err = articleService.UpdateAnalysisContent(articleId, db.JSON(analysisContent), year, month)
	if err != nil {
		return false, err
	}
	return true, nil
}

// 修改职位解析内容
func (a *PromptApi) updatePositionPhaseData(info prompt.PromptManagement, positionBaseDetailId int, analysisContent string) (isSuccess bool, err error) {
	phaseService := new(position_base.PositionBaseDetailPhaseService)
	err = phaseService.UpdatePhaseDataById(uint32(positionBaseDetailId), analysisContent)
	if err != nil {
		return false, err
	}
	return true, nil
}

// 生成反向 ID 函数
func generateAnnouncementID(year string, month string, id int) (int, error) {
	// 处理年份（取后两位）
	twoDigitYear := ""
	if len(year) == 4 {
		twoDigitYear = year[2:] // 取后两位
	} else if len(year) == 2 {
		twoDigitYear = year // 直接使用
	} else {
		return 0, fmt.Errorf("invalid year format: %s", year)
	}

	// 处理月份（确保两位数）
	twoDigitMonth := ""
	if len(month) == 1 {
		twoDigitMonth = fmt.Sprintf("0%s", month) // 补零
	} else if len(month) == 2 {
		twoDigitMonth = month // 直接使用
	} else {
		return 0, fmt.Errorf("invalid month format: %s", month)
	}

	// 处理 ID（确保至少 5 位数，不足补零）
	formattedID := fmt.Sprintf("%05d", id)

	// 组合成完整 ID 字符串
	idStr := fmt.Sprintf("%s%s%s", twoDigitYear, twoDigitMonth, formattedID)

	// 将字符串转换为整数
	result, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, fmt.Errorf("failed to convert ID to int: %v", err)
	}

	return result, nil
}
