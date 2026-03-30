/*
@Time : 2023/9/26 16:32
@Author : yhb
@File : adopt_word
@Software: GoLand
*/
package request

type AdoptWord struct {
	SearchApiParams
	Id        int    `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	CatId     []int  `json:"catid"`
	Listorder int    `json:"listorder"`
}
