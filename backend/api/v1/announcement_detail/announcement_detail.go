package announcement_detail

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
	"www.offcn.com/caiji/model/announcement_detail"
	"www.offcn.com/caiji/model/announcement_detail/request"
	"www.offcn.com/caiji/model/common/response"
	systemModel "www.offcn.com/caiji/model/system"
	"www.offcn.com/caiji/service/articles"
	"www.offcn.com/caiji/service/system"
)

type AnnouncementDetailApi struct {
}

func (a *AnnouncementDetailApi) List(c *gin.Context) {
	var requestList request.List
	if err := c.ShouldBindJSON(&requestList); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 构建查询条件
	condition := buildCondition(&requestList)

	// 设置分页
	page, pageSize := normalizePage(requestList.Page, requestList.PageSize)

	// 获取分类 map
	typeNameMap, err := getTypeNameMap()
	if err != nil {
		response.FailWithMessage("获取类型树失败："+err.Error(), c)
		return
	}

	// 调用 service 查询
	err, total, info := AnnouncementDetailService.List(condition, page, pageSize)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 拼装结果
	res := assembleResult(info, typeNameMap)

	response.OkWithDetailed(response.PageResult{
		List:     res,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, "获取成功!", c)
}

// ------------------- 封装辅助函数 -------------------

func buildCondition(req *request.List) map[string]interface{} {
	condition := map[string]interface{}{
		"status": []int{0, 1, 3, 4, 5, 6}, // 0:未匹配，1:已匹配，2：删除, 3: 匹配中, 4:待匹配（0：未匹配为默认状态,不参与业务，只做显示用),5:为腾讯文档智能表格待匹配,6:为腾讯文档智能表格匹配中
	}
	if req.Id > 0 {
		condition["id"] = req.Id
	}
	if req.AnnouncementId > 0 {
		condition["announcement_id"] = req.AnnouncementId
	}
	if req.Title != "" {
		// 用特殊 key 表示模糊查询
		condition["title_like"] = req.Title
	}
	return condition
}

func normalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	return page, pageSize
}

func getTypeNameMap() (map[int]string, error) {
	catService := new(system.CatService)
	catTreeMap, err := catService.GetCatTreeMapPublic("1")
	if err != nil {
		return nil, err
	}

	typeNameMap := make(map[int]string)
	var flatten func([]systemModel.CatTree)
	flatten = func(nodes []systemModel.CatTree) {
		for _, node := range nodes {
			typeNameMap[node.Id] = node.Name
			if len(node.Children) > 0 {
				flatten(node.Children)
			}
		}
	}
	flatten(catTreeMap[0])
	return typeNameMap, nil
}

func assembleResult(info []announcement_detail.AnnouncementDetail, typeNameMap map[int]string) []announcement_detail.AnnouncementDetailWithExtra {
	articleService := new(articles.ArticleService)
	var res []announcement_detail.AnnouncementDetailWithExtra
	for _, v := range info {
		item := announcement_detail.AnnouncementDetailWithExtra{
			AnnouncementDetail: v,
		}
		articleInfo, err := articleService.GetArticleInfoFromAnnId(int(v.AnnouncementId), 2) //获取已解析的公告
		if err == nil && articleInfo != nil {
			item.Year = articleInfo.Year
			item.TypeId = uint32(articleInfo.Typeid)
			item.InputTime = uint32(articleInfo.Inputtime)
			item.Url = articleInfo.Url
			if name, ok := typeNameMap[int(articleInfo.Typeid)]; ok {
				item.TypeName = name
			}
			item.InputTimeStr = time.Unix(int64(item.InputTime), 0).Format("2006-01-02")
			if len(articleInfo.AnalysisContent) > 0 {
				var analysis map[string]map[string]interface{}
				err := json.Unmarshal(articleInfo.AnalysisContent, &analysis)
				if err == nil {
					if announcemen, ok := analysis["Announcemen"]; ok {
						// Check "releasedate" key, fallback to "release_date"
						if relDate, ok := announcemen["releasedate"]; ok {
							if relDateStr, ok := relDate.(string); ok {
								item.ReleaseDate = relDateStr
							}
						} else if relDate, ok := announcemen["release_date"]; ok {
							if relDateStr, ok := relDate.(string); ok {
								item.ReleaseDate = relDateStr
							}
						}
					}
				}
			}
		}
		res = append(res, item)
	}
	return res
}
