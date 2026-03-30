/*
@Time : 2023/9/27 17:06
@Author : yhb
@File : adopt_word
@Software: GoLand
*/
package response

import "www.offcn.com/caiji/model/system"

type AdoptWord struct {
	system.AdoptWord
	CatName string `json:"cat_name"`
}
