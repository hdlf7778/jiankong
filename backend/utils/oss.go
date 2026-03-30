package utils

import (
	"fmt"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"time"
)

type Attachment struct {
	URL  string `json:"url"`
	Type string `json:"type"`
}

type OSSCredential struct {
	AccessKeyId     string
	AccessKeySecret string
	SecurityToken   string
	Expiration      time.Time
}

func CreateOSSClientWithTempCredentials(endpoint, bucketName string, cred OSSCredential) (*oss.Bucket, error) {
	client, err := oss.New(endpoint, cred.AccessKeyId, cred.AccessKeySecret,
		oss.SecurityToken(cred.SecurityToken)) // 使用SecurityToken选项
	if err != nil {
		return nil, fmt.Errorf("failed to create OSS client: %v", err)
	}

	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to get bucket: %v", err)
	}

	return bucket, nil
}

func UploadFileToOSS(bucket *oss.Bucket, filePath, objectName string, endpoint string) (string, error) {
	err := bucket.PutObjectFromFile(objectName, filePath)
	if err != nil {
		return "", fmt.Errorf("failed to upload file: %v", err)
	}

	// 手动构建对象的URL
	url := fmt.Sprintf("https://%s.%s/%s", bucket.BucketName, endpoint, objectName)
	return url, nil
}
