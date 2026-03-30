package prompt

import (
	"www.offcn.com/caiji/model/db"
)

// PromptManagement
type PromptManagement struct {
	Id          uint32      `gorm:"column:id;primary_key;AUTO_INCREMENT;NOT NULL" json:"id"`
	Type        uint32      `gorm:"column:type;NOT NULL;comment:'提示词类型 1:公告 2:职位'" json:"type"`
	Content     string      `gorm:"column:content;NOT NULL;comment:'提示词'" json:"content"`
	ExamType    uint32      `gorm:"column:exam_type;default:0;NOT NULL;comment:'考试类型'" json:"exam_type"`
	Date        db.JSON     `gorm:"column:date;default:NULL;comment:'时间'" json:"date"`
	Num         uint32      `gorm:"column:num;NOT NULL;comment:'1: 10条 2:100条 3 全部'" json:"num"`
	Creator     string      `gorm:"column:creator;default:;NOT NULL;comment:'创建人'" json:"creator"`
	CreatedAt   db.Datetime `gorm:"column:created_at;default:CURRENT_TIMESTAMP;NOT NULL;comment:'创建时间'" json:"created_at"`
	UpdatedAt   db.Datetime `gorm:"column:updated_at;default:CURRENT_TIMESTAMP;NOT NULL;comment:'更新时间'" json:"updated_at"`
	Status      uint32      `gorm:"column:status;default:0;NOT NULL;comment:'0:正常 1:删除 '" json:"status"`
	PhaseStatus uint32      `gorm:"column:phase_status;default:1;NOT NULL;comment:'解析状态 1 :未解析2: 解析中 3:已解析'" json:"phase_status"`
	DbStatus    uint32      `gorm:"column:db_status;default:1;NOT NULL;comment:'入库状态 1:未入库 2:入库中 3: 执行入库 4:入库完成'" json:"db_status"`
}

// TableName 表名
func (p *PromptManagement) TableName() string {
	return "prompt_management"
}
