package cos

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Uploader COS 上传器接口
// 实际使用时替换为腾讯云 COS SDK 实现
type Uploader interface {
	Upload(ctx context.Context, file io.Reader, key string) (string, error)
	Delete(ctx context.Context, key string) error
	GetURL(key string) string
}

// LocalUploader 本地文件上传器 (开发环境用)
type LocalUploader struct {
	UploadDir string
	CDNDomain string
}

// NewLocalUploader 创建本地上传器
func NewLocalUploader(uploadDir, cdnDomain string) *LocalUploader {
	os.MkdirAll(uploadDir, 0755)
	return &LocalUploader{
		UploadDir: uploadDir,
		CDNDomain: cdnDomain,
	}
}

// Upload 上传文件到本地
func (u *LocalUploader) Upload(ctx context.Context, file io.Reader, key string) (string, error) {
	fullPath := filepath.Join(u.UploadDir, key)
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("创建目录失败: %w", err)
	}

	f, err := os.Create(fullPath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, file); err != nil {
		return "", fmt.Errorf("写入文件失败: %w", err)
	}

	if u.CDNDomain != "" {
		return u.CDNDomain + "/" + key, nil
	}
	return "/" + key, nil
}

// Delete 删除本地文件
func (u *LocalUploader) Delete(ctx context.Context, key string) error {
	fullPath := filepath.Join(u.UploadDir, key)
	return os.Remove(fullPath)
}

// GetURL 获取文件访问 URL
func (u *LocalUploader) GetURL(key string) string {
	if u.CDNDomain != "" {
		return u.CDNDomain + "/" + key
	}
	return "/" + key
}

// COSUploader 腾讯云 COS 上传器
// TODO: 接入腾讯云 COS SDK 后替换此实现
type COSUploader struct {
	Bucket    string
	Region    string
	SecretID  string
	SecretKey string
	CDNDomain string
}

// NewCOSUploader 创建 COS 上传器
func NewCOSUploader(bucket, region, secretID, secretKey, cdnDomain string) *COSUploader {
	return &COSUploader{
		Bucket:    bucket,
		Region:    region,
		SecretID:  secretID,
		SecretKey: secretKey,
		CDNDomain: cdnDomain,
	}
}

// Upload 上传到 COS (TODO: 使用 SDK 实现)
func (u *COSUploader) Upload(ctx context.Context, file io.Reader, key string) (string, error) {
	// TODO: 使用腾讯云 COS Go SDK 实现
	// import "github.com/tencentyun/cos-go-sdk-v5"
	return "", fmt.Errorf("COS SDK 尚未集成, 请使用 LocalUploader")
}

// Delete 删除 COS 文件
func (u *COSUploader) Delete(ctx context.Context, key string) error {
	// TODO: 使用腾讯云 COS Go SDK 实现
	return fmt.Errorf("COS SDK 尚未集成")
}

// GetURL 获取 CDN URL
func (u *COSUploader) GetURL(key string) string {
	if u.CDNDomain != "" {
		return u.CDNDomain + "/" + key
	}
	return fmt.Sprintf("https://%s.cos.%s.myqcloud.com/%s", u.Bucket, u.Region, key)
}

// GenerateKey 生成上传文件路径
func GenerateKey(prefix, filename string) string {
	ext := filepath.Ext(filename)
	timestamp := time.Now().Format("20060102")
	// 使用时间戳+随机数避免冲突
	randomStr := fmt.Sprintf("%d", time.Now().UnixNano())
	name := strings.TrimSuffix(filename, ext)
	return fmt.Sprintf("%s/%s/%s_%s%s", prefix, timestamp, name, randomStr, ext)
}
