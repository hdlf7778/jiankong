package attachment

type Path struct {
	Id       int    `json:"id"`
	Aid      int    `json:"aid"`
	Filepath string `json:"filepath"`
}

func (Path) TableName() string {
	return "fujianpath"
}
