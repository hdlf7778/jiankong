package attachment

type Attachment struct {
	Aid      int    `json:"aid" gorm:"primaryKey"`
	Filename string `json:"filename"`
	Biaoqian string `json:"biaoqian"`
	Downtime int    `json:"downtime"`
	Addtime  int    `json:"addtime"`
	Username string `json:"username"`
	Filepath string `json:"filepath"`
	Isdel    int    `json:"isdel"`
	Filenote string `json:"filenote"`
}

func (Attachment) TableName() string {
	return "fujian"
}
