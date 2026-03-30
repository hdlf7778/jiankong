package request

type CountPub struct {
	Year      string `json:"year"`
	Month     string `json:"month"`
	StartTime int    `json:"start_time"`
	EndTime   int    `json:"end_time"`
}
