package system

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/xuri/excelize/v2"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"www.offcn.com/caiji/service"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"www.offcn.com/caiji/global"
	articleRequest "www.offcn.com/caiji/model/articles/request"
	"www.offcn.com/caiji/model/common/response"
	"www.offcn.com/caiji/model/system"
	"www.offcn.com/caiji/model/system/request"
	sysResponse "www.offcn.com/caiji/model/system/response"
	"www.offcn.com/caiji/utils"
)

type CaijiApi struct{}

// CheckContent 检测文章敏感词
func (b *CaijiApi) CheckContent(c *gin.Context) {
	var check request.CheckContent
	c.ShouldBindJSON(&check)
	if len(check.Content) == 0 || len(check.Types) == 0 {
		response.FailWithMessage("参数错误", c)
		return
	}

	header := make(http.Header)
	header.Set("Content-Type", "application/json")
	postData, _ := json.Marshal(check)
	checkReq := utils.NewRequest("http://api01.offcn.com/cms/checkContent", "POST", string(postData), header)
	r, err := utils.SendRequest(checkReq)
	fmt.Println(r)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	var data []interface{}
	if len(r) > 0 {
		json.Unmarshal([]byte(r), &data)
	}
	response.OkWithData(data, c)
}

// DeleteNode 删除节点
func (b *CaijiApi) DeleteNode(c *gin.Context) {
	id := c.Query("nodeid")
	nodeid, _ := strconv.Atoi(id)
	if nodeid == 0 {
		response.FailWithMessage("参数错误!", c)
		return
	}

	err := caijiService.DeleteNode(nodeid)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功!", c)
}

// DeleteNews 删除抓取文章
func (b *CaijiApi) DeleteNews(c *gin.Context) {
	var ids []int
	if err := c.ShouldBindJSON(&ids); err != nil {
		response.FailWithMessage("参数解析失败"+err.Error(), c)
		return
	}

	if len(ids) == 0 {
		response.FailWithMessage("参数不能为空!", c)
		return
	}

	err := caijiService.DeleteNews(ids)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功!", c)
}

func (b *CaijiApi) JoinList(c *gin.Context) {
	id := c.Query("nodeid")
	status := c.Query("status")
	nodeid, _ := strconv.Atoi(id)

	if nodeid == 0 || (status != "1" && status != "0") {
		response.FailWithMessage("参数错误!", c)
		return
	}

	nodeInfo, err := caijiService.GetCaiNodeById(nodeid)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	nodeInfo.Node_status = status
	err = caijiService.SaveNodeInfo(nodeInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	spiderUrlKey := "spider_url_"
	if nodeInfo.Flag == 1 {
		spiderUrlKey += "A"
	} else if nodeInfo.Flag == 2 {
		spiderUrlKey += "B"
	} else if nodeInfo.Flag == 3 {
		spiderUrlKey += "C"
	} else if nodeInfo.Flag == 4 {
		spiderUrlKey += "D"
	}

	var redisRep *redis.IntCmd
	if status == "1" {
		redisRep = global.GVA_REDIS.ZAdd(context.Background(), spiderUrlKey, &redis.Z{Score: float64(nodeInfo.Weight), Member: nodeInfo.Urlpage})
	} else {
		redisRep = global.GVA_REDIS.ZRem(context.Background(), spiderUrlKey, nodeInfo.Urlpage)
	}
	if redisRep.Val() == 0 {
		global.GVA_LOG.Error("redis error " + redisRep.Err().Error() + "spiderUrlKey=" + spiderUrlKey + " url=" + nodeInfo.Urlpage)
	}

	response.OkWithMessage("操作成功！", c)
}

// SaveNodeInfo 更新抓取规则配置
func (b *CaijiApi) SaveNodeInfo(c *gin.Context) {
	var params system.SysNodeInfo
	err := c.ShouldBindJSON(&params)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	urlOld := ""
	// 修改网站 判断名称和栏目名称是否存在重复
	if params.Nodeid > 0 {
		nodeInfo, err := caijiService.GetCaiNodeById(params.Nodeid)
		if err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
		urlOld = nodeInfo.Urlpage

		// 新系统重新添加规则 把添加人的信息置空了 第一次修改网站配置和添加网站的时候 更新添加人信息
		if nodeInfo.Add_userid == 0 {
			nodeInfo.Add_userid = params.Corr_userid
			nodeInfo.Add_time = params.Corr_time
			nodeInfo.Add_username = params.Corr_username
		}

		if nodeInfo.Name != params.Name || nodeInfo.Typename != params.Typename {
			exist := caijiService.GetTypeNameExist(params.Typename, params.Name)
			if exist {
				response.FailWithMessage("栏目名称或者网站名称重复", c)
				return
			}
		}

		nodeInfo.Name = params.Name
		nodeInfo.Urlpage = params.Urlpage
		nodeInfo.Flag = params.Flag
		nodeInfo.Sourcetype = params.Sourcetype
		nodeInfo.Weight = params.Weight
		nodeInfo.Range = params.Range
		nodeInfo.Content_range = params.Content_range
		nodeInfo.Content_tag = params.Content_tag
		nodeInfo.Rules = params.Rules
		nodeInfo.Json_rule = params.Json_rule
		nodeInfo.Page_base = params.Page_base
		nodeInfo.Sourcecharset = params.Sourcecharset
		nodeInfo.Httpstatus = params.Httpstatus
		if params.Corr_userid > 0 {
			nodeInfo.Corr_userid = params.Corr_userid
			nodeInfo.Corr_username = params.Corr_username
			nodeInfo.Corr_time = params.Corr_time
		}
		nodeInfo.Areaid = params.Areaid
		nodeInfo.Cityid = params.Cityid
		nodeInfo.Typename = params.Typename
		nodeInfo.Disabled = params.Disabled
		if err := caijiService.SaveNodeInfo(params); err != nil {
			response.FailWithMessage("更新失败"+err.Error(), c)
			return
		}
	} else {
		// 添加网站 判断是否重复添加
		exist := caijiService.GetTypeNameExist(params.Typename, params.Name)
		if exist {
			response.FailWithMessage("栏目名称或者网站名称重复", c)
			return
		}
		params.Add_userid = params.Corr_userid
		params.Add_time = params.Corr_time
		params.Add_username = params.Corr_username

		if err := caijiService.AddNode(&params); err != nil {
			response.FailWithMessage("添加失败"+err.Error(), c)
			return
		}
	}

	rule := make(map[string]interface{})
	rule["nodeid"] = params.Nodeid
	rule["sourcetype"] = params.Sourcetype
	rule["range"] = params.Range
	rule["content_range"] = params.Content_range
	rule["content_tag"] = params.Content_tag
	rule["runJs"] = false
	if params.Sourcetype == 5 {
		rule["runJs"] = true
	}
	rule["base_url"] = params.Page_base
	rule["url_page"] = params.Urlpage
	rule["sourcecharset"] = params.Sourcecharset

	rule["runJsContent"] = false
	if params.Sourcetype == 6 {
		rule["runJsContent"] = true
	}
	rule["url_old"] = urlOld
	rule["weight"] = params.Weight
	spiderUrlKey := "spider_url_"
	if params.Flag == 1 {
		spiderUrlKey += "A"
	} else if params.Flag == 2 {
		spiderUrlKey += "B"
	} else if params.Flag == 3 {
		spiderUrlKey += "C"
	} else if params.Flag == 4 {
		spiderUrlKey += "D"
	}

	rules := make(map[string]interface{})
	json.Unmarshal([]byte(params.Rules), &rules)
	rule["rules"] = rules

	if len(params.Json_rule) > 0 {
		jsonRules := make(map[string]interface{})
		json.Unmarshal([]byte(params.Json_rule), &jsonRules)
		rule["json_rule"] = jsonRules
	}

	ruleJson, _ := json.Marshal(rule)

	if len(urlOld) > 0 {
		global.GVA_REDIS.HDel(context.Background(), "spider_url_rule", urlOld)
		global.GVA_REDIS.ZRem(context.Background(), spiderUrlKey, urlOld)
	}
	global.GVA_REDIS.HSet(context.Background(), "spider_url_rule", params.Urlpage, string(ruleJson))
	global.GVA_REDIS.ZAdd(context.Background(), spiderUrlKey, &redis.Z{Score: float64(params.Weight), Member: params.Urlpage})

	response.OkWithMessage("更新成功！", c)
}

func (b *CaijiApi) GetNodeInfo(c *gin.Context) {
	id := c.Query("nodeid")
	nodeid, _ := strconv.Atoi(id)

	if nodeid == 0 {
		response.FailWithMessage("参数错误!", c)
		return
	}

	nodeInfo, err := caijiService.GetCaiNodeById(nodeid)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(nodeInfo, "获取成功！", c)
}

func (b *CaijiApi) ExportNodeList(c *gin.Context) {
	var params request.CaijiNode
	if err := c.ShouldBindJSON(&params); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	list, err := caijiService.GetAllNodeList(params)
	if err != nil {
		response.FailWithMessage("获取数据失败！"+err.Error(), c)
		return
	}

	// === 优化：批量获取地区信息 ===
	areaIDs := make(map[int]bool)
	cityIDs := make(map[int]bool)
	for _, v := range list {
		if v.Areaid > 0 {
			areaIDs[v.Areaid] = true
		}
		if v.Cityid > 0 {
			cityIDs[v.Cityid] = true
		}
	}

	// 合并去重
	allIDs := make([]int, 0, len(areaIDs)+len(cityIDs))
	idSet := make(map[int]bool)
	for id := range areaIDs {
		if !idSet[id] {
			allIDs = append(allIDs, id)
			idSet[id] = true
		}
	}
	for id := range cityIDs {
		if !idSet[id] {
			allIDs = append(allIDs, id)
			idSet[id] = true
		}
	}

	var areaMap map[int]string
	if len(allIDs) > 0 {
		areas, err := AreaService.GetAreasByIDList(allIDs) // ← 你需要实现这个批量方法
		if err != nil {
			response.FailWithMessage("获取地区信息失败："+err.Error(), c)
			return
		}
		areaMap = make(map[int]string, len(areas))
		for _, a := range areas {
			areaMap[a.Areaid] = a.Name
		}
	} else {
		areaMap = make(map[int]string)
	}
	// === 批量查询结束 ===

	f := excelize.NewFile()
	index, _ := f.NewSheet("Sheet1")

	_ = f.SetColWidth("Sheet1", "B", "B", 30)
	_ = f.SetColWidth("Sheet1", "C", "C", 50)
	_ = f.SetColWidth("Sheet1", "D", "L", 20)

	// 设置表头
	headers := []string{"网站ID", "网站名称", "网站链接", "栏目名称", "地区", "网站重要性", "上次采集时间", "网站状态", "队列状态", "添加人", "添加时间", "备注"}
	for col, header := range headers {
		cell := fmt.Sprintf("%s1", string(rune('A'+col)))
		_ = f.SetCellValue("Sheet1", cell, header)
	}

	i := 2
	for _, v := range list {
		// 构造地区名称
		areaName := ""
		if v.Areaid > 0 {
			province := areaMap[v.Areaid]
			city := ""
			if v.Cityid > 0 && v.Cityid != v.Areaid {
				city = areaMap[v.Cityid]
			}
			if city != "" {
				areaName = province + " " + city
			} else {
				areaName = province
			}
		}

		// 网站重要性
		flagString := ""
		switch v.Flag {
		case 1:
			flagString = "A类(2小时采集一次)"
		case 2:
			flagString = "B类(每日10、13 采集两次)"
		case 3:
			flagString = "C类(紧急类 1小时采集一次)"
		case 4:
			flagString = "D类(每日15点采集一次)"
		}

		// 队列状态
		listString := "未加入队列"
		if v.Node_status == 1 {
			listString = "队列中"
		}

		// HTTP 状态
		httpStatus := ""
		switch v.Httpstatus {
		case 98:
			httpStatus = "规则正确"
		case 97:
			httpStatus = "规则错误"
		case 96:
			httpStatus = "网站请求失败"
		case 8:
			httpStatus = "页面解析失败"
		case 7:
			httpStatus = "200 空白页"
		case 2:
			httpStatus = "403 Forbidden 禁止访问"
		case 1:
			httpStatus = "404找不到页面"
		}

		// 填充行数据
		rowData := []interface{}{
			v.Nodeid,
			v.Name,
			v.Urlpage,
			v.Typename,
			areaName,
			flagString,
			time.Unix(int64(v.Lastdate), 0).Format("2006-01-02 15:04:05"),
			httpStatus,
			listString,
			v.Add_username,
			time.Unix(int64(v.Add_time), 0).Format("2006-01-02 15:04:05"),
			v.Comment,
		}

		for col, val := range rowData {
			cell := fmt.Sprintf("%s%d", string(rune('A'+col)), i)
			_ = f.SetCellValue("Sheet1", cell, val)
		}
		i++
	}

	f.SetActiveSheet(index)

	// 设置响应头（支持中文文件名）
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", `attachment; filename="采集网站.xlsx"`)

	// ⚠️ 关键：WriteTo 之后不能再调用任何 response.* 方法！
	if _, err := f.WriteTo(c.Writer); err != nil {
		// 只能记录日志，不能返回 JSON 错误（因为 headers/body 已发送）
		log.Printf("[ExportNodeList] 写入 Excel 失败: %v", err)
		// 注意：此时客户端可能已断开，无法再通信
		return
	}

	// 成功：无需额外操作，WriteTo 已完成整个 HTTP 响应
}

func (b *CaijiApi) GetCaijiNodeList(c *gin.Context) {
	var params request.CaijiNode
	err := c.ShouldBindJSON(&params)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	pageInfo := params.PageInfo
	err = utils.Verify(pageInfo, utils.PageInfoVerify)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := caijiService.GetCaijiNodeList(params)
	if err != nil {
		global.GVA_LOG.Error("获取网站列表失败!", zap.Error(err))
		response.FailWithMessage("获取网站列表失败", c)
	}

	var resList []system.SysNode
	if total > 0 {
		for _, v := range list {
			if v.Areaid > 0 {
				areas := AreaService.GetArea(v.Areaid, v.Cityid)

				province, city := "", ""
				for _, area := range areas {
					if area.Areaid == v.Areaid {
						province = area.Name
					} else if v.Cityid > 0 {
						city = area.Name
					}
				}

				if len(city) > 0 {
					resList = append(resList, system.SysNode{v, province + " " + city})
				} else {
					resList = append(resList, system.SysNode{v, province})
				}
			} else {
				resList = append(resList, system.SysNode{v, "全国"})
			}
		}
	}

	response.OkWithDetailed(response.PageResult{
		List:     resList,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功!", c)
}

// CaijiRecovery 已弃用列表的恢复
func (b *CaijiApi) CaijiRecovery(c *gin.Context) {
	var ids []int
	if err := c.ShouldBindJSON(&ids); err != nil {
		response.FailWithMessage("参数解析错误！"+err.Error(), c)
		return
	}
	if len(ids) == 0 {
		response.FailWithMessage("参数不能为空！", c)
		return
	}

	if err := caijiService.CaijiRecovery(ids); err != nil {
		response.FailWithMessage("恢复失败！"+err.Error(), c)
		return
	}

	response.Ok(c)
}

// CaijiAdopt 认领操作
func (b *CaijiApi) CaijiAdopt(c *gin.Context) {
	var adopt request.CaijiAdopt
	c.ShouldBindJSON(&adopt)

	if len(adopt.Id) == 0 {
		response.FailWithMessage("ID 不能为空", c)
		return
	}

	err := caijiService.CaijiAdopt(adopt)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("操作成功", c)
}

// EditCaijiAdopt 修改认领的栏目
func (b *CaijiApi) EditCaijiAdopt(c *gin.Context) {
	var adopt request.CaijiAdopt
	c.ShouldBindJSON(&adopt)

	if len(adopt.Id) == 0 {
		response.FailWithMessage("ID 不能为空", c)
		return
	}
	if len(adopt.Typejobids) == 0 {
		response.FailWithMessage("所选栏目不能为空", c)
		return
	}

	if err := caijiService.EditCaijiAdopt(adopt); err != nil {
		response.FailWithMessage("修改认领栏目失败"+err.Error(), c)
		return
	}

	response.Ok(c)
}

// PushBackup 未认领列表里手动推送备用库
func (b *CaijiApi) PushBackup(c *gin.Context) {
	var ids []int
	if err := c.ShouldBindJSON(&ids); err != nil {
		response.FailWithMessage("参数解析失败", c)
		return
	}

	if err := caijiService.PushBackup(ids); err != nil {
		response.FailWithMessage("推送失败！"+err.Error(), c)
		return
	}
	response.Ok(c)
}

// DeleteBackup 删除备用库数据
func (b *CaijiApi) DeleteBackup(c *gin.Context) {
	var ids []int
	if err := c.ShouldBindJSON(&ids); err != nil {
		response.FailWithMessage("参数解析失败"+err.Error(), c)
		return
	}

	if err := caijiService.DelBackup(ids); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.Ok(c)
}

// BackupList 备用库文章列表
func (b *CaijiApi) BackupList(c *gin.Context) {
	var params request.CaijiList
	if err := c.ShouldBindJSON(&params); err != nil {
		response.FailWithMessage("参数解析失败"+err.Error(), c)
		return
	}

	list, total, err := caijiService.BackupList(params)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	var res []sysResponse.BackupListResponse
	if total > 0 {
		for _, v := range list {
			ndoeInfo, _ := caijiService.GetCaiNodeById(v.Nodeid)

			areaName := ""
			if v.Areaid > 0 && v.Cityid > 0 {
				areas := AreaService.GetArea(v.Areaid, v.Cityid)
				if len(areas) == 1 {
					areaName = areas[0].Name
				}
				if len(areas) == 2 {
					areaName += " " + areas[1].Name
				}

			} else if v.Areaid > 0 {
				areas := AreaService.GetAreaInfo(v.Areaid)
				areaName = areas.Name
			}

			typeName, catName, tagname := "", "", ""
			if v.Typejobid > 0 {
				catList := catService.GetParentCat(v.Typejobid)
				if len(catList) == 1 {
					typeName = catList[0].Name
				} else if len(catList) == 2 {
					typeName = catList[0].Name
					catName = catList[1].Name
				} else if len(catList) > 2 {
					typeName = catList[0].Name
					catName = catList[1].Name
					tagname = catList[2].Name
				}
			} else {
				typeJobs := strings.Split(v.Typejobids, ",")
				allCats := strings.Split(v.Allcatid, ",")
				allParent := strings.Split(v.Allparenttype, ",")
				for _, t := range typeJobs {
					tInt, _ := strconv.Atoi(t)
					cInfo := catService.GetCatInfoById(tInt)
					typeName += cInfo.Name + "|"
				}
				for _, ac := range allCats {
					if ac == "" {
						catName += "|"
					} else {
						tInt, _ := strconv.Atoi(ac)
						cInfo := catService.GetCatInfoById(tInt)
						catName += cInfo.Name + "|"
					}
				}
				for _, ac := range allParent {
					if ac == "" {
						tagname += "|"
					} else {
						tInt, _ := strconv.Atoi(ac)
						cInfo := catService.GetCatInfoById(tInt)
						tagname += cInfo.Name + "|"
					}
				}
				typeName = strings.Trim(typeName, "|")
				catName = strings.Trim(catName, "|")
				tagname = strings.Trim(tagname, "|")
			}
			typeName = strings.Trim(typeName, "|")
			catName = strings.Trim(catName, "|")
			tagname = strings.Trim(tagname, "|")

			res = append(res, sysResponse.BackupListResponse{CaijiBackup: v, Name: ndoeInfo.Name, AreaName: areaName, Typename: typeName, Catname: catName, Tagname: tagname})
		}
	}

	response.OkWithDetailed(response.PageResult{
		List:     res,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, "获取成功!", c)
}

// GetCaijiList 获取采集数据列表
func (b *CaijiApi) GetCaijiList(c *gin.Context) {
	var params request.CaijiList
	c.ShouldBindJSON(&params)

	pageInfo := params.PageInfo
	err := utils.Verify(pageInfo, utils.PageInfoVerify)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := caijiService.GetCaijiList(params)

	var res []sysResponse.CaijiListResponse
	if total > 0 {
		for _, v := range list {
			nodeInfo, _ := caijiService.GetCaiNodeById(v.Nodeid)

			areaName := ""
			if v.Areaid > 0 && v.Cityid > 0 {
				areas := AreaService.GetArea(v.Areaid, v.Cityid)
				if len(areas) == 1 {
					areaName = areas[0].Name
				}
				if len(areas) == 2 {
					areaName += " " + areas[1].Name
				}
			} else if v.Areaid > 0 {
				areas := AreaService.GetAreaInfo(v.Areaid)
				areaName = areas.Name
			}

			typeName, catName, tagname := "", "", ""
			if v.Typejobid > 0 {
				catList := catService.GetParentCat(v.Typejobid)
				if len(catList) == 1 {
					typeName = catList[0].Name
				} else if len(catList) == 2 {
					typeName = catList[0].Name
					catName = catList[1].Name
				} else if len(catList) > 2 {
					typeName = catList[0].Name
					catName = catList[1].Name
					tagname = catList[2].Name
				}
			} else {
				typeJobs := strings.Split(v.Typejobids, ",")
				allCats := strings.Split(v.Allcatid, ",")
				allParent := strings.Split(v.Allparenttype, ",")
				for _, t := range typeJobs {
					tInt, _ := strconv.Atoi(t)
					cInfo := catService.GetCatInfoById(tInt)
					typeName += cInfo.Name + "|"
				}
				for _, ac := range allCats {
					if ac == "" {
						catName += "|"
					} else {
						tInt, _ := strconv.Atoi(ac)
						cInfo := catService.GetCatInfoById(tInt)
						catName += cInfo.Name + "|"
					}
				}
				for _, ac := range allParent {
					if ac == "" {
						tagname += "|"
					} else {
						tInt, _ := strconv.Atoi(ac)
						cInfo := catService.GetCatInfoById(tInt)
						tagname += cInfo.Name + "|"
					}
				}
				typeName = strings.Trim(typeName, "|")
				catName = strings.Trim(catName, "|")
				tagname = strings.Trim(tagname, "|")
			}
			typeName = strings.Trim(typeName, "|")
			catName = strings.Trim(catName, "|")
			tagname = strings.Trim(tagname, "|")

			//查询coll_news_年_月表中allccid=v.id的最新值
			var requestArticle articleRequest.ArticleList
			// 将时间戳转换为 time.Time 类型
			tm := time.Unix(int64(v.Receive_time), 0)
			// 从 time.Time 类型中提取年和月，并格式化为字符串
			year := fmt.Sprintf("%04d", tm.Year())        // 四位数的年份
			month := fmt.Sprintf("%02d", int(tm.Month())) // 两位数的月份
			requestArticle.Month = month
			requestArticle.Year = year
			accIdStr := strconv.Itoa(v.Id)
			requestArticle.Allccid = accIdStr
			requestArticle.Desc = true
			requestArticle.OrderKey = "id"
			articleList, _, err := service.ServiceGroupApp.ArticleServiceGroup.ArticleService.GetList(requestArticle)
			//info, err := service.ServiceGroupApp.ArticleServiceGroup.ArticleService.GetArticleData(0, v.Id, year, month)
			if err == nil && len(articleList) > 0 {
				v.AttachmentType = articleList[0].AttachmentType
				v.AttachmentUrl = articleList[0].AttachmentUrl
			}
			webSiteName := nodeInfo.Name
			if nodeInfo.Nodeid == 34619 {
				webSiteName = v.OctopusWebsiteName
			}
			res = append(res, sysResponse.CaijiListResponse{SysCaijiList: v, Name: webSiteName, AreaName: areaName, Typename: typeName, Catname: catName, Tagname: tagname})
		}
	}

	response.OkWithDetailed(response.PageResult{
		List:     res,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功!", c)
}

func (b *CaijiApi) GetCaijiContent(c *gin.Context) {
	md5 := c.Query("urlMd5")
	fmt.Println(md5)

	content := caijiService.GetCaijiContent(md5)
	response.OkWithData(content, c)
}
