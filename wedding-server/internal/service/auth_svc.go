package service

import (
	"context"
	"errors"
	"fmt"

	"wedding-server/internal/pkg/jwt"
	"wedding-server/internal/repository"
)

var (
	// ErrInvalidCode 无效的微信授权码
	ErrInvalidCode = errors.New("无效的授权码")
	// ErrUserNotFound 用户不存在
	ErrUserNotFound = errors.New("用户不存在")
	// ErrInvalidToken 无效的token
	ErrInvalidToken = errors.New("无效的token")
)

// AuthService 认证服务
type AuthService struct {
	repos *repository.MySQLRepos
}

// NewAuthService 创建认证服务
func NewAuthService(repos *repository.MySQLRepos) *AuthService {
	return &AuthService{repos: repos}
}

// WxLoginResult 微信登录结果
type WxLoginResult struct {
	UserID       int64  `json:"user_id"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	IsNewUser    bool   `json:"is_new_user"`
}

// WxLogin 微信登录
func (s *AuthService) WxLogin(ctx context.Context, code string) (*WxLoginResult, error) {
	if code == "" {
		return nil, ErrInvalidCode
	}

	// 调用微信接口获取openid (使用mock)
	openID, err := s.mockWxCode2Session(code)
	if err != nil {
		return nil, err
	}

	// 查找或创建用户
	user, err := s.repos.User.GetByOpenID(ctx, openID)
	if err != nil {
		// 用户不存在，创建新用户
		isNew, createErr := s.createUserIfNotExists(ctx, openID)
		if createErr != nil {
			return nil, createErr
		}
		if isNew {
			user, _ = s.repos.User.GetByOpenID(ctx, openID)
		}
	}

	if user == nil {
		return nil, ErrUserNotFound
	}

	// 生成JWT token
	tokenPair, err := jwt.GenerateToken(user.ID, user.OpenID)
	if err != nil {
		return nil, fmt.Errorf("生成token失败: %w", err)
	}

	isNewUser := user.NickName == "" && user.AvatarURL == ""

	return &WxLoginResult{
		UserID:       user.ID,
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
		IsNewUser:    isNewUser,
	}, nil
}

// createUserIfNotExists 如果用户不存在则创建
func (s *AuthService) createUserIfNotExists(ctx context.Context, openID string) (bool, error) {
	_, err := s.repos.User.GetByOpenID(ctx, openID)
	if err == nil {
		return false, nil // 用户已存在
	}

	// 创建新用户
	params := &repository.UserCreateParams{
		OpenID:   openID,
		NickName: fmt.Sprintf("用户%d", len(openID)%10000),
	}
	_, err = s.repos.User.Create(ctx, params)
	if err != nil {
		return false, fmt.Errorf("创建用户失败: %w", err)
	}
	return true, nil
}

// RefreshToken 刷新token
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*WxLoginResult, error) {
	if refreshToken == "" {
		return nil, ErrInvalidToken
	}

	// 解析refresh token
	claims, err := jwt.ParseToken(refreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// 获取用户信息
	user, err := s.repos.User.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// 生成新的token对
	tokenPair, err := jwt.GenerateToken(user.ID, user.OpenID)
	if err != nil {
		return nil, fmt.Errorf("生成token失败: %w", err)
	}

	return &WxLoginResult{
		UserID:       user.ID,
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
		IsNewUser:    false,
	}, nil
}

// mockWxCode2Session 模拟微信code2session接口
func (s *AuthService) mockWxCode2Session(code string) (string, error) {
	// TODO: 后续接入真实微信API
	// 模拟返回openid (实际场景中应该调用微信接口)
	if code == "" || code == "invalid" {
		return "", ErrInvalidCode
	}
	// 生成一个假的openid，实际应该调用微信接口
	return fmt.Sprintf("mock_openid_%s", code), nil
}

// GetUserInfo 获取用户信息（通过token）
func (s *AuthService) GetUserInfo(ctx context.Context, token string) (*repository.UserRow, error) {
	claims, err := jwt.ParseToken(token)
	if err != nil {
		return nil, ErrInvalidToken
	}

	user, err := s.repos.User.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}
