package prompt

import (
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/prompt"
)

type PromptService struct{}

func (t *PromptService) Insert(info []prompt.PromptManagement) (err error) {
	err = global.GVA_DB.Create(&info).Error
	return err
}

func (t *PromptService) Update(condition map[string]interface{}, update map[string]interface{}) (err error) {
	if len(condition) == 0 || len(update) == 0 {
		return
	}
	err = global.GVA_DB.Model(&prompt.PromptManagement{}).Where(condition).Updates(update).Error
	return err
}

func (t *PromptService) List(condition map[string]interface{}, page, pageSize int) (err error, total int64, info []prompt.PromptManagement) {

	info = make([]prompt.PromptManagement, 0)
	db := global.GVA_DB.Model(&prompt.PromptManagement{})
	if len(condition) > 0 {
		db = db.Where(condition)
	}
	err = db.Count(&total).Error
	if err != nil {
		return
	}
	offset := (page - 1) * pageSize
	err = db.Order("id desc").Offset(offset).Limit(pageSize).Find(&info).Error
	return err, total, info
}

func (t *PromptService) InsertExec(info []prompt.PromptExeRecord) (err error) {
	err = global.GVA_DB.Create(&info).Error
	return err
}
