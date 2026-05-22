package oss

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"logic-grpc-service/config"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

var bucket *oss.Bucket

func Init(cfg *config.OSSConfig) error {
	endpoint := cfg.Endpoint
	if !strings.HasPrefix(endpoint, "https://") && !strings.HasPrefix(endpoint, "http://") {
		endpoint = "https://" + endpoint
	}
	client, err := oss.New(endpoint, cfg.AccessKey, cfg.SecretKey)
	if err != nil {
		return fmt.Errorf("oss client: %w", err)
	}
	bucket, err = client.Bucket(cfg.Bucket)
	if err != nil {
		return fmt.Errorf("oss bucket: %w", err)
	}
	return nil
}

func GenerateUploadURL(objectKey string, expireSec int64) (string, error) {
	if bucket == nil {
		return "", fmt.Errorf("oss not initialized")
	}
	return bucket.SignURL(objectKey, oss.HTTPPut, expireSec)
}

func GenerateDownloadURL(objectKey string, expireSec int64) (string, error) {
	if bucket == nil {
		return "", fmt.Errorf("oss not initialized")
	}
	return bucket.SignURL(objectKey, oss.HTTPGet, expireSec)
}

func ReadFirstBytes(objectKey string, n int64) ([]byte, error) {
	if bucket == nil {
		return nil, fmt.Errorf("oss not initialized")
	}
	body, err := bucket.GetObject(objectKey, oss.Range(0, n-1))
	if err != nil {
		return nil, err
	}
	defer body.Close()
	return io.ReadAll(body)
}

func ReadFullObject(objectKey string) ([]byte, error) {
	if bucket == nil {
		return nil, fmt.Errorf("oss not initialized")
	}
	body, err := bucket.GetObject(objectKey)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	return io.ReadAll(body)
}

var allowedExts = map[string]bool{".pdf": true, ".doc": true, ".docx": true}

var magicBytes = map[string][]byte{
	".pdf":  {0x25, 0x50, 0x44, 0x46},
	".doc":  {0xD0, 0xCF, 0x11, 0xE0},
	".docx": {0x50, 0x4B, 0x03, 0x04},
}

func ValidateExtension(fileName string) error {
	ext := strings.ToLower(filepath.Ext(fileName))
	if !allowedExts[ext] {
		return fmt.Errorf("仅支持 PDF/DOC/DOCX 格式，当前文件后缀: %s", ext)
	}
	return nil
}

func ValidateFileHeader(ext string, header []byte) error {
	expected, ok := magicBytes[ext]
	if !ok {
		return fmt.Errorf("不支持的格式: %s", ext)
	}
	if len(header) < len(expected) {
		return fmt.Errorf("文件头长度不足")
	}
	if !bytes.Equal(header[:len(expected)], expected) {
		return fmt.Errorf("文件头校验失败，文件后缀与内容不匹配")
	}
	return nil
}

func GenerateOSSKey(userID int64, fileName string) string {
	ext := filepath.Ext(fileName)
	return fmt.Sprintf("resumes-%d-%d%s", userID, time.Now().UnixNano(), ext)
}
