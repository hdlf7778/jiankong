package articles

import "time"

type Content struct {
	Id             int    `json:"id" gorm:"index;type:mediumint(8) unsigned DEFAULT '0'"`
	Content        string `json:"content" gorm:"type:mediumtext;comment:内容"`
	Paginationtype int    `json:"paginationtype" gorm:"type:tinyint(1) unsigned NOT NULL DEFAULT '0';comment:分页 0不分页1自动分页2手动分页"`
	Maxcharperpage int    `json:"maxcharperpage" gorn:"type:mediumint(8) unsigned NOT NULL DEFAULT '0';comment:自动分页 字数"`
	Copyfrom       string `json:"copyfrom" gorm:"type:varchar(100) NOT NULL DEFAULT '';comment:来源"`
}

func (Content) TableName() string {
	suffix := time.Now().Format("2006_01")
	return "coll_news_data_" + suffix
}

func (Content) GetTableName(year, month string) string {
	return "coll_news_data_" + year + "_" + month
}
