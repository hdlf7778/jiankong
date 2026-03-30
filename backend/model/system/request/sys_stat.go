package request

type TimeStat struct {
	SearchApiParams
	Date   string `json:"date"`
	Nodeid int    `json:"nodeid"`
}

type CountStat struct {
	SearchApiParams
	Date       string `json:"date"`
	Nodeid     int    `json:"nodeid"`
	Httpstatus int    `json:"httpstatus"`
}
