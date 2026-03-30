package announcement_detail

import (
	"www.offcn.com/caiji/model/db"
)

// AnnouncementDetail 表结构对应
type AnnouncementDetail struct {
	Id             uint64      `gorm:"column:id;primary_key;AUTO_INCREMENT;NOT NULL" json:"id"`
	AnnouncementId uint32      `gorm:"column:announcement_id;default:0;comment:'公告的id'" json:"announcement_id"`
	Title          string      `gorm:"column:title;default:;NOT NULL;comment:'公告的标题'" json:"title"`
	CreatedAt      db.Datetime `gorm:"column:created_at;default:CURRENT_TIMESTAMP;NOT NULL" json:"created_at"`
	UpdatedAt      db.Datetime `gorm:"column:update_at;default:CURRENT_TIMESTAMP;NOT NULL" json:"updated_at"`
	Status         uint32      `gorm:"column:status;default:0;NOT NULL" json:"status"`
}

type AnnouncementDetailWithExtra struct {
	AnnouncementDetail
	Year         string `gorm:"column:year;default:;NOT NULL;comment:'年份'" json:"year"`
	TypeId       uint32 `gorm:"column:type_id;default:0;NOT NULL;comment:'考试类型id 公务员呢等'" json:"type_id"`
	TypeName     string `gorm:"column:type_name;default:;NOT NULL;comment:'考试类型名称 公务员呢等'" json:"type_name"`
	InputTime    uint32 `gorm:"column:inputtime;default:0;NOT NULL;comment:'发布时间'" json:"inputtime"`
	InputTimeStr string `gorm:"column:inputtime_str;default:;NOT NULL;comment:'发布日期'" json:"inputtime_str"`
	Url          string `gorm:"column:url;default:;NOT NULL;comment:'公告原文链接'" json:"url"`
	ReleaseDate  string `gorm:"column:release_date;default:;NOT NULL;comment:'发布日期'" json:"release_date"`
}

// TableName 表名
func (a *AnnouncementDetail) TableName() string {
	return "announcement_detail"
}
