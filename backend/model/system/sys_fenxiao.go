package system

type Fenxiao struct {
	Id         int
	Isexist    int
	Cjaddtime  int
	Cjaddyear  int
	Cjaddmonth int
}

func (Fenxiao) TableName() string {
	return "fenxiao"
}
