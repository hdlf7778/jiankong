package articles

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/articles"
	"www.offcn.com/caiji/model/articles/request"
	response2 "www.offcn.com/caiji/model/articles/response"
	"www.offcn.com/caiji/model/common/response"
	kRequest "www.offcn.com/caiji/model/system/request"
	"www.offcn.com/caiji/utils"
)

type ArticleApi struct{}

// 定义一个结构体来保存URL和它的类型
type URLInfo struct {
	URL  string `json:"url"`
	Type string `json:"type"`
}

// ArticleCount 文章发布统计
func (a *ArticleApi) ArticleCount(c *gin.Context) {
	var params request.ArticleCount
	c.ShouldBindJSON(&params)

	if params.Year == "" || params.Month == "" {
		response.FailWithMessage("参数错误！", c)
		return
	}

	list, err := articleService.ArticleCount(params)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	resMap := make(map[string][3]int)
	if len(list) > 0 {
		for _, v := range list {
			value := resMap[v.Username]
			if v.Ggtype == 1 {
				value[0] = v.Total
			} else if v.Ggtype == 2 {
				value[1] = v.Total
			} else if v.Ggtype == 3 {
				value[2] = v.Total
			}
			resMap[v.Username] = value
		}
	}

	response.OkWithData(resMap, c)
}

// GetArticleData 获取文章数据
func (a *ArticleApi) GetArticleData(c *gin.Context) {
	id := c.Query("id")
	year := c.Query("year")
	month := c.Query("month")
	idInt, _ := strconv.Atoi(id)
	if idInt == 0 || year == "" || month == "" {
		response.FailWithMessage("参数错误！", c)
		return
	}

	info, err := articleService.GetArticleData(idInt, 0, year, month)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	contentData, err := articleService.GetArticleContent(idInt, year, month)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	var result response2.Info
	result.Article = info
	result.Content = contentData.Content

	response.OkWithData(result, c)
}

// List 文章列表接口
func (a *ArticleApi) List(c *gin.Context) {
	var requestArticle request.ArticleList
	c.ShouldBindJSON(&requestArticle)
	if requestArticle.Year == "" || requestArticle.Month == "" {
		response.FailWithMessage("年份和月份不能为空！", c)
		return
	}

	list, total, err := articleService.GetList(requestArticle)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	var result []response2.List
	for _, item := range list {
		listItem := response2.List{ArticleList: item}

		// 组装栏目名称
		catidTmp := 0
		if listItem.Child_type > 0 {
			catidTmp = listItem.Child_type
		} else if listItem.Parent_type > 0 {
			catidTmp = listItem.Parent_type
		} else if listItem.Catid > 0 {
			catidTmp = listItem.Catid
		} else if listItem.Typeid > 0 {
			catidTmp = listItem.Typeid
		}
		catParents := catService.GetParentCat(catidTmp)
		for kcp, cp := range catParents {
			if kcp == 0 {
				listItem.TypeName = cp.Name
			}
			if kcp == 1 {
				listItem.CatName = cp.Name
			}
			if kcp == 2 {
				listItem.ParentName = cp.Name
			}
			if kcp == 3 {
				listItem.ChildName = cp.Name
			}
		}

		//组装地区名称
		if listItem.Cityid > 0 {
			areaInfo := areaService.GetArea(listItem.Areaid, listItem.Cityid)
			listItem.AreaName = areaInfo[0].Name
			listItem.CityName = areaInfo[1].Name
		} else if listItem.Areaid > 0 {
			areaInfo := areaService.GetAreaInfo(listItem.Areaid)
			listItem.AreaName = areaInfo.Name
		} else {
			listItem.AreaName = "国家"
		}

		result = append(result, listItem)
	}

	response.OkWithDetailed(response.PageResult{
		List:     result,
		Total:    total,
		Page:     requestArticle.Page,
		PageSize: requestArticle.PageSize,
	}, "获取成功!", c)
}

// Publish 文章发布接口
func (a *ArticleApi) Publish(c *gin.Context) {
	var requestArticle request.Article
	c.ShouldBindJSON(&requestArticle)
	//@TODO 上线需要remove 掉
	requestArticleJson, _ := json.Marshal(requestArticle)
	global.GVA_LOG.Info("article publish", zap.Any("data", string(requestArticleJson)))

	var article articles.Article
	article = requestArticle.Article
	article.Status = 1
	article.Updatetime = int(time.Now().Unix())

	//截取摘要
	if len(article.Description) == 0 && requestArticle.Add_introduce && len(requestArticle.Content) > 0 {
		contentTmp := utils.FilterHtmlTag(requestArticle.Content)
		contentTmp = strings.Replace(contentTmp, "'", "", -1)
		contentTmp = strings.Replace(contentTmp, "\r\n", "", -1)
		contentTmp = strings.Replace(contentTmp, "\n", "", -1)
		contentTmp = strings.Replace(contentTmp, "\t", "", -1)
		contentTmp = strings.Replace(contentTmp, "[page]", "", -1)
		contentTmp = strings.Replace(contentTmp, "&ldquo;", "", -1)
		contentTmp = strings.Replace(contentTmp, "&rdquo;", "", -1)
		contentTmp = strings.Replace(contentTmp, "&nbsp;", "", -1)
		cutLen := requestArticle.Introcude_length
		if cutLen == 0 {
			cutLen = 360
		}
		if cutLen > 500 {
			cutLen = 500
		}
		cutLen = cutLen / 3
		contentTmpRune := []rune(contentTmp)
		if len(contentTmpRune) < cutLen {
			cutLen = len(contentTmpRune)
		}

		article.Description = string(contentTmpRune[:cutLen])
	} else if len(article.Description) > 500 {
		cutLen := 500 / 3
		descTmp := []rune(article.Description)
		article.Description = string(descTmp[:cutLen])
	}

	// 处理attachment数据
	assembleArticleAttachments(&requestArticle, &article)

	articleRequestId := article.Id

	if articleRequestId == 0 {
		// 如果发布时间为空 补充当前时间
		if article.Inputtime == 0 {
			article.Inputtime = int(time.Now().Unix())
			article.Updatetime = article.Inputtime
		}

		if len(requestArticle.CatMulti) > 0 {
			for _, cm := range requestArticle.CatMulti {
				article.Id = 0
				article.Typeid = 0
				article.Catid = 0
				article.Child_type = 0
				article.Parent_type = 0
				if len(cm) > 0 {
					article.Typeid = cm[0]
				}
				if len(cm) > 1 {
					article.Catid = cm[1]
				}
				if len(cm) > 2 {
					article.Child_type = cm[2]
				}
				if len(cm) > 3 {
					article.Parent_type = cm[3]
				}

				// 多选的栏目自动填充默认的关键词
				keyword := keyService.GetKeywordByCat(kRequest.KeywordSearch{Typeid: article.Typeid, Catid: article.Catid, Areaid: article.Areaid})
				article.Keywords = keyword.Keywords

				if err := a.add(&article, requestArticle); err != nil {
					response.FailWithMessage(err.Error(), c)
					return
				}
			}
		} else {
			// 单选的直接发布
			if err := a.add(&article, requestArticle); err != nil {
				response.FailWithMessage(err.Error(), c)
				return
			}
		}
	} else {
		// 修改
		article.Updatetime = int(time.Now().Unix())
		if err := articleService.Edit(&article, requestArticle.TableYear, requestArticle.TableMonth); err != nil {
			response.FailWithMessage("文章修改失败！"+err.Error(), c)
			return
		}

		var articleData articles.Content
		articleData.Id = article.Id
		articleData.Content = strings.Replace(requestArticle.Content, "<a href", "<a rel=\"nofollow\" href", -1)
		articleData.Copyfrom = requestArticle.Copyfrom
		if strings.Contains(articleData.Content, "[page]") {
			articleData.Paginationtype = 2
		}
		if err := articleService.EditContent(&articleData, requestArticle.TableYear, requestArticle.TableMonth); err != nil {
			response.FailWithMessage("文章内容修改失败！"+err.Error(), c)
			return
		}

		//推送数据给资讯
		PushCms(article, articleData, "edit", requestArticle.TableMonth)
	}
	response.Ok(c)
}

// add 添加 、 发布 、 复制
func (a *ArticleApi) add(article *articles.Article, requestArticle request.Article) error {
	if err := articleService.Publish(article, requestArticle); err != nil {
		return err
	}

	if article.Id == 0 {
		return errors.New("发布失败")
	}

	// 文章副表
	var articleData articles.Content
	articleData.Id = article.Id
	articleData.Content = strings.Replace(requestArticle.Content, "<a href", "<a rel=\"nofollow\" href", -1)
	articleData.Copyfrom = requestArticle.Copyfrom
	if strings.Contains(articleData.Content, "[page]") {
		articleData.Paginationtype = 2
	}
	if err := articleService.SaveContent(&articleData, requestArticle); err != nil {
		return err
	}

	//推送数据给资讯
	PushCms(*article, articleData, "add", requestArticle.TableMonth)

	// 更新采集数据表的发布状态
	updateColl := make(map[string]interface{})
	updateColl["is_publish"] = 1
	updateColl["publish_name"] = requestArticle.Username
	if requestArticle.Shengid > 0 {
		updateColl["issheng"] = 1
	}
	if err := caijiService.UpdateShengData(updateColl, int(requestArticle.Allccid)); err != nil {
		global.GVA_LOG.Error("更新采集状态错误", zap.Error(err))
	}

	//更新分校数据相关
	if requestArticle.Shengid > 0 {
		fenxiaoData := make(map[string]interface{})
		fenxiaoData["isexist"] = requestArticle.Allccid
		fenxiaoData["cjaddtime"] = requestArticle.Inputtime
		fenxiaoData["cjaddyear"] = time.Unix(int64(requestArticle.Inputtime), 0).Format("2006")
		fenxiaoData["cjaddmonth"] = time.Unix(int64(requestArticle.Inputtime), 0).Format("01")
		if err := caijiService.UpdateFenxiao(fenxiaoData, requestArticle.Shengid); err != nil {
			global.GVA_LOG.Error("更新分校数据错误", zap.Error(err))
		}

		fenxiaoStatus := make(map[string]interface{})
		fenxiaoStatus["status"] = 1
		if err := caijiService.UpdateFenxiaoByUrl(fenxiaoStatus, requestArticle.Url); err != nil {
			global.GVA_LOG.Error("更新分校状态数据错误", zap.Error(err))
		}
	}

	return nil
}

// Delete 删除文章
func (a *ArticleApi) Delete(c *gin.Context) {
	var params request.ArticleDel
	if err := c.ShouldBindJSON(&params); err != nil {
		response.FailWithMessage("参数格式错误！ "+err.Error(), c)
		return
	}

	if len(params.Ids) == 0 || params.Year == "" || params.Month == "" {
		response.FailWithMessage("参数不能为空！", c)
		return
	}

	if err := articleService.DeleteArticles(params.Ids, params.Year, params.Month); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.Ok(c)
}

// PushCms 往资讯推送文章
func PushCms(article articles.Article, articleData articles.Content, op string, month string) {
	cms := make(map[string]interface{})
	cmsByte, _ := json.Marshal(article)
	json.Unmarshal(cmsByte, &cms)

	areaTmp := 0
	cms["citycode"] = ""
	if article.County > 0 {
		areaTmp = article.County
	} else if article.Cityid > 0 {
		areaTmp = article.Cityid
	} else {
		areaTmp = article.Areaid
	}
	if areaTmp > 0 {
		area := areaService.GetAreaInfo(areaTmp)
		cms["citycode"] = area.Citycode
	}

	if op == "edit" {
		cms["operate"] = "edit"
		cms["month"] = month
	}

	cms["content"] = articleData.Content
	cms["paginationtype"] = articleData.Paginationtype

	jsonParam, err := json.Marshal(cms)
	if err != nil {
		global.GVA_LOG.Error("生成json失败" + err.Error())
	}
	global.GVA_LOG.Info("推送cms参数", zap.Any("data", string(jsonParam)))
	cmsHeader := make(http.Header)
	cmsHeader.Set("Content-Type", "application/json")
	cmsRequest := utils.NewRequest(global.GVA_CONFIG.System.PushCmsApi, "POST", string(jsonParam), cmsHeader)
	cmsResponse, err := utils.SendRequest(cmsRequest)
	if err != nil {
		global.GVA_LOG.Error("推送cms失败", zap.String("response", cmsResponse), zap.Error(err))
	}
}

func (a *ArticleApi) GetOssUploadToken(c *gin.Context) {
	info, err := articleService.GetOssUploadToken()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Result(response.SUCCESS, info, "获取oss upload token成功", c)
}

// 处理字符串数组并返回两个字段
func processURLs(urls []string) ([]URLInfo, []string) {
	var urlInfos []URLInfo
	typeSet := make(map[string]bool)
	var types []string

	for _, rawURL := range urls {
		if rawURL == "" {
			continue // 跳过空字符串
		}
		parsedURL, err := url.Parse(rawURL)
		if err != nil {
			fmt.Printf("Failed to parse URL: %v\n", err)
			continue
		}

		ext := strings.ToLower(getExtension(parsedURL))
		if ext == "" {
			continue // 如果没有扩展名，跳过
		}

		urlInfos = append(urlInfos, URLInfo{URL: rawURL, Type: ext})

		if !typeSet[ext] {
			typeSet[ext] = true
			types = append(types, ext)
		}
	}

	return urlInfos, types
}

// 获取URL的扩展名（改进版）
func getExtension(u *url.URL) string {
	// 使用path.Base获取路径的最后一部分，然后用filepath.Ext获取扩展名
	path := u.Path
	if path == "" && u.Opaque != "" {
		// 对于不遵循标准URL格式的URL，使用Opaque字段
		path = u.Opaque
	}
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	return ext[1:] // 去掉点号
}

func assembleArticleAttachments(reqArticle *request.Article, article *articles.Article) {
	urlInfos, types := processURLs(reqArticle.Attachments)
	if len(urlInfos) > 0 {
		urlInfosStr, _ := json.Marshal(urlInfos)
		article.AttachmentUrl = urlInfosStr
		typesStr, _ := json.Marshal(types)
		article.AttachmentType = typesStr
	} else {
		article.AttachmentUrl = nil
		article.AttachmentType = nil
	}
	return
}

func (a *ArticleApi) DownloadArticleAttachment(c *gin.Context) {
	var requestArticle request.ArticleList // 使用了你提供的结构体
	if err := c.ShouldBindJSON(&requestArticle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求数据"})
		return
	}
	if requestArticle.Year == "" || requestArticle.Month == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "年份和月份不能为空！"})
		return
	}

	list, total, err := articleService.GetList(requestArticle)
	fmt.Printf("total article:%d, err: %v", total, err)
	//fmt.Println(list, total, err)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// 设置一个合理的超时时间
	ctx, cancel := context.WithTimeout(c.Request.Context(), 6*time.Minute)
	defer cancel()

	err = articleService.DownloadAttachments(ctx, list, fmt.Sprintf("%s%s", requestArticle.Year, requestArticle.Month))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "附件下载过程中出现问题"})
		return
	}

	response.Result(response.SUCCESS, nil, "下载附件成功", c)
}

func (a *ArticleApi) UploadArticleAttachment(c *gin.Context) {
	var requestArticle request.UploadArticleList // 使用了你提供的结构体
	if err := c.ShouldBindJSON(&requestArticle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求数据"})
		return
	}
	if requestArticle.Year == "" || requestArticle.Month == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "年份和月份不能为空！"})
		return
	}
	yearMonth := fmt.Sprintf("%s%s", requestArticle.Year, requestArticle.Month)
	baseLocalPath := filepath.Join("D:\\download\\caijiserver\\", yearMonth)

	// 设置超时时间为 30 秒
	timeout := 3 * time.Minute

	// 创建一个带有超时的 context
	ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
	defer cancel()

	// 将带有超时的 context 赋值给 gin.Context
	c.Request = c.Request.WithContext(ctx)
	// 检查上下文是否已经超时
	select {
	case <-c.Request.Context().Done():
		response.Result(response.ERROR, nil, "请求超时", c)
		return
	default:
		// 继续处理
	}

	if err := articleService.UploadAttachments(baseLocalPath, requestArticle.Year, requestArticle.Month, requestArticle.Endpoint, requestArticle.BucketName, requestArticle.AccessKeyId, requestArticle.AccessKeySecret, requestArticle.SecurityToken); err != nil {
		log.Fatal(err)
	}
	response.Result(response.SUCCESS, nil, "上传附件成功", c)
}

func (a *ArticleApi) Analysis(c *gin.Context) {
	var requestArticle request.Analysis // 使用了你提供的结构体
	if err := c.ShouldBindJSON(&requestArticle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求数据"})
		return
	}
	if requestArticle.Year == "" || requestArticle.Month == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "年份和月份不能为空！"})
		return
	}

	condition := map[string]interface{}{
		"id": requestArticle.Ids,
	}
	info, err := articleService.GetArticleContentCommon(condition, requestArticle.Year, requestArticle.Month)
	if err != nil {
		response.Result(response.ERROR, nil, err.Error(), c)
		return
	}
	//并发推送数据。
	var wg *sync.WaitGroup

	for _, detail := range info {
		wg.Add(1)
		fmt.Println(detail)
		go func() {
			//TODO 将数据推送到解析大模型
			defer wg.Done()
		}()

	}
	wg.Wait()
	response.Result(response.SUCCESS, nil, "测试提示词推送成功", c)
	return
}

// 离散时间范围查询已解析公告
func (a *ArticleApi) RangeList(c *gin.Context) {
	var requestArticle request.ArticleList
	c.ShouldBindJSON(&requestArticle)
	// 校验月份列表参数
	if len(requestArticle.Months) == 0 {
		response.FailWithMessage("月份列表不能为空！", c)
		return
	}

	// 添加最大分页限制防止内存溢出
	if requestArticle.PageSize > 100 {
		requestArticle.PageSize = 100
	}

	list, total, err := articleService.GetRangeList(requestArticle)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	var result []response2.List
	for _, item := range list {
		listItem := response2.List{ArticleList: item}

		// 组装栏目名称
		catidTmp := 0
		if listItem.Child_type > 0 {
			catidTmp = listItem.Child_type
		} else if listItem.Parent_type > 0 {
			catidTmp = listItem.Parent_type
		} else if listItem.Catid > 0 {
			catidTmp = listItem.Catid
		} else if listItem.Typeid > 0 {
			catidTmp = listItem.Typeid
		}
		catParents := catService.GetParentCat(catidTmp)
		for kcp, cp := range catParents {
			if kcp == 0 {
				listItem.TypeName = cp.Name
			}
			if kcp == 1 {
				listItem.CatName = cp.Name
			}
			if kcp == 2 {
				listItem.ParentName = cp.Name
			}
			if kcp == 3 {
				listItem.ChildName = cp.Name
			}
		}

		//组装地区名称
		if listItem.Cityid > 0 {
			areaInfo := areaService.GetArea(listItem.Areaid, listItem.Cityid)
			listItem.AreaName = areaInfo[0].Name
			listItem.CityName = areaInfo[1].Name
		} else if listItem.Areaid > 0 {
			areaInfo := areaService.GetAreaInfo(listItem.Areaid)
			listItem.AreaName = areaInfo.Name
		} else {
			listItem.AreaName = "国家"
		}

		result = append(result, listItem)
	}

	response.OkWithDetailed(response.PageResult{
		List:     result,
		Total:    total,
		Page:     requestArticle.Page,
		PageSize: requestArticle.PageSize,
	}, "获取成功!", c)
}
