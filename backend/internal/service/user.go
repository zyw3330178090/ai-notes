package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ainotes/internal/config"
	"ainotes/internal/model"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type UserService struct {
	db                *gorm.DB
	uploadService     *UploadService
	nicknameGenerator *NicknameGenerator
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{
		db:                db,
		uploadService:     NewUploadService(),
		nicknameGenerator: NewNicknameGenerator(),
	}
}

// WeChatLoginRequest 微信登录请求
type WeChatLoginRequest struct {
	Code     string `json:"code" binding:"required"`
	Username string `json:"username"`
	Avatar   string `json:"avatar"`
}

// WeChatLoginResponse 微信登录响应
type WeChatLoginResponse struct {
	Token string     `json:"token"`
	User  model.User `json:"user"`
}

// WeChatLogin 微信登录
func (s *UserService) WeChatLogin(req *WeChatLoginRequest) (*WeChatLoginResponse, error) {
	// 调用微信API获取openid和session_key
	url := fmt.Sprintf("https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		config.Config.WeChat.AppID,
		config.Config.WeChat.Secret,
		req.Code)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("调用微信API失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取微信API响应失败: %v", err)
	}

	var result struct {
		OpenID     string `json:"openid"`
		SessionKey string `json:"session_key"`
		ErrCode    int    `json:"errcode"`
		ErrMsg     string `json:"errmsg"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析微信API响应失败: %v", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("微信API错误: %s", result.ErrMsg)
	}

	// 检查用户是否存在
	var user model.User
	var isNewUser bool
	if err := s.db.Where("openid = ?", result.OpenID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 为新用户生成昵称
			username := req.Username
			if username == "" {
				username = s.nicknameGenerator.GenerateUniqueNickname(s.db)
			}

			// 创建新用户
			user = model.User{
				OpenID:   result.OpenID,
				Username: username,
				Avatar:   req.Avatar,
			}
			if err := s.db.Create(&user).Error; err != nil {
				return nil, fmt.Errorf("创建用户失败: %v", err)
			}
			isNewUser = true
		} else {
			return nil, fmt.Errorf("查询用户失败: %v", err)
		}
	} else {
		// 现有用户：检查是否需要更新信息
		needUpdate := false

		// 如果用户没有昵称，生成一个
		if user.Username == "" {
			if req.Username != "" {
				user.Username = req.Username
			} else {
				user.Username = s.nicknameGenerator.GenerateUniqueNickname(s.db)
			}
			needUpdate = true
		}

		// 如果用户没有头像，使用微信头像
		if user.Avatar == "" && req.Avatar != "" {
			user.Avatar = req.Avatar
			needUpdate = true
		}

		// 只有在需要更新时才保存
		if needUpdate {
			if err := s.db.Save(&user).Error; err != nil {
				return nil, fmt.Errorf("更新用户信息失败: %v", err)
			}
		}
	}

	// 为新用户创建默认分类
	if isNewUser {
		if err := s.createDefaultCategory(user.ID); err != nil {
			// 记录错误但不影响登录流程
			fmt.Printf("为新用户创建默认分类失败: %v\n", err)
		}
	}

	// 生成JWT token
	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &WeChatLoginResponse{
		Token: token,
		User:  user,
	}, nil
}

// GetUserByID 根据ID获取用户信息
func (s *UserService) GetUserByID(id uint) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}
	return &user, nil
}

// UpdateUserProfileRequest 更新用户信息请求
type UpdateUserProfileRequest struct {
	Username     string `json:"username"`
	Avatar       string `json:"avatar"`
	AIBackground string `json:"ai_background"`
}

// UpdateUserProfile 更新用户信息
func (s *UserService) UpdateUserProfile(userID uint, req *UpdateUserProfileRequest) error {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return err
	}
	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.AIBackground != "" {
		user.AIBackground = req.AIBackground
	}
	return s.db.Save(&user).Error
}

// UpdateUserAvatar 更新用户头像
func (s *UserService) UpdateUserAvatar(userID uint, file *multipart.FileHeader) (string, error) {
	// 获取用户当前头像信息
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return "", fmt.Errorf("获取用户信息失败: %v", err)
	}

	// 上传新头像到本地存储
	avatarURL, err := s.uploadService.UploadAvatar(file, userID)
	if err != nil {
		return "", fmt.Errorf("上传头像失败: %v", err)
	}

	// 更新用户头像
	if err := s.db.Model(&model.User{}).Where("id = ?", userID).Update("avatar", avatarURL).Error; err != nil {
		return "", fmt.Errorf("更新用户头像失败: %v", err)
	}

	// 删除旧头像文件
	if user.Avatar != "" {
		s.deleteOldAvatar(user.Avatar)
	}

	return avatarURL, nil
}

// deleteOldAvatar 删除旧头像文件
func (s *UserService) deleteOldAvatar(avatarURL string) {
	if avatarURL == "" {
		return
	}

	fmt.Printf("准备删除旧头像: %s\n", avatarURL)

	var relativePath string

	// 处理不同格式的头像URL
	if strings.HasPrefix(avatarURL, "http://localhost:8080/uploads/") {
		// 完整URL格式: http://localhost:8080/uploads/user_123/1234567890.jpg
		relativePath = strings.TrimPrefix(avatarURL, "http://localhost:8080/uploads/")
	} else if strings.HasPrefix(avatarURL, "/uploads/") {
		// 相对路径格式: /uploads/user_123/1234567890.jpg
		relativePath = strings.TrimPrefix(avatarURL, "/uploads/")
	} else {
		fmt.Printf("头像URL格式不正确: %s\n", avatarURL)
		return
	}

	// 使用配置中的上传目录路径
	filePath := filepath.Join(s.uploadService.uploadDir, relativePath)

	fmt.Printf("计算的文件路径: %s\n", filePath)

	// 检查文件是否存在
	if _, err := os.Stat(filePath); err == nil {
		// 文件存在，删除它
		if err := os.Remove(filePath); err != nil {
			fmt.Printf("删除旧头像文件失败: %s, 错误: %v\n", filePath, err)
		} else {
			fmt.Printf("成功删除旧头像文件: %s\n", filePath)
		}
	} else {
		fmt.Printf("文件不存在，无法删除: %s, 错误: %v\n", filePath, err)
	}
}

// generateToken 生成JWT token
func (s *UserService) generateToken(userID uint) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Duration(config.Config.JWT.Expire) * time.Second).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.Config.JWT.Secret))
}

// createDefaultCategory 为新用户创建默认分类
func (s *UserService) createDefaultCategory(userID uint) error {
	// 检查用户是否已有分类
	var count int64
	if err := s.db.Model(&model.Category{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return fmt.Errorf("检查用户分类失败: %v", err)
	}

	// 如果用户已有分类，不需要创建默认分类
	if count > 0 {
		return nil
	}

	// 创建默认分类
	defaultCategory := &model.Category{
		Name:   "默认分类",
		UserID: userID,
	}

	if err := s.db.Create(defaultCategory).Error; err != nil {
		return fmt.Errorf("创建默认分类失败: %v", err)
	}

	return nil
}
