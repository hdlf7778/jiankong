package request

type KeywordList struct {
	SearchApiParams
	Typeid   int    `json:"typeid"`
	Catid    int    `json:"catid"`
	Keywords string `json:"keywords"`
}

type KeywordSearch struct {
	Areaid int `json:"areaid"`
	Typeid int `json:"typeid"`
	Catid  int `json:"catid"`
}
