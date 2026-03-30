package response

import (
	"time"
)

type TimeStatList struct {
	Nodeid    int    `json:"nodeid"`
	Name      string `json:"name"`
	Date      string `json:"date"`
	Wait_time int    `json:"wait_time"`
}

type CountStatList struct {
	Nodeid     int       `json:"nodeid"`
	Name       string    `json:"name"`
	Date       string    `json:"date"`
	Fail       int       `json:"fail"`
	Info       string    `json:"info"`
	Url        string    `json:"url"`
	Updated_at time.Time `json:"updated_at"`
	Httpstatus int       `json:"httpstatus"`
}
