package prompt

import (
	"time"
)

type PromptExeRecord struct {
	Id        uint32    `gorm:"column:id;primary_key;AUTO_INCREMENT;NOT NULL"`
	PromptId  uint32    `gorm:"column:prompt_id;NOT NULL;comment:'提示词id'"`
	Year      uint32    `gorm:"column:year;default:0;NOT NULL;comment:'年份'"`
	Mouth     uint32    `gorm:"column:mouth;default:0;NOT NULL;comment:'月份'"`
	CreatedAt time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP;NOT NULL;comment:'执行时间'"`
	UpdatedAt time.Time `gorm:"column:updated_at;default:CURRENT_TIMESTAMP;NOT NULL;comment:'执行更新时间'"`
	Status    uint8     `gorm:"column:status;NOT NULL;comment:'执行状态：0 未执行 1:已执行'"`
	Creator   string    `gorm:"column:creator;default:;NOT NULL;comment:'执行人'"`
}

func (p *PromptExeRecord) TableName() string {
	return "prompt_exe_record"
}
