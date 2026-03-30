package system

import (
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/system"
	"www.offcn.com/caiji/model/system/request"
	"www.offcn.com/caiji/model/system/response"
)

type StatService struct {
}

// GetTimeStatList 获取抓取消耗时间
func (s *StatService) GetTimeStatList(info request.TimeStat) (interface{}, int64, error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	orderKey := info.OrderKey
	order := info.Desc

	if order {
		orderKey += " DESC"
	} else {
		orderKey += " ASC"
	}

	db := global.GVA_DB.Model(&system.TimeStat{})
	if len(info.Date) > 0 {
		db = db.Where("date = ?", info.Date)
	} else {
		orderKey = "date DESC, " + orderKey
	}
	if info.Nodeid > 0 {
		db = db.Where("nodeid = ?", info.Nodeid)
	}

	total := int64(0)
	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	var stat []system.TimeStat
	err = db.Order(orderKey).Limit(limit).Offset(offset).Find(&stat).Error
	if err != nil {
		return nil, 0, err
	}

	var list []response.TimeStatList
	var node CaijiService
	if len(stat) > 0 {
		for _, v := range stat {
			nodeInfo, _ := node.GetCaiNodeById(v.Nodeid)
			list = append(list, response.TimeStatList{Nodeid: v.Nodeid, Name: nodeInfo.Name, Date: v.Date, Wait_time: v.Wait_time})
		}
	}
	return list, total, nil
}

func (s *StatService) GetCountStatList(info request.CountStat) (interface{}, int64, error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	orderKey := info.OrderKey
	order := info.Desc

	if order {
		orderKey += " DESC"
	} else {
		orderKey += " ASC"
	}

	db := global.GVA_DB.Model(&system.CountStat{})
	if len(info.Date) > 0 {
		db = db.Where("date = ?", info.Date)
	}
	if info.Nodeid > 0 {
		db = db.Where("count_stat.nodeid = ?", info.Nodeid)
	}
	if info.Httpstatus > 0 {
		db = db.Where("httpstatus = ?", info.Httpstatus)
	}

	total := int64(0)
	err := db.Joins("left join all_collection_node on count_stat.nodeid=all_collection_node.nodeid").Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	var stat []response.CountStatList
	err = db.Select("count_stat.*,all_collection_node.name,all_collection_node.httpstatus,all_collection_node.urlpage as url").Order(orderKey).Limit(limit).Offset(offset).Find(&stat).Error
	if err != nil {
		return nil, 0, err
	}

	return stat, total, nil
}
