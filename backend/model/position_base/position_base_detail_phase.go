package position_base

import "time"

type PositionBaseDetailPhase struct {
	PositionBaseDetailId uint32    `gorm:"column:position_base_detail_id;primaryKey;autoIncrement:false;not null;comment:'position_base_detail表的主键id'"`
	PhaseData            string    `gorm:"column:phase_data;type:json;default:null;comment:'大模型解析数据'"`
	FinalPhaseData       string    `gorm:"column:final_phase_data;type:json;default:null;comment:'业务调整结果'"`
	CreatedAt            time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP;not null;comment:'创建时间'"`
	UpdatedAt            time.Time `gorm:"column:updated_at;default:CURRENT_TIMESTAMP;not null;onUpdate:CURRENT_TIMESTAMP;comment:'更新时间'"`
	PhaseStatus          int       `gorm:"column:phase_status;not null;default:0;comment:'0:未解析 1:解析中 2:解析完成 3:修改完成'"`
	Status               int       `gorm:"column:status;not null;default:0;comment:'0:合法状态 1:删除状态'"`
	PushStatus           int       `gorm:"column:push_status;not null;default:1;comment:'1:未推送 2:已推送'"`
}

func (p *PositionBaseDetailPhase) TableName() string {
	return "position_base_detail_phase"
}
