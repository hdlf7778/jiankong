package system

type Area struct {
	Areaid       int    `json:"areaid"`
	Name         string `json:"name"`
	Parentid     int    `json:"parentid"`
	Child        int    `json:"child"`
	Table_prefix string `json:"table_prefix"`
	Citycode     string `json:"citycode"`
	Disabled     int    `json:"disabled"`
	Sort         int    `json:"sort"`
	Arrchildid   string `json:"arrchildid"`
}

func (Area) TableName() string {
	return "area"
}
