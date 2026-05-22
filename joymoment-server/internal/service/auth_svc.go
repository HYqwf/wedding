package service

import (
	"context"
	"errors"
	"fmt"

	"joymoment-server/internal/pkg/jwt"
	"joymoment-server/internal/pkg/wechat"
	"joymoment-server/internal/repository"
)

var (
	// ErrInvalidCode 无效的微信授权码
	ErrInvalidCode = errors.New("无效的授权码")
	// ErrUserNotFound 用户不存在
	ErrUserNotFound = errors.New("用户不存在")
	// ErrInvalidToken 无效的token
	ErrInvalidToken = errors.New("无效的token")
	// ErrWxAPIFailed 微信API调用失败
	ErrWxAPIFailed = errors.New("微信API调用失败")
)

// AuthService 认证服务
type AuthService struct {
	repos    *repository.MySQLRepos
	wxClient *wechat.Client
}

// NewAuthService 创建认证服务
func NewAuthService(repos *repository.MySQLRepos, wxClient *wechat.Client) *AuthService {
	return &AuthService{
		repos:    repos,
		wxClient: wxClient,
	}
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
// 流程: 微信小程序前端获取 code -> 后端通过 code 调用微信 API 获取 openid -> 创建/查找用户 -> 生成 JWT
func (s *AuthService) WxLogin(ctx context.Context, code string) (*WxLoginResult, error) {
	if code == "" {
		return nil, ErrInvalidCode
	}

	// 调用微信接口获取 openid 和 unionid
	openID, unionID, err := s.callWxCode2Session(code)
	if err != nil {
		return nil, err
	}

	// 查找或创建用户
	user, isNew, err := s.getOrCreateUser(ctx, openID, unionID)
	if err != nil {
		return nil, err
	}

	// 生成 JWT token
	tokenPair, err := jwt.GenerateToken(user.ID, user.OpenID)
	if err != nil {
		return nil, fmt.Errorf("生成token失败: %w", err)
	}

	return &WxLoginResult{
		UserID:       user.ID,
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresIn:    tokenPair.ExpiresIn,
		IsNewUser:    isNew,
	}, nil
}

// callWxCode2Session 调用微信 code2session 接口
func (s *AuthService) callWxCode2Session(code string) (openID, unionID string, err error) {
	if s.wxClient == nil {
		return "", "", ErrWxAPIFailed
	}

	resp, err := s.wxClient.Code2Session(context.Background(), code)
	if err != nil {
		return "", "", fmt.Errorf("%w: %v", ErrWxAPIFailed, err)
	}

	return resp.OpenID, resp.UnionID, nil
}

// getOrCreateUser 获取或创建用户
func (s *AuthService) getOrCreateUser(ctx context.Context, openID, unionID string) (*repository.UserRow, bool, error) {
	// 尝试查找已存在的用户（按 openID）
	user, err := s.repos.User.GetByOpenID(ctx, openID)
	if err == nil && user != nil {
		// 用户已存在，更新 unionid（如有必要）
		if unionID != "" && (!user.UnionID.Valid || user.UnionID.String != unionID) {
			_ = s.repos.User.UpdateUnionID(ctx, user.ID, unionID)
			user.UnionID.String = unionID
			user.UnionID.Valid = true
		}
		return user, false, nil
	}

	// 用户不存在，创建新用户
	nickname := fmt.Sprintf("用户%d", len(openID)%10000)
	params := &repository.UserCreateParams{
		OpenID:   openID,
		UnionID:  unionID,
		NickName: nickname,
	}

	userID, err := s.repos.User.Create(ctx, params)
	if err != nil {
		return nil, false, fmt.Errorf("创建用户失败: %w", err)
	}

	// 重新获取用户信息
	user, err = s.repos.User.GetByID(ctx, userID)
	if err != nil {
		return nil, false, fmt.Errorf("获取用户信息失败: %w", err)
	}

	return user, true, nil
}

// RefreshToken 刷新token
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*WxLoginResult, error) {
	if refreshToken == "" {
		return nil, ErrInvalidToken
	}

	// 解析 refresh token
	claims, err := jwt.ParseToken(refreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// 获取用户信息
	user, err := s.repos.User.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// 生成新的 token 对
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

// GetUserInfo 获取用户信息（通过 token）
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
