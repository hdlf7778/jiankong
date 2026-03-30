package articles

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"www.offcn.com/caiji/model/db"
	"www.offcn.com/caiji/utils"

	"gorm.io/gorm"
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/articles"
	"www.offcn.com/caiji/model/articles/request"
)

type ArticleService struct{}

// ArticleCount 统计文章发布数量
func (a *ArticleService) ArticleCount(params request.ArticleCount) (count []articles.ArticleCount, err error) {
	db := global.GVA_DB.Table(articles.Article{}.GetTableName(params.Year, params.Month)).Select("username,ggtype,count(distinct(allccid)) as total").Where("status = 1")
	if params.StartTime > 0 {
		db.Where("inputtime >= ?", params.StartTime)
	}
	if params.EndTime > 0 {
		db.Where("inputtime <= ?", params.EndTime)
	}
	if err = db.Where("allccid > 0").Group("username,ggtype").Having("count(*) > 0").Find(&count).Error; err != nil {
		return
	}

	// 手动发布的统计不需要按采集ID去重
	var countByAdd []articles.ArticleCount
	db2 := global.GVA_DB.Table(articles.Article{}.GetTableName(params.Year, params.Month)).Select("username,ggtype,count(*) as total").Where("status = 1")
	if params.StartTime > 0 {
		db2.Where("inputtime >= ?", params.StartTime)
	}
	if params.EndTime > 0 {
		db2.Where("inputtime <= ?", params.EndTime)
	}
	err = db2.Where("allccid = 0").Group("username,ggtype").Having("count(*) > 0").Find(&countByAdd).Error
	if len(countByAdd) > 0 {
		for kc, v := range count {
			for k, val := range countByAdd {
				if v.Username == val.Username && v.Ggtype == val.Ggtype {
					v.Total += val.Total
					count[kc] = v
					countByAdd = append(countByAdd[:k], countByAdd[k+1:]...)
				}
			}
		}
		if len(countByAdd) > 0 {
			count = append(count, countByAdd...)
		}
	}
	return
}

// DeleteArticles 批量删除文章包括主表和副表
func (a *ArticleService) DeleteArticles(id []int, year, month string) error {
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(articles.Article{}.GetTableName(year, month)).Delete(&articles.Article{}, id).Error; err != nil {
			return err
		}
		if err := tx.Table(articles.Content{}.GetTableName(year, month)).Delete(&articles.Content{}, id).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

// GetArticleData 获取文章主表内容
func (a *ArticleService) GetArticleData(id, allccid int, year, month string) (info articles.Article, err error) {
	//err = global.GVA_DB.Table(articles.Article{}.GetTableName(year, month)).First(&info, id).Error
	query := global.GVA_DB.Table(articles.Article{}.GetTableName(year, month))
	// 动态添加查询条件，只有当值不为0时才添加对应的查询条件
	if id != 0 {
		query = query.Where("id = ?", id)
	}
	if allccid != 0 {
		query = query.Where("allccid = ?", allccid)
	}
	// 执行查询
	err = query.First(&info).Error
	return
}

// GetArticleContent 获取文章内容
func (a *ArticleService) GetArticleContent(id int, year, month string) (info articles.Content, err error) {
	err = global.GVA_DB.Table(articles.Content{}.GetTableName(year, month)).Where("id = ?", id).First(&info).Error
	return
}

// GetArticleContent 获取文章内容
func (a *ArticleService) GetArticleContentCommon(condition map[string]interface{}, year, month string) (info []articles.Content, err error) {
	if len(condition) == 0 {
		return
	}
	//yearStr,mouthStr := strconv.Itoa(year),strconv.Itoa(month)
	err = global.GVA_DB.Table(articles.Content{}.GetTableName(year, month)).Where(condition).Find(&info).Error
	return
}

// GetList 获取文章列表
func (a *ArticleService) GetList(info request.ArticleList) (list []articles.ArticleList, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	orderKey := info.OrderKey
	order := info.Desc

	if order {
		orderKey += " DESC"
	} else {
		orderKey += " ASC"
	}
	list = make([]articles.ArticleList, 0)
	if info.Year == "1970" {
		return
	}
	db := global.GVA_DB.Table(articles.Article{}.GetTableName(info.Year, info.Month))

	if len(info.Title) > 0 {
		db.Where("title like ?", "%"+info.Title+"%")
	}
	if info.StartTime > 0 {
		db.Where("inputtime >= ?", info.StartTime)
	}
	if info.EndTime > 0 {
		db.Where("inputtime <= ?", info.EndTime)
	}
	if info.GGType > 0 {
		db.Where("ggtype = ?", info.GGType)
	} else if info.GGType == -1 { // 假设 -1 表示 ggtype 不等于 1
		db = db.Where("ggtype <> ?", 1)
	}
	if len(info.Username) > 0 {
		db.Where("username like ?", info.Username+"%")
	}
	if info.ChildType > 0 {
		db.Where("child_type = ?", info.ChildType)
	} else if info.ParentType > 0 {
		db.Where("parent_type = ?", info.ParentType)
	} else if info.CatId > 0 {
		db.Where("catid = ?", info.CatId)
	} else if info.TypeId > 0 {
		db.Where("typeid = ?", info.TypeId)
	}
	if info.County > 0 {
		db.Where("county = ?", info.County)
	} else if info.CityId > 0 {
		db.Where("cityid = ?", info.CityId)
	} else if info.AreaId > 0 {
		db.Where("areaid = ?", info.AreaId)
	}

	// 添加 AttachmentTypes 的过滤条件
	if len(info.AttachmentTypes) > 0 {
		var conditions []string
		var args []interface{} // 用来存储所有的参数

		for _, attachmentType := range info.AttachmentTypes {
			conditions = append(conditions, "JSON_CONTAINS(attachment_type, ?)")
			args = append(args, fmt.Sprintf(`"%s"`, attachmentType)) // 这里格式化成 JSON 字符串
		}

		if len(conditions) > 0 {
			db = db.Where(strings.Join(conditions, " OR "), args...)
		}
	}
	//allccid查询条件
	if info.Allccid != "" {
		allCcid, _ := strconv.Atoi(info.Allccid)
		db = db.Where("allccid = ?", allCcid)
	}
	if info.Id > 0 {
		db = db.Where("id = ?", info.Id)
	}
	//解析状态
	if info.AnalysisStatus >= 0 {
		db = db.Where("analysis_status = ?", info.AnalysisStatus)
	}
	if info.AnalysisStatus == -1 {
		db = db.Where("analysis_status in (?)", []int{0, 1, 2, 3})
	}
	// 附件筛选：1-有附件 2-无附件
	if info.HasAttachment == 1 {
		db = db.Where("attachment_url IS NOT NULL AND JSON_LENGTH(attachment_url) > 0")
	} else if info.HasAttachment == 2 {
		db = db.Where("attachment_url IS NULL OR JSON_LENGTH(attachment_url) = 0")
	}

	err = db.Count(&total).Error
	if err != nil {
		return
	}
	err = db.Order(orderKey).Limit(limit).Offset(offset).Find(&list).Error
	if err != nil {
		return
	}
	for i := range list {
		if len(list[i].AttachmentUrl) > 2 {
			list[i].HasAttachment = true
		}
	}
	return
}

// Edit 修改文章主表
func (a *ArticleService) Edit(article *articles.Article, year, month string) error {
	err := global.GVA_DB.Table(articles.Article{}.GetTableName(year, month)).Save(article).Error
	return err
}

// EditContent 修改副表
func (a *ArticleService) EditContent(articleData *articles.Content, year, month string) error {
	err := global.GVA_DB.Table(articles.Content{}.GetTableName(year, month)).Where("id = ?", articleData.Id).Updates(articleData).Error
	return err
}

func (a *ArticleService) Publish(article *articles.Article, requestArticle request.Article) error {
	suffix := time.Now().Format("2006_01")

	if requestArticle.TableYear != "" && requestArticle.TableMonth != "" {
		suffix = requestArticle.TableYear + "_" + requestArticle.TableMonth
	}

	tableName := "coll_news_" + suffix

	db := global.GVA_DB.Table(tableName)
	if !db.Migrator().HasTable(&articles.Article{}) {
		err := db.AutoMigrate(&articles.Article{})
		if err != nil {
			return err
		}
	}
	err := db.Save(article).Error
	return err
}

func (a *ArticleService) SaveContent(articleData *articles.Content, requestArticle request.Article) error {
	suffix := time.Now().Format("2006_01")

	if requestArticle.TableYear != "" && requestArticle.TableMonth != "" {
		suffix = requestArticle.TableYear + "_" + requestArticle.TableMonth
	}

	tableName := "coll_news_data_" + suffix
	db := global.GVA_DB.Table(tableName)
	if !db.Migrator().HasTable(&articles.Content{}) {
		err := db.AutoMigrate(&articles.Content{})
		if err != nil {
			return err
		}
	}
	err := db.Save(articleData).Error
	return err
}

func (a *ArticleService) GetOssUploadToken() (info *utils.UploadToken, err error) {
	info, err = utils.GetOssUploadToken()
	return
}

func (a *ArticleService) DownloadAttachments(ctx context.Context, articlesList []articles.ArticleList, yearMonth string) error {
	mainDir := filepath.Join(".", yearMonth)
	os.MkdirAll(mainDir, os.ModePerm)

	// 创建一个信号量，限制并发数为10
	sem := make(chan struct{}, 10)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var hasError bool

	for _, article := range articlesList {
		if len(article.AttachmentUrl) == 0 {
			continue
		}
		wg.Add(1)
		go func(article articles.ArticleList) {
			defer wg.Done()

			// 获取信号量槽位
			sem <- struct{}{}
			defer func() { <-sem }()

			select {
			case <-ctx.Done():
				fmt.Printf("Download task for article ID %d cancelled\n", article.Id)
				return
			default:
			}

			var hasError atomic.Value // 初始化为 false
			hasError.Store(false)
			var attachments []articles.ArticleAttachment
			if err := json.Unmarshal([]byte(article.AttachmentUrl), &attachments); err != nil {
				fmt.Printf("Error unmarshalling JSON for article ID %d: %v\n", article.Id, err)
				mu.Lock()
				hasError.Store(true)
				// 检查是否有错误发生
				if hasError.Load().(bool) {
					fmt.Printf("hasError Load for article ID %d failed!\n", article.Id)
				}
				mu.Unlock()
				return
			}

			if len(attachments) == 0 {
				fmt.Printf("No attachments found for article ID %d\n", article.Id)
				return
			}

			subDir := filepath.Join(mainDir, fmt.Sprintf("%d", article.Id))
			os.MkdirAll(subDir, os.ModePerm)

			for _, attachment := range attachments {
				decodedURL, err := url.QueryUnescape(attachment.URL)
				if err != nil {
					fmt.Printf("Error decoding URL for article ID %d: %v\n", article.Id, err)
					mu.Lock()
					hasError.Store(true)
					// 检查是否有错误发生
					if hasError.Load().(bool) {
						fmt.Printf("hasError Load for article ID %d failed!\n", article.Id)
					}
					mu.Unlock()
					return
				}

				fileName := filepath.Base(decodedURL)
				filePath := filepath.Join(subDir, fileName)

				// 设置单个下载任务的超时
				ctxWithTimeout, cancel := context.WithTimeout(context.Background(), 60*time.Second)
				defer cancel()

				if err := utils.DownloadFileWithContext(ctxWithTimeout, filePath, decodedURL, attachment.URL); err != nil {
					fmt.Printf("Failed to download articleId: %d file from %s: %v\n", article.Id, decodedURL, err)
					mu.Lock()
					hasError.Store(true)
					// 检查是否有错误发生
					if hasError.Load().(bool) {
						fmt.Printf("hasError Load for article ID %d failed!\n", article.Id)
					}
					mu.Unlock()
					return
				} else {
					fmt.Printf("Downloaded file to %s\n", filePath)
				}
			}
		}(article)
	}

	wg.Wait() // 等待所有下载任务完成

	if hasError {
		return fmt.Errorf("some downloads failed")
	}
	fmt.Printf("Downloaded all files done!\n")
	return nil
}

func (a *ArticleService) UploadAttachments(baseLocalPath, year, month, endPoint, bucketName, accessKeyId, accessKeySecret, securityToken string) error {
	dirCount, fileCount := 0, 0
	files, err := ioutil.ReadDir(baseLocalPath)
	if err != nil {
		return fmt.Errorf("failed to read directory: %v", err)
	}

	// OSS配置
	cred := utils.OSSCredential{
		AccessKeyId:     accessKeyId,
		AccessKeySecret: accessKeySecret,
		SecurityToken:   securityToken,
		Expiration:      time.Now().Add(time.Hour * 24), // 根据实际情况设置过期时间
	}

	// 测试创建OSS客户端
	bucket, err := utils.CreateOSSClientWithTempCredentials(endPoint, bucketName, cred)
	if err != nil {
		return err
	}

	for _, file := range files {
		if !file.IsDir() {
			continue
		}

		articleID := file.Name()
		fmt.Printf("dir %s is processing\n", articleID)

		articlePath := filepath.Join(baseLocalPath, articleID)
		filesInDir, _ := ioutil.ReadDir(articlePath)

		var attachments []articles.ArticleAttachment
		for _, fileInfo := range filesInDir {
			if fileInfo.IsDir() {
				continue
			}
			filePath := filepath.Join(articlePath, fileInfo.Name())
			fileExt := strings.ToLower(filepath.Ext(fileInfo.Name())[1:])
			objectName := fmt.Sprintf("caiji-new/%s/%s/%s", time.Now().Format("20060102"), articleID, fileInfo.Name())
			fmt.Printf("file %s is processing\n", objectName)
			// 上传文件到OSS
			attachmentUrl, err := utils.UploadFileToOSS(bucket, filePath, objectName, endPoint)
			if err != nil {
				log.Printf("Failed to upload %s: %v", filePath, err)
				continue
			}
			// URL 编码 objectName
			//attachmentUrl = fmt.Sprintf("caiji-new/%s/%s/%s", time.Now().Format("20060102"), articleID, url.QueryEscape(fileInfo.Name()))
			attachmentUrl = fmt.Sprintf("https://%s.%s/%s", bucket.BucketName, endPoint, fmt.Sprintf("caiji-new/%s/%s/%s", time.Now().Format("20060102"), articleID, url.QueryEscape(fileInfo.Name())))
			// 构造附件数据
			attachment := articles.ArticleAttachment{
				URL:  attachmentUrl,
				Type: fileExt,
			}
			attachments = append(attachments, attachment)
			fileCount++
		}

		articleId, _ := strconv.Atoi(articleID)
		articleInfo, err := a.GetArticleData(articleId, 0, year, month)
		if err != nil {
			log.Printf("article id:%d can not found", articleId)
			continue
		}
		// 更新数据库记录
		if err := a.UpdateAttachments(year, month, articleInfo, attachments); err != nil {
			return err
		}
		dirCount++
	}
	fmt.Printf("%d dirs and %d files is done!\n", dirCount, fileCount)
	return nil
}

func (a *ArticleService) UpdateAttachments(year, month string, articleOrigin articles.Article, attachments []articles.ArticleAttachment) error {
	attachmentsJSON, err := json.Marshal(attachments)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %v", err)
	}
	articleOrigin.AttachmentUrlDeal = attachmentsJSON
	if err := a.Edit(&articleOrigin, year, month); err != nil {
		return fmt.Errorf("edit failed error: %v", err)
	}
	return nil
}

// service/article.go
func (a *ArticleService) GetRangeList(info request.ArticleList) (list []articles.ArticleList, total int64, err error) {
	// 生成表名列表
	tables, err := utils.GenerateTableNames(info.Months)
	if err != nil {
		return nil, 0, err
	}

	// 动态构建 UNION ALL 查询
	var queries []string
	var args []interface{}
	for _, table := range tables {
		query := "SELECT * FROM " + table + " WHERE 1=1"
		// 动态添加 WHERE 条件（与原有逻辑一致）
		if len(info.Title) > 0 {
			query += " AND title LIKE ?"
			args = append(args, "%"+info.Title+"%")
		}
		// 添加 analysis_content 不为空的查询条件
		if info.AnalysisContentNotEmpty {
			query += " AND analysis_content IS NOT NULL AND analysis_content <> 'null'"
		}
		// 其他条件类似添加...
		queries = append(queries, query)
	}

	// 构建最终 UNION ALL 查询
	unionQuery := strings.Join(queries, " UNION ALL ")
	finalQuery := "SELECT * FROM (" + unionQuery + ") AS combined"

	// 获取总数
	countQuery := "SELECT COUNT(*) FROM (" + unionQuery + ") AS combined"
	err = global.GVA_DB.Raw(countQuery, args...).Scan(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 动态生成 ORDER BY 子句
	orderBy := info.RangeOrderKey
	if orderBy == "" {
		orderBy = "inputtime" // 默认排序字段
	}
	if info.RangeDesc {
		orderBy += " DESC"
	} else {
		orderBy += " ASC"
	}

	// 分页和排序
	finalQuery += " ORDER BY " + orderBy + " LIMIT ? OFFSET ?"
	args = append(args, info.PageSize, (info.Page-1)*info.PageSize)

	// 执行查询
	err = global.GVA_DB.Raw(finalQuery, args...).Scan(&list).Error
	return list, total, err
}

// 辅助函数：获取排序方向
func getOrder(desc bool) string {
	if desc {
		return "DESC"
	}
	return "ASC"
}

// 根据离散的月份列表生成分表名列表
func GenerateTableNames(months []string) ([]string, error) {
	var tables []string
	for _, month := range months {
		// 校验月份格式是否正确
		_, err := time.Parse("2006-01", month)
		if err != nil {
			return nil, fmt.Errorf("无效的月份格式: %s", month)
		}
		// 生成表名
		tableName := fmt.Sprintf("coll_news_%s", month)
		tables = append(tables, tableName)
	}
	return tables, nil
}

// 修改提示词解析后的文章内容
func (a *ArticleService) UpdateAnalysisContent(id int, analysisContent db.JSON, year, month string) error {
	// 构造更新条件
	updateData := map[string]interface{}{
		"analysis_content": analysisContent,
	}
	// 生成 SQL 语句
	sql := global.GVA_DB.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Table(articles.Article{}.GetTableName(year, month)).
			Where("id = ?", id).
			Updates(updateData)
	})
	fmt.Println("Generated SQL:", sql) // 打印 SQL
	// 执行更新操作
	err := global.GVA_DB.Table(articles.Article{}.GetTableName(year, month)).
		Where("id = ?", id).
		Updates(updateData).Error

	return err
}

// 解析 announcement_id 并获取文章详情
func (a *ArticleService) GetArticleInfoFromAnnId(announcementId int, analysisStatus int) (*articles.ArticleList, error) {
	idStr := strconv.Itoa(announcementId)
	if len(idStr) < 9 {
		return nil, fmt.Errorf("invalid announcement_id: %d", announcementId)
	}

	yearPrefix := idStr[:2]   // 前两位年份
	monthStr := idStr[2:4]    // 中间月份
	articleIdStr := idStr[4:] // 后五位文章id

	year := "20" + yearPrefix
	articleId, _ := strconv.Atoi(articleIdStr)

	req := request.ArticleList{}
	req.Year = year
	req.Month = monthStr
	req.Id = articleId
	req.Desc = true
	req.OrderKey = "id"
	req.Page = 1
	req.PageSize = 1
	req.AnalysisStatus = analysisStatus

	articleList, _, err := a.GetList(req)
	if err != nil {
		return nil, err
	}
	if len(articleList) > 0 {
		return &articleList[0], nil
	}
	return nil, nil
}
