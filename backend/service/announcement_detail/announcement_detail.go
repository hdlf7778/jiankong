package announcement_detail

import (
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/announcement_detail"
)

type AnnouncementDetailService struct{}

func (a *AnnouncementDetailService) List(condition map[string]interface{}, page, pageSize int) (err error, total int64, info []announcement_detail.AnnouncementDetail) {

	db := global.GVA_DB.Model(&announcement_detail.AnnouncementDetail{})

	if val, ok := condition["id"]; ok {
		db = db.Where("id = ?", val)
	}
	if val, ok := condition["announcement_id"]; ok {
		db = db.Where("announcement_id = ?", val)
	}
	if val, ok := condition["title_like"]; ok {
		db = db.Where("title LIKE ?", "%"+val.(string)+"%")
	}
	if val, ok := condition["status"]; ok {
		switch v := val.(type) {
		case []int:
			db = db.Where("status IN ?", v)
		default:
			db = db.Where("status = ?", v)
		}
	}
	// 添加倒序排序
	db = db.Order("announcement_id DESC")
	var list []announcement_detail.AnnouncementDetail
	db.Count(&total)
	err = db.Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error
	return err, total, list
}
