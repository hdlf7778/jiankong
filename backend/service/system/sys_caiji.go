package system

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/system"
	"www.offcn.com/caiji/model/system/request"
)

type CaijiService struct{}

// DeleteNode 删除网站配置
func (c *CaijiService) DeleteNode(nodeid int) error {
	var node system.SysNodeInfo
	node.Nodeid = nodeid
	db := global.GVA_DB.Model(&system.SysNodeInfo{})
	err := db.Where("nodeid = ?", nodeid).Delete(node).Error
	return err
}

func (c *CaijiService) UpdateShengData(data map[string]interface{}, id int) error {
	err := global.GVA_DB.Model(&system.SysCaijiList{}).Where("id = ?", id).Updates(data).Error
	return err
}

// DeleteNews 删除采集的文章
func (c *CaijiService) DeleteNews(ids []int) error {
	db := global.GVA_DB.Model(&system.SysCaijiList{})
	err := db.Where("id in ?", ids).Update("status", 1).Error
	return err
}

// SaveNodeInfo 更新抓取配置
func (c *CaijiService) SaveNodeInfo(param system.SysNodeInfo) error {
	err := global.GVA_DB.Save(param).Error
	return err
}

func (c *CaijiService) AddNode(param *system.SysNodeInfo) error {
	db := global.GVA_DB.Model(system.SysNodeInfo{})

	err := db.Create(param).Error
	return err
}

// GetCaiNodeById 根据ID获取网站配置信息
func (c *CaijiService) GetCaiNodeById(nodeid int) (caiji system.SysNodeInfo, err error) {
	db := global.GVA_DB.Model(&system.SysCaiji{})
	err = db.Where("nodeid = ?", nodeid).First(&caiji).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return system.SysNodeInfo{}, err
	}

	return caiji, nil
}

// GetTypeNameExist typename + name 是否存在
func (c *CaijiService) GetTypeNameExist(typename, name string) bool {
	db := global.GVA_DB.Model(&system.SysNodeInfo{})
	var node system.SysNodeInfo
	db.Where("typename = ?", typename).Where("name = ?", name).First(&node)
	if node.Nodeid == 0 {
		return false
	}
	return true
}

// GetCaijiNodeByNameSearch 通过网站名称模糊搜索网站信息
func (c *CaijiService) GetCaijiNodeByNameSearch(name string) (caiji []system.SysCaiji, err error) {
	db := global.GVA_DB.Model(&system.SysCaiji{})
	err = db.Where("name like ?", "%"+name+"%").Find(&caiji).Error
	return caiji, err
}

// GetAllNodeList 获取符合条件全部网站 用于数据导出
func (c *CaijiService) GetAllNodeList(info request.CaijiNode, selectFields ...string) (list []system.SysCaiji, err error) {

	db := global.GVA_DB.Model(&system.SysCaiji{})

	// 如果指定了 select 字段，则只查这些字段
	if len(selectFields) > 0 {
		db = db.Select(selectFields)
	}

	orderKey := info.OrderKey
	order := info.Desc

	if order {
		orderKey += " DESC"
	} else {
		orderKey += " ASC"
	}

	if len(info.Nodeid) > 0 {
		nodeid, _ := strconv.Atoi(info.Nodeid)
		db = db.Where("nodeid = ?", nodeid)
	}
	if info.Flag > 0 {
		db = db.Where("flag = ?", info.Flag)
	}
	if len(info.Name) > 0 {
		db = db.Where("name like ?", "%"+info.Name+"%")
	}
	if info.NodeStatus > -1 {
		db = db.Where("node_status = ?", strconv.Itoa(info.NodeStatus))
	}
	if info.HttpStatus > 0 {
		db = db.Where("httpstatus = ?", info.HttpStatus)
	}
	if info.Areaid > 0 {
		db = db.Where("areaid = ?", info.Areaid)
	}
	if info.Cityid > 0 {
		db = db.Where("cityid = ?", info.Cityid)
	}
	if info.Type > 0 {
		db = db.Where("sourcetype = ?", info.Type)
	}
	if info.LastDateStart > 0 {
		db = db.Where("lastdate >= ?", info.LastDateStart)
	}
	if info.LastDateEnd > 0 {
		db = db.Where("lastdate <= ?", info.LastDateEnd)
	}
	if info.AddTimeStart > 0 {
		db = db.Where("add_time >= ?", info.AddTimeStart)
	}
	if info.AddTimeEnd > 0 {
		db = db.Where("add_time <= ?", info.AddTimeEnd)
	}
	if info.AddUsername != "" {
		db = db.Where("add_username like ?", "%"+info.AddUsername+"%")
	}
	if info.Comment != "" {
		db = db.Where("comment like ?", "%"+info.Comment+"%")
	}

	var NodeList []system.SysCaiji
	err = db.Debug().Order(orderKey).Find(&NodeList).Error

	return NodeList, err
}

func (c *CaijiService) GetCaijiNodeList(info request.CaijiNode) (list []system.SysCaiji, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	orderKey := info.OrderKey
	order := info.Desc

	if order {
		orderKey += " DESC"
	} else {
		orderKey += " ASC"
	}
	db := global.GVA_DB.Model(&system.SysCaiji{})

	if len(info.Nodeid) > 0 {
		nodeid, _ := strconv.Atoi(info.Nodeid)
		db = db.Where("nodeid = ?", nodeid)
	}
	if info.Flag > 0 {
		db = db.Where("flag = ?", info.Flag)
	}
	if len(info.Name) > 0 {
		db = db.Where("name like ?", "%"+info.Name+"%")
	}
	if info.NodeStatus > -1 {
		db = db.Where("node_status = ?", strconv.Itoa(info.NodeStatus))
	}
	if info.HttpStatus > 0 {
		db = db.Where("httpstatus = ?", info.HttpStatus)
	}
	if info.Areaid > 0 {
		db = db.Where("areaid = ?", info.Areaid)
	}
	if info.Cityid > 0 {
		db = db.Where("cityid = ?", info.Cityid)
	}
	if info.Type > 0 {
		db = db.Where("sourcetype = ?", info.Type)
	}
	if info.LastDateStart > 0 {
		db = db.Where("lastdate >= ?", info.LastDateStart)
	}
	if info.LastDateEnd > 0 {
		db = db.Where("lastdate <= ?", info.LastDateEnd)
	}
	if info.AddTimeStart > 0 {
		db = db.Where("add_time >= ?", info.AddTimeStart)
	}
	if info.AddTimeEnd > 0 {
		db = db.Where("add_time <= ?", info.AddTimeEnd)
	}
	if info.AddUsername != "" {
		db = db.Where("add_username like ?", "%"+info.AddUsername+"%")
	}
	if info.Comment != "" {
		db = db.Where("comment like ?", "%"+info.Comment+"%")
	}

	var NodeList []system.SysCaiji
	err = db.Count(&total).Error
	if err != nil {
		fmt.Println(err)
		return
	}
	err = db.Order(orderKey).Limit(limit).Offset(offset).Find(&NodeList).Error

	return NodeList, total, err
}

// PushBackup 推送备用库
func (c *CaijiService) PushBackup(ids []int) error {
	var CaijiList []system.SysCaijiList
	if err := global.GVA_DB.Where("id in ?", ids).Find(&CaijiList).Error; err != nil {
		return err
	}

	var bList []system.CaijiBackup
	for _, v := range CaijiList {
		bList = append(bList, system.CaijiBackup{
			Title:         v.Title,
			Url:           v.Url,
			Time:          v.Time,
			Add_time:      v.Add_time,
			Url_md5:       v.Url_md5,
			Nodeid:        v.Nodeid,
			Typejobid:     v.Typejobid,
			Typejobids:    v.Typejobids,
			Allcatid:      v.Allcatid,
			Allparenttype: v.Allparenttype,
			Areaid:        v.Areaid,
			Cityid:        v.Cityid,
		})
	}
	if err := global.GVA_DB.Create(&bList).Error; err != nil {
		return err
	}

	if err := global.GVA_DB.Delete(&CaijiList).Error; err != nil {
		return err
	}
	return nil
}

// DelBackup 删除备用库数据
func (c *CaijiService) DelBackup(ids []int) error {
	err := global.GVA_DB.Delete(&[]system.CaijiBackup{}, "id in ?", ids).Error
	return err
}

// BackupList 备用库列表
func (c *CaijiService) BackupList(info request.CaijiList) (list []system.CaijiBackup, total int64, err error) {
	limit := info.PageSize
	Offset := info.PageSize * (info.Page - 1)
	orderKey := info.OrderKey
	order := info.Desc
	if order {
		//降序
		orderKey += " DESC"
	} else {
		orderKey += " ASC"
	}

	db := global.GVA_DB.Model(&system.CaijiBackup{})

	//标题搜索
	if len(info.Title) > 0 {
		db = db.Where("title like ?", "%"+info.Title+"%")
	}

	//网站名称搜索
	if len(info.Name) > 0 {
		nodes, err := c.GetCaijiNodeByNameSearch(info.Name)
		if err != nil {
			return nil, 0, err
		}

		var nodeids []int
		for _, n := range nodes {
			nodeids = append(nodeids, n.Nodeid)
		}
		db = db.Where("nodeid in ?", nodeids)
	}

	//采集开始时间
	if info.CaijiTimeStart > 0 {
		db = db.Where("time >= ?", info.CaijiTimeStart)
	}

	//采集结束时间
	if info.CaijiTimeEnd > 0 {
		db = db.Where("time <= ?", info.CaijiTimeEnd)
	}

	//省地区ID
	if len(info.Areaids) > 0 {
		var citys []int
		var provinces []int
		for _, area := range info.Areaids {
			if len(area) == 2 {
				citys = append(citys, area[1])
			} else {
				provinces = append(provinces, area[0])
			}
		}
		if len(citys) > 0 && len(provinces) > 0 {
			db.Where("areaid in ? or cityid in ?", provinces, citys)
		} else if len(provinces) > 0 {
			db.Where("areaid in ?", provinces)
		} else {
			db.Where("cityid in ?", citys)
		}
	}

	//考试类型
	if len(info.TypeJobId) > 0 {
		db = db.Where("typejobids in ?", info.TypeJobId)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err = db.Limit(limit).Offset(Offset).Order(orderKey).Find(&list).Error
	return list, total, err
}

// GetCaijiList 采集数据列表
func (c *CaijiService) GetCaijiList(info request.CaijiList) (list []system.SysCaijiList, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	orderKey := info.OrderKey
	order := info.Desc

	if order {
		orderKey += " DESC"
	} else {
		orderKey += " ASC"
	}
	db := global.GVA_DB.Model(&system.SysCaijiList{}).Where("status = 0")

	if len(info.Title) > 0 {
		db = db.Where("title like ?", "%"+info.Title+"%")
	}

	if len(info.Name) > 0 {
		nodes, err := c.GetCaijiNodeByNameSearch(info.Name)
		if err != nil {
			return nil, 0, err
		}

		var nodeids []int
		for _, n := range nodes {
			nodeids = append(nodeids, n.Nodeid)
		}
		db = db.Where("nodeid in ?", nodeids)
	}

	if info.CaijiTimeStart > 0 {
		db = db.Where("time >= ?", info.CaijiTimeStart)
	}

	if info.CaijiTimeEnd > 0 {
		db = db.Where("time <= ?", info.CaijiTimeEnd)
	}

	if info.PubTimeStart > 0 {
		db = db.Where("add_time >= ?", info.PubTimeStart)
	}

	if info.PubTimeEnd > 0 {
		db = db.Where("add_time <= ?", info.PubTimeEnd)
	}

	if info.RTimeStart > 0 {
		db = db.Where("receive_time >= ?", info.RTimeStart)
	}

	if info.RTimeEnd > 0 {
		db = db.Where("receive_time <= ?", info.RTimeEnd)
	}

	if len(info.Areaids) > 0 {
		var citys []int
		var provinces []int
		for _, area := range info.Areaids {
			if len(area) == 2 {
				citys = append(citys, area[1])
			} else {
				provinces = append(provinces, area[0])
			}
		}

		if len(citys) > 0 && len(provinces) > 0 {
			db = db.Where("areaid in ? or cityid in ?", provinces, citys)
		} else if len(provinces) > 0 {
			db = db.Where("areaid in ?", provinces)
		} else {
			db = db.Where("cityid in ?", citys)
		}
	}

	if info.IsPublish > 0 {
		info.IsPublish--
		db = db.Where("is_publish = ?", info.IsPublish)
	}

	if info.PublishName != "" {
		db = db.Where("publish_name = ?", info.PublishName)
	}

	if info.ReceiveName != "" {
		db = db.Where("receive_name = ?", info.ReceiveName)
	}

	if len(info.TypeJobId) > 0 {
		db = db.Where("typejobids in ?", info.TypeJobId)
	}

	if info.Disuse == 1 {
		db = db.Where("is_disabled = ?", info.Disuse)
		if info.DisabledName != "" {
			db = db.Where("disabled_name like ?", info.DisabledName+"%")
		}
	} else {
		db = db.Where("is_receive = ?", info.Adopt).Where("is_disabled = 0")
	}

	var CaijiList []system.SysCaijiList
	err = db.Count(&total).Error
	if err != nil {
		fmt.Println(err)
		return
	}
	err = db.Order(orderKey).Limit(limit).Offset(offset).Find(&CaijiList).Error

	return CaijiList, total, err
}

func (c *CaijiService) GetCaijiContent(urlMd5 string) (content system.CaijiContent) {
	global.GVA_DB.Where("url_md5 = ?", urlMd5).First(&content)
	return
}

// EditCaijiAdopt 修改采集的认领
func (c *CaijiService) EditCaijiAdopt(adopts request.CaijiAdopt) error {
	db := global.GVA_DB.Model(&system.SysCaijiList{})
	cs := &CatService{}
	typeJobIds, allCatid, allParent := "", "", ""
	for _, cat := range adopts.Typejobids {
		catInfos := cs.GetParentCat(cat)
		if len(catInfos) == 0 {
			return errors.New("栏目信息错误")
		}
		if len(catInfos) == 1 {
			typeJobIds += strconv.Itoa(catInfos[0].Id) + ","
		} else if len(catInfos) == 2 {
			typeJobIds += strconv.Itoa(catInfos[0].Id) + ","
			allCatid += strconv.Itoa(catInfos[1].Id) + ","
		} else {
			typeJobIds += strconv.Itoa(catInfos[0].Id) + ","
			allCatid += strconv.Itoa(catInfos[1].Id) + ","
			allParent += strconv.Itoa(catInfos[2].Id) + ","
		}
	}
	typeJobIds = strings.Trim(typeJobIds, ",")
	allCatid = strings.Trim(allCatid, ",")
	allParent = strings.Trim(allParent, ",")
	updateData := make(map[string]interface{})
	updateData["typejobids"] = typeJobIds
	updateData["allcatid"] = allCatid
	updateData["allparenttype"] = allParent

	if err := db.Where("id in ?", adopts.Id).Updates(updateData).Error; err != nil {
		return err
	}
	return nil
}

// CaijiRecovery 已弃用列表的恢复
func (c *CaijiService) CaijiRecovery(ids []int) error {
	return global.GVA_DB.Model(&system.SysCaijiList{}).Where("id in ?", ids).Update("is_receive", 0).Update("is_disabled", 0).Error
}

// CaijiAdopt 认领和取消认领
func (c *CaijiService) CaijiAdopt(adopts request.CaijiAdopt) error {
	db := global.GVA_DB.Model(&system.SysCaijiList{})

	if adopts.Disuse == 1 {
		if err := db.Where("id in ?", adopts.Id).Update("is_disabled", 1).Update("disabled_name", adopts.DisuseUser).Error; err != nil {
			return err
		}
	} else if adopts.Adopt == 0 {
		if err := db.Where("id in ?", adopts.Id).Update("is_receive", 0).Error; err != nil {
			return err
		}
	} else {
		cs := &CatService{}
		typeJobIds, allCatid, allParent := "", "", ""
		for _, cat := range adopts.Typejobids {
			catInfos := cs.GetParentCat(cat)
			if len(catInfos) == 0 {
				return errors.New("该栏目不存在")
			}
			if len(catInfos) == 1 {
				typeJobIds += strconv.Itoa(catInfos[0].Id) + ","
			} else if len(catInfos) == 2 {
				typeJobIds += strconv.Itoa(catInfos[0].Id) + ","
				allCatid += strconv.Itoa(catInfos[1].Id) + ","
			} else {
				typeJobIds += strconv.Itoa(catInfos[0].Id) + ","
				allCatid += strconv.Itoa(catInfos[1].Id) + ","
				allParent += strconv.Itoa(catInfos[2].Id) + ","
			}
		}
		typeJobIds = strings.Trim(typeJobIds, ",")
		allCatid = strings.Trim(allCatid, ",")
		allParent = strings.Trim(allParent, ",")

		updateData := make(map[string]interface{})
		updateData["is_receive"] = adopts.Adopt
		updateData["receive_name"] = adopts.AdoptUser
		updateData["receive_time"] = adopts.AdoptTime
		updateData["typejobids"] = typeJobIds
		updateData["allcatid"] = allCatid
		updateData["allparenttype"] = allParent

		if err := db.Where("id in ?", adopts.Id).Updates(updateData).Error; err != nil {
			return err
		}
	}

	return nil
}

func (c *CaijiService) UpdateFenxiao(data map[string]interface{}, id int) error {
	db := global.GVA_DB.Model(&system.Fenxiao{})
	err := db.Where("id = ?", id).Updates(data).Error
	return err
}

func (c *CaijiService) UpdateFenxiaoByUrl(data map[string]interface{}, url string) error {
	db := global.GVA_DB.Model(&system.Fenxiao{})
	err := db.Where("url = ?", url).Updates(data).Error
	return err
}
