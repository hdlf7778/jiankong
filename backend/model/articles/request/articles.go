package request

import (
	"www.offcn.com/caiji/model/articles"
	"www.offcn.com/caiji/model/system/request"
)

type Article struct {
	articles.Article
	Content          string   `json:"content"`
	Add_introduce    bool     `json:"add_introduce"`
	Introcude_length int      `json:"introcude_length"`
	Shengid          int      `json:"shengid"`
	TableYear        string   `json:"table_year"`
	TableMonth       string   `json:"table_month"`
	CatMulti         [][]int  `json:"cat_multi"`
	Attachments      []string `json:"attachments"`
}

type ArticleList struct {
	request.SearchApiParams
	Year                    string   `json:"year"`
	Month                   string   `json:"month"`
	StartTime               int      `json:"caijiTimeStart"`
	EndTime                 int      `json:"caijiTimeEnd"`
	Title                   string   `json:"title"`
	TypeId                  int      `json:"typeid"`
	CatId                   int      `json:"catid"`
	ChildType               int      `json:"child_type"`
	ParentType              int      `json:"parent_type"`
	AreaId                  int      `json:"areaid"`
	CityId                  int      `json:"cityid"`
	County                  int      `json:"county"`
	Username                string   `json:"username"`
	GGType                  int      `json:"gg_type"`
	AttachmentTypes         []string `json:"attachment_types"`
	Allccid                 string   `json:"allccid"`
	Id                      int      `json:"id"`
	AnalysisStatus          int      `json:"analysis_status"`            //解析状态
	AnalysisContentNotEmpty bool     `json:"analysis_content_not_empty"` // 是否查询 analysis_content 不为空的记录
	HasAttachment           int      `json:"has_attachment"`              // 附件筛选：0-全部(默认) 1-有附件 2-无附件
	// 其他字段保持不变...
	Months        []string `json:"months"`          // 离散的月份列表，例如 ["2024-01", "2024-03", "2024-05"]
	RangeOrderKey string   `json:"range_order_key"` // 排序字段，例如 "inputtime"
	RangeDesc     bool     `json:"range_desc"`      // 是否降序排列，true 为降序，false 为升序
}

type ArticleDel struct {
	Ids   []int  `json:"ids"`
	Year  string `json:"year"`
	Month string `json:"month"`
}

type ArticleCount struct {
	Year      string `json:"year"`
	Month     string `json:"month"`
	StartTime int    `json:"start_time"`
	EndTime   int    `json:"end_time"`
}

type DownloadArticleAttachment struct {
	Ym string `json:"y_m"`
}

type UploadArticleList struct {
	request.SearchApiParams
	Year            string `json:"year"`
	Month           string `json:"month"`
	Endpoint        string `json:"endPoint"`
	BucketName      string `json:"bucketName"`
	AccessKeyId     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	SecurityToken   string `json:"securityToken"`
}

type Analysis struct {
	Year  string `json:"year"`
	Month string `json:"month"`
	Ids   []int  `json:"ids"`
}
