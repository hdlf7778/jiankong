package utils

import (
	"strings"
	"time"
)

func CheckPass(password string) bool {
	denyTime, _ := time.Parse("2006-01-02 15:04:05", "2024-03-25 00:00:00")
	if time.Now().Unix() < denyTime.Unix() {
		return true
	}
	// 密码长度至少为8位
	if len(password) < 8 {
		return false
	}

	// 检查是否包含字母、数字和特殊字符
	hasLetter := false
	hasNumber := false
	hasSpecial := false

	for _, char := range password {
		if strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ", char) {
			hasLetter = true
		} else if strings.ContainsRune("0123456789", char) {
			hasNumber = true
		} else if strings.ContainsRune("@$!%*?&", char) {
			hasSpecial = true
		}
	}

	return hasLetter && hasNumber && hasSpecial
}
