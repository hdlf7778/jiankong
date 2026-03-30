/*
@Time : 2023/9/7 11:50
@Author : yhb
@File : sys_disuse
@Software: GoLand
*/
package system

type DisUseKeyword struct {
	Id        int    `json:"id"`
	Keywords  string `json:"keywords"`
	Username  string `json:"username"`
	Inputtime int    `json:"inputtime"`
}

func (DisUseKeyword) TableName() string {
	return "searchword"
}
