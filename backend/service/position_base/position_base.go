package position_base

import (
	"fmt"
	"gorm.io/gorm"
	"www.offcn.com/caiji/global"
)

type PositionBaseDetailPhaseService struct{}

// UpdatePhaseDataByID 根据 position_base_detail_id 更新 phase_data
func (s *PositionBaseDetailPhaseService) UpdatePhaseDataById(id uint32, phaseData string) error {
	// 构造更新条件
	updateData := map[string]interface{}{
		"phase_data":   phaseData,
		"phase_status": 3,
	}

	// 生成 SQL 语句
	sql := global.GVA_DB.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Table("position_base_detail_phase").
			Where("position_base_detail_id = ?", id).
			Updates(updateData)
	})
	fmt.Println("Generated SQL:", sql) // 打印 SQL

	// 执行更新操作
	err := global.GVA_DB.Table("position_base_detail_phase").
		Where("position_base_detail_id = ?", id).
		Updates(updateData).Error

	return err
}
