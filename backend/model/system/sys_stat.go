package system

import "time"

type TimeStat struct {
	Id        int
	Nodeid    int
	Wait_time int
	Date      string
}

func (TimeStat) TableName() string {
	return "time_stat"
}

type CountStat struct {
	Id         int
	Nodeid     int
	Fail       int
	Info       string
	Date       string
	Updated_at time.Time
}

func (CountStat) TableName() string {
	return "count_stat"
}
