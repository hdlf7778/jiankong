package utils

import (
	"github.com/PuerkitoBio/goquery"
	"strings"
)

func FirstUpper(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func FirstLower(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// FilterHtmlTag 过滤掉字符串中的html标签
func FilterHtmlTag(s string) string {
	r := strings.NewReader(s)
	doc, _ := goquery.NewDocumentFromReader(r)
	result := doc.Text()
	return result
}
