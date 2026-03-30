package system

type KeywordList struct {
	Id       int    `json:"id"`
	Typeid   int    `json:"typeid"`
	Catid    int    `json:"catid"`
	Keywords string `json:"keywords"`
}

func (KeywordList) TableName() string {
	return "keywordgl"
}
