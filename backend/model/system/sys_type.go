package system

type Type struct {
	Id           int    `json:"id"`
	Name         string `json:"name"`
	Add_username string `json:"add_username"`
	Add_time     int    `json:"add_time"`
	Sort         int    `json:"sort"`
	Disabled     int    `json:"disabled"`
}

func (t Type) TableName() string {
	return "type_job"
}
