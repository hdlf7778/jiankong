package system

type Cat struct {
	Id    int    `json:"id" gorm:"primarykey"`
	Pid   int    `json:"pid"`
	Name  string `json:"name"`
	Tid   int    `json:"tid"`
	Ordid int    `json:"ordid"`
	Pro   string `json:"pro"`
}

type CatTree struct {
	Cat
	Children []CatTree `json:"children"`
}

func (Cat) TableName() string {
	return "type_menu"
}
