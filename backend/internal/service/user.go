package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"ainotes/internal/config"
	"ainotes/internal/model"

	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type UserService struct {
	db            *gorm.DB
	uploadService *UploadService
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{
		db:            db,
		uploadService: NewUploadService(),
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
	if err := s.db.Where("openid = ?", result.OpenID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 创建新用户，使用微信信息
			user = model.User{
				OpenID:   result.OpenID,
				Username: req.Username,
				Avatar:   req.Avatar,
			}
			if err := s.db.Create(&user).Error; err != nil {
				return nil, fmt.Errorf("创建用户失败: %v", err)
			}
		} else {
			return nil, fmt.Errorf("查询用户失败: %v", err)
		}
	} else {
		// 现有用户：只有在用户信息为空时才使用微信信息更新
		needUpdate := false
		if user.Username == "" && req.Username != "" {
			user.Username = req.Username
			needUpdate = true
		}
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
	Username string `json:"username"`
	Avatar   string `json:"avatar"`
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
	return s.db.Save(&user).Error
}

// UpdateUserAvatar 更新用户头像
func (s *UserService) UpdateUserAvatar(userID uint, file *multipart.FileHeader) (string, error) {
	// 上传头像到本地存储
	avatarURL, err := s.uploadService.UploadAvatar(file, userID)
	if err != nil {
		return "", fmt.Errorf("上传头像失败: %v", err)
	}

	// 更新用户头像
	if err := s.db.Model(&model.User{}).Where("id = ?", userID).Update("avatar", avatarURL).Error; err != nil {
		return "", fmt.Errorf("更新用户头像失败: %v", err)
	}

	return avatarURL, nil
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
