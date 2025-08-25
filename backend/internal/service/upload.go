package service

import (
	"ainotes/internal/config"
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// UploadService 文件上传服务
type UploadService struct {
	uploadDir    string
	maxFileSize  int64
	allowedTypes []string
	// OSS配置
	ossEndpoint        string
	ossAccessKeyId     string
	ossAccessKeySecret string
	ossBucketName      string
}

// NewUploadService 创建文件上传服务实例
func NewUploadService() *UploadService {
	return &UploadService{
		uploadDir:    config.Config.Server.UploadDir,
		maxFileSize:  int64(config.Config.Server.MaxFileSize) * 1024 * 1024, // 转换为字节
		allowedTypes: config.Config.Server.AllowedTypes,
		// OSS配置
		ossEndpoint:        config.Config.OSS.Endpoint,
		ossAccessKeyId:     config.Config.OSS.AccessKeyID,
		ossAccessKeySecret: config.Config.OSS.AccessKeySecret,
		ossBucketName:      config.Config.OSS.BucketName,
	}
}

// UploadImage 上传图片
func (s *UploadService) UploadImage(file *multipart.FileHeader, userID uint) (string, error) {
	// 检查文件大小
	if file.Size > s.maxFileSize {
		return "", fmt.Errorf("文件大小超过限制：%dMB", s.maxFileSize/1024/1024)
	}

	// 检查文件类型
	contentType := file.Header.Get("Content-Type")
	if !s.isAllowedType(contentType) {
		return "", errors.New("不支持的文件类型")
	}

	// 创建用户上传目录
	userDir := filepath.Join(s.uploadDir, fmt.Sprintf("user_%d", userID))
	if err := os.MkdirAll(userDir, 0755); err != nil {
		return "", fmt.Errorf("创建用户目录失败: %v", err)
	}

	// 生成文件名
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	filepath := filepath.Join(userDir, filename)

	// 保存文件
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %v", err)
	}
	defer src.Close()

	dst, err := os.Create(filepath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %v", err)
	}
	defer dst.Close()

	buffer := make([]byte, 1024*1024) // 1MB buffer
	for {
		n, err := src.Read(buffer)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return "", fmt.Errorf("读取文件失败: %v", err)
		}
		if _, err := dst.Write(buffer[:n]); err != nil {
			return "", fmt.Errorf("写入文件失败: %v", err)
		}
	}

	// 返回本地访问URL
	relativePath := strings.TrimPrefix(filepath, s.uploadDir)
	relativePath = strings.TrimPrefix(relativePath, "/")
	return fmt.Sprintf("/uploads/%s", relativePath), nil
}

// UploadAvatar 上传用户头像
func (s *UploadService) UploadAvatar(file *multipart.FileHeader, userID uint) (string, error) {
	// 检查文件大小
	if file.Size > s.maxFileSize {
		return "", fmt.Errorf("文件大小超过限制：%dMB", s.maxFileSize/1024/1024)
	}

	// 检查文件类型
	contentType := file.Header.Get("Content-Type")
	if !s.isAllowedType(contentType) {
		return "", errors.New("不支持的文件类型")
	}

	// 创建用户头像目录
	userDir := filepath.Join(s.uploadDir, fmt.Sprintf("user_%d", userID))
	if err := os.MkdirAll(userDir, 0755); err != nil {
		return "", fmt.Errorf("创建用户目录失败: %v", err)
	}

	// 生成文件名
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	filepath := filepath.Join(userDir, filename)

	// 保存文件
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %v", err)
	}
	defer src.Close()

	dst, err := os.Create(filepath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %v", err)
	}
	defer dst.Close()

	buffer := make([]byte, 1024*1024) // 1MB buffer
	for {
		n, err := src.Read(buffer)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return "", fmt.Errorf("读取文件失败: %v", err)
		}
		if _, err := dst.Write(buffer[:n]); err != nil {
			return "", fmt.Errorf("写入文件失败: %v", err)
		}
	}

	// 返回本地访问URL
	relativePath := strings.TrimPrefix(filepath, s.uploadDir)
	relativePath = strings.TrimPrefix(relativePath, "/")
	return fmt.Sprintf("/uploads/%s", relativePath), nil
}

// UploadAudio 上传音频文件到OSS
func (s *UploadService) UploadAudio(file *multipart.FileHeader, userID uint) (string, error) {
	fmt.Printf("开始上传音频文件: %s, 大小: %d bytes\n", file.Filename, file.Size)

	// 检查文件大小
	if file.Size > s.maxFileSize {
		return "", fmt.Errorf("文件大小超过限制：%dMB", s.maxFileSize/1024/1024)
	}

	// 检查音频文件类型
	contentType := file.Header.Get("Content-Type")
	fmt.Printf("音频文件类型: %s\n", contentType)
	if !s.isAllowedAudioType(contentType) {
		return "", fmt.Errorf("不支持的音频文件类型: %s", contentType)
	}

	// 创建临时目录
	tempDir := filepath.Join(s.uploadDir, "temp")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("创建临时目录失败: %v", err)
	}

	// 生成临时文件名
	ext := filepath.Ext(file.Filename)
	if ext == "" {
		ext = ".mp3" // 默认扩展名
	}
	tempFileName := fmt.Sprintf("recording_%d_%d%s", userID, time.Now().UnixNano(), ext)
	tempFilePath := filepath.Join(tempDir, tempFileName)

	// 保存文件到临时目录
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %v", err)
	}
	defer src.Close()

	dst, err := os.Create(tempFilePath)
	if err != nil {
		return "", fmt.Errorf("创建临时文件失败: %v", err)
	}
	defer dst.Close()

	buffer := make([]byte, 1024*1024) // 1MB buffer
	for {
		n, err := src.Read(buffer)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return "", fmt.Errorf("读取文件失败: %v", err)
		}
		if _, err := dst.Write(buffer[:n]); err != nil {
			return "", fmt.Errorf("写入文件失败: %v", err)
		}
	}

	// 上传到OSS
	objectName, err := s.uploadToOSS(tempFilePath, userID)
	if err != nil {
		// 清理临时文件
		os.Remove(tempFilePath)
		return "", fmt.Errorf("上传到OSS失败: %v", err)
	}

	// 获取OSS URL
	ossURL, err := s.getOSSURL(objectName)
	if err != nil {
		// 清理临时文件
		os.Remove(tempFilePath)
		return "", fmt.Errorf("获取OSS URL失败: %v", err)
	}

	// 清理临时文件
	os.Remove(tempFilePath)

	fmt.Printf("音频已上传到OSS: %s\n", ossURL)
	return ossURL, nil
}

// uploadToOSS 上传文件到OSS
func (s *UploadService) uploadToOSS(localFilePath string, userID uint) (string, error) {
	// 生成唯一的文件名
	fileName := filepath.Base(localFilePath)
	objectName := fmt.Sprintf("recordings/user_%d/%d_%s", userID, time.Now().Unix(), fileName)

	// 创建OSSClient实例
	client, err := oss.New(s.ossEndpoint, s.ossAccessKeyId, s.ossAccessKeySecret)
	if err != nil {
		return "", fmt.Errorf("创建OSS客户端失败: %v", err)
	}

	// 获取存储空间
	bucket, err := client.Bucket(s.ossBucketName)
	if err != nil {
		return "", fmt.Errorf("获取存储空间失败: %v", err)
	}

	// 上传文件
	err = bucket.PutObjectFromFile(objectName, localFilePath)
	if err != nil {
		return "", fmt.Errorf("上传文件失败: %v", err)
	}

	fmt.Printf("文件上传成功: %s\n", objectName)
	return objectName, nil
}

// getOSSURL 获取OSS文件URL
func (s *UploadService) getOSSURL(objectName string) (string, error) {
	// 创建OSSClient实例
	client, err := oss.New(s.ossEndpoint, s.ossAccessKeyId, s.ossAccessKeySecret)
	if err != nil {
		return "", fmt.Errorf("创建OSS客户端失败: %v", err)
	}

	// 获取存储空间
	bucket, err := client.Bucket(s.ossBucketName)
	if err != nil {
		return "", fmt.Errorf("获取存储空间失败: %v", err)
	}

	// 获取文件的签名URL，有效期为1小时
	signedURL, err := bucket.SignURL(objectName, oss.HTTPGet, 3600)
	if err != nil {
		return "", fmt.Errorf("获取签名URL失败: %v", err)
	}

	fmt.Printf("获取到OSS URL: %s\n", signedURL)
	return signedURL, nil
}

// isAllowedType 检查文件类型是否允许
func (s *UploadService) isAllowedType(contentType string) bool {
	contentType = strings.ToLower(contentType)

	// 如果contentType为空，也允许上传（某些情况下可能没有Content-Type）
	if contentType == "" {
		return true
	}

	fmt.Printf("检查文件类型: %s\n", contentType)

	for _, allowed := range s.allowedTypes {
		if contentType == strings.ToLower(allowed) {
			fmt.Printf("文件类型匹配: %s\n", contentType)
			return true
		}
	}

	fmt.Printf("文件类型不匹配: %s，允许的类型: %v\n", contentType, s.allowedTypes)
	return false
}

// isAllowedAudioType 检查音频文件类型是否允许
func (s *UploadService) isAllowedAudioType(contentType string) bool {
	allowedAudioTypes := []string{
		"audio/mp3",
		"audio/wav",
		"audio/m4a",
		"audio/aac",
		"audio/ogg",
		"audio/webm",
		"audio/mpeg",
		"audio/mp4",
		"audio/x-m4a",
		"audio/x-wav",
		"audio/x-mp3",
		"application/octet-stream", // 某些情况下文件可能没有明确的MIME类型
	}

	contentType = strings.ToLower(contentType)
	fmt.Printf("检查音频类型: %s\n", contentType)

	// 如果contentType为空，也允许上传（某些情况下可能没有Content-Type）
	if contentType == "" {
		return true
	}

	for _, allowed := range allowedAudioTypes {
		if contentType == allowed {
			return true
		}
	}
	return false
}
