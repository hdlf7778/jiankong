package response

import "www.offcn.com/caiji/model/articles"

type List struct {
	articles.ArticleList
	TypeName   string `json:"typename"`
	CatName    string `json:"catname"`
	ParentName string `json:"parent_name"`
	ChildName  string `json:"child_name"`
	AreaName   string `json:"area_name"`
	CityName   string `json:"city_name"`
}

type Info struct {
	articles.Article
	Content string `json:"content"`
}
