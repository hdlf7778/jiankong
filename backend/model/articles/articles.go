package articles

import (
	"time"
	"www.offcn.com/caiji/model/db"
)

type Article struct {
	Id                int     `json:"id" gorm:"type:mediumint(8) unsigned NOT NULL AUTO_INCREMENT"`
	Allccid           int     `json:"allccid" gorm:"type:mediumint(8) unsigned NOT NULL DEFAULT '0';comment:对应总编辑库id"`
	Typeid            int     `json:"typeid" gorm:"type:smallint(5) unsigned NOT NULL DEFAULT '0';comment:考试类型id 公务员呢等"`
	Catid             int     `json:"catid" gorm:"type:smallint(5) unsigned NOT NULL DEFAULT '0';comment:考试类型二级标签 招考 等"`
	Parent_type       int     `json:"parent_type" gorm:"type:smallint(5) unsigned NOT NULL DEFAULT '0';comment:考试栏目id 父类标签"`
	Child_type        int     `json:"child_type" gorm:"type:smallint(5) unsigned NOT NULL DEFAULT '0';comment:考试栏目id 父类标签"`
	Thumb             string  `json:"thumb" gorm:"type:varchar(500) NOT NULL DEFAULT '';comment:是否获取内容第1张图片作为标题图片"`
	Areaid            int     `json:"areaid" gorm:"type:smallint(5) unsigned NOT NULL DEFAULT '0';comment:地区id"`
	Cityid            int     `json:"cityid" gorm:"type:smallint(5) unsigned NOT NULL DEFAULT '0';comment:地市id"`
	County            int     `json:"county" gorm:"type:smallint(5) unsigned NOT NULL DEFAULT '0';comment:区县id"`
	Year              string  `json:"year" gorm:"type:char(4) NOT NULL;comment:年份"`
	Title             string  `json:"title" gorm:"type:varchar(180) NOT NULL DEFAULT '';comment:标题"`
	Brief             string  `json:"brief" gorm:"type:varchar(180) NOT NULL DEFAULT '';comment:简洁标题"`
	Keywords          string  `json:"keywords" gorm:"type:char(40) NOT NULL DEFAULT '';comment:关键字"`
	Description       string  `json:"description" gorm:"type:mediumtext NOT NULL;comment:描述"`
	Originaltitle     string  `json:"originaltitle" gorm:"type:varchar(180) NOT NULL DEFAULT '';comment:原文标题"`
	Url               string  `json:"url" gorm:"type:varchar(500) NOT NULL;comment:当前标题的url地址"`
	Status            int     `json:"status" gorm:"type:tinyint(1) unsigned NOT NULL DEFAULT '1';comment:发布状态"`
	Username          string  `json:"username" gorm:"type:char(60) NOT NULL;comment:发布人"`
	Inputtime         int     `json:"inputtime" gorm:"type:int(10) unsigned NOT NULL DEFAULT '0';comment:发布时间"`
	Updatetime        int     `json:"updatetime" gorm:"type:int(10) unsigned NOT NULL DEFAULT '0';comment:修改时间"`
	Receive_time      int     `json:"receive_time" gorm:"type:int(10) unsigned NOT NULL DEFAULT '0';comment:认领时间"`
	Add_time          int     `json:"add_time" gorm:"type:int(10) unsigned NOT NULL DEFAULT '0';comment:原站发布时间"`
	Receive_name      string  `json:"receive_name" gorm:"char(60) NOT NULL DEFAULT '';comment:认领人"`
	Ggtype            int     `json:"ggtype" gorm:"type:tinyint(1) unsigned NOT NULL DEFAULT '1';comment:公告类型1否2一般3重要"`
	Zkrsnum           int     `json:"zkrsnum" gorm:"type:mediumint(10) unsigned DEFAULT NULL;comment:招考人数数字"`
	Ybmsj_start       int     `json:"ybmsj_start" gorm:"type:int(10) DEFAULT NULL;comment:网上预报名开始时间"`
	Ybmsj_end         int     `json:"ybmsj_end" gorm:"type:int(10) DEFAULT NULL;comment:网上预报名结束时间"`
	Ybmsj_content     string  `json:"ybmsj_content" gorm:"type:varchar(255) DEFAULT NULL;comment:网上预报名时间解释"`
	Bmsj_start        int     `json:"bmsj_start" gorm:"type:int(10) DEFAULT NULL;comment:报名开始时间"`
	Bmsj_end          int     `json:"bmsj_end" gorm:"type:int(10) DEFAULT NULL;comment:报名结束时间"`
	Bmsj_content      string  `json:"bmsj_content" gorm:"type:varchar(255) DEFAULT NULL;comment:报名时间备注"`
	Jfqrsj_start      int     `json:"jfqrsj_start" gorm:"type:int(10) DEFAULT NULL;comment:缴费确认时间开始"`
	Jfqrsj_end        int     `json:"jfqrsj_end" gorm:"type:int(10) DEFAULT NULL;comment:缴费确认时间结束"`
	Jfqrsj_content    string  `json:"jfqrsj_content" gorm:"type:varchar(255) DEFAULT NULL;comment:缴费确认时间备注"`
	Zgscsj_start      int     `json:"zgscsj_start" gorm:"type:int(10) DEFAULT NULL;comment:资格审查时间开始"`
	Zgscsj_end        int     `json:"zgscsj_end" gorm:"type:int(10) DEFAULT NULL;comment:资格审查时间结束"`
	Zgscsj_content    string  `json:"zgscsj_content" gorm:"type:varchar(255) DEFAULT NULL;comment:资格审查时间备注"`
	Zkzdysj_start     int     `json:"zkzdysj_start" gorm:"type:int(10) DEFAULT NULL;comment:准考证打印时间"`
	Zkzdysj_end       int     `json:"zkzdysj_end" gorm:"type:int(10) DEFAULT NULL;comment:准考证打印时间"`
	Zkzdysj_content   string  `json:"zkzdysj_content" gorm:"type:varchar(255) DEFAULT NULL;comment:准考证打印时间备注"`
	Bssj_start        int     `json:"bssj_start" gorm:"type:int(10) DEFAULT NULL;comment:笔试时间开始"`
	Bssj_end          int     `json:"bssj_end" gorm:"type:int(10) DEFAULT NULL;comment:笔试时间结束"`
	Bssj_content      string  `json:"bssj_content" gorm:"type:varchar(255) DEFAULT NULL;comment:笔试时间备注"`
	Zwbmsj_start      int     `json:"zwbmsj_start" gorm:"type:int(10) DEFAULT NULL;comment:职位报名时间开始"`
	Zwbmsj_end        int     `json:"zwbmsj_end" gorm:"type:int(10) DEFAULT NULL;comment:职位报名时间结束"`
	Zwbmsj_content    string  `json:"zwbmsj_content" gorm:"type:varchar(255) DEFAULT NULL;comment:职位报名时间备注"`
	Bbmsj_start       int     `json:"bbmsj_start" gorm:"type:int(10) DEFAULT NULL;comment:补报名时间开始"`
	Bbmsj_end         int     `json:"bbmsj_end" gorm:"type:int(10) DEFAULT NULL;comment:补报名时间结束"`
	Bbmsj_content     string  `json:"bbmsj_content" gorm:"type:varchar(255) DEFAULT NULL;comment:补报名时间备注"`
	Mssj_start        int     `json:"mssj_start" gorm:"type:int(10) DEFAULT NULL;comment:面试时间开始"`
	Mssj_end          int     `json:"mssj_end" gorm:"type:int(10) DEFAULT NULL;comment:面试时间结束"`
	Mssj_content      string  `json:"mssj_content" gorm:"type:varchar(255) DEFAULT NULL;comment:面试时间备注"`
	Cjcxsj_start      int     `json:"cjcxsj_start" gorm:"type:int(10) DEFAULT NULL;comment:成绩查询时间开始"`
	Cjcxsj_end        int     `json:"cjcxsj_end" gorm:"type:int(10) DEFAULT NULL;comment:成绩查询时间结束"`
	Cjcxsj_content    string  `json:"cjcxsj_content" gorm:"type:varchar(255) DEFAULT NULL;comment:成绩查询时间备注"`
	Bsqrsj_start      int     `json:"bsqrsj_start" gorm:"type:int(10) DEFAULT NULL;comment:笔试确认时间开始"`
	Bsqrsj_end        int     `json:"bsqrsj_end" gorm:"type:int(10) DEFAULT NULL;comment:笔试确认时间结束"`
	Bsqrsj_content    string  `json:"bsqrsj_content" gorm:"type:varchar(255) DEFAULT NULL;comment:笔试确认时间备注"`
	Nbfiles           string  `json:"nbfiles" gorm:"type:mediumtext;comment:内部附件地址"`
	Meitiid           int     `json:"meitiid" gorm:"type:tinyint(1) DEFAULT '0';comment:媒体标识"`
	Bsnr_content      string  `json:"bsnr_content" gorm:"type:varchar(255) DEFAULT NULL;comment:事业单位笔试内容"`
	Bankid            int     `json:"bankid" gorm:"type:tinyint(3) DEFAULT '0';comment:银行"`
	Isschool          int     `json:"isschool" gorm:"type:tinyint(3) DEFAULT '0';comment:招聘"`
	Copyfrom          string  `json:"copyfrom" gorm:"type:varchar(255) DEFAULT NULL;comment:来源"`
	AttachmentType    db.JSON `gorm:"column:attachment_type;type:JSON;" json:"attachment_type"`
	AttachmentUrl     db.JSON `gorm:"column:attachment_url;type:JSON;" json:"attachment_url"`
	AttachmentUrlDeal db.JSON `gorm:"column:attachment_url_deal;type:JSON;" json:"attachment_url_deal"`
	AnalysisStatus    int     `gorm:"column:analysis_status;type:tinyint(3) DEFAULT '0';comment:解析状态，0:默认，没有提交解析 1:解析中 2:已解析" json:"analysis_status"`
	AnalysisContent   db.JSON `gorm:"column:analysis_content;type:JSON;" json:"analysis_content"`
}

type ArticleList struct {
	Id                      int     `json:"id"`
	Title                   string  `json:"title"`
	Allccid                 int     `json:"allccid"`
	Url                     string  `json:"url"`
	Typeid                  int     `json:"typeid"`
	Catid                   int     `json:"catid"`
	Parent_type             int     `json:"parent_type"`
	Child_type              int     `json:"child_type"`
	Areaid                  int     `json:"areaid"`
	Cityid                  int     `json:"cityid"`
	Year                    string  `json:"year"`
	Username                string  `json:"username"`
	Receive_name            string  `json:"receive_name"`
	Inputtime               int     `json:"inputtime"`
	Updatetime              int     `json:"updatetime"`
	Receive_time            int     `json:"receive_time"`
	AttachmentType          db.JSON `json:"attachment_type"`
	AttachmentUrl           db.JSON `json:"attachment_url"`
	AnalysisStatus          int     `json:"analysis_status"`
	AnalysisContent         db.JSON `json:"analysis_content"`
	OriginalAnalysisContent string  `json:"original_analysis_content"`
	AnnouncementId          int     `json:"announcement_id"`
	Add_time                int     `json:"add_time"`
	HasAttachment           bool    `json:"has_attachment" gorm:"-"`
}

type ArticleCount struct {
	Username string `json:"username"`
	Ggtype   int    `json:"ggtype"`
	Total    int    `json:"total"`
}

type ArticleAttachment struct {
	URL  string `json:"url"`
	Type string `json:"type"`
}

func (Article) TableName() string {
	suffix := time.Now().Format("2006_01")
	return "coll_news_" + suffix
}

func (Article) GetTableName(year, month string) string {
	return "coll_news_" + year + "_" + month
}
