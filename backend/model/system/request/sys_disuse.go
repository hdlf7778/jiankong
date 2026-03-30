/*
@Time : 2023/9/7 10:09
@Author : yhb
@File : sys_disuse
@Software: GoLand
*/
package request

type DisUseSearch struct {
	SearchApiParams
	Name string `json:"name"`
}
