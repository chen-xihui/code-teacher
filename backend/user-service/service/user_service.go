package service

import (
	"code-teacher/backend/user-service/config"
	migration "code-teacher/backend/user-service/database/migrations"
	"errors"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserService 用户服务
type UserService struct {
	db     *gorm.DB
	config *config.Config
	// 内存存储，当数据库不可用时使用
	users  map[uint]*migration.User
	mutex  sync.Mutex
	nextID uint
}

// NewUserService 创建新的用户服务
func NewUserService(db *gorm.DB, cfg *config.Config) *UserService {
	return &UserService{
		db:     db,
		config: cfg,
		users:  make(map[uint]*migration.User),
		nextID: 1,
	}
}

// UserRegisterRequest 用户注册请求
type UserRegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// UserLoginRequest 用户登录请求
type UserLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UserUpdateRequest 用户信息更新请求
type UserUpdateRequest struct {
	Email    string `json:"email" binding:"omitempty,email"`
	Password string `json:"password" binding:"omitempty,min=6"`
}

// UserResponse 用户响应
type UserResponse struct {
	ID        uint      `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TokenResponse JWT令牌响应
type TokenResponse struct {
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expiresAt"`
	User      UserResponse `json:"user"`
}

// Register 用户注册
func (s *UserService) Register(req UserRegisterRequest) (*UserResponse, error) {
	// 检查用户名是否已存在
	var existingUser migration.User
	userExists := false

	// 首先尝试从数据库检查
	if s.db != nil {
		if err := s.db.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
			userExists = true
		}
	}

	// 如果数据库不可用或用户不存在，检查内存存储
	if !userExists {
		s.mutex.Lock()
		defer s.mutex.Unlock()
		for _, u := range s.users {
			if u.Username == req.Username {
				userExists = true
				break
			}
		}
	}

	if userExists {
		return nil, errors.New("username already exists")
	}

	// 检查邮箱是否已存在
	userExists = false
	if s.db != nil {
		if err := s.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
			userExists = true
		}
	}

	if !userExists {
		s.mutex.Lock()
		defer s.mutex.Unlock()
		for _, u := range s.users {
			if u.Email == req.Email {
				userExists = true
				break
			}
		}
	}

	if userExists {
		return nil, errors.New("email already exists")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 创建新用户
	now := time.Now()
	user := &migration.User{
		Username:  req.Username,
		Email:     req.Email,
		Password:  string(hashedPassword),
		CreatedAt: now,
		UpdatedAt: now,
	}

	// 尝试保存到数据库
	if s.db != nil {
		if err := s.db.Create(user).Error; err != nil {
			return nil, err
		}
	} else {
		// 如果数据库不可用，使用内存存储
		s.mutex.Lock()
		defer s.mutex.Unlock()
		user.ID = s.nextID
		s.users[user.ID] = user
		s.nextID++
	}

	// 转换为响应格式
	return &UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

// Login 用户登录
func (s *UserService) Login(req UserLoginRequest) (*TokenResponse, error) {
	// 查找用户
	var user *migration.User

	// 首先尝试从数据库查找
	if s.db != nil {
		var dbUser migration.User
		if err := s.db.Where("username = ?", req.Username).First(&dbUser).Error; err == nil {
			user = &dbUser
		}
	}

	// 如果数据库不可用或用户不存在，尝试从内存存储查找
	if user == nil {
		s.mutex.Lock()
		defer s.mutex.Unlock()
		for _, u := range s.users {
			if u.Username == req.Username {
				user = u
				break
			}
		}
	}

	if user == nil {
		return nil, errors.New("invalid username or password")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid username or password")
	}

	// 生成JWT令牌
	token, expiresAt, err := s.generateToken(user.ID)
	if err != nil {
		return nil, err
	}

	// 转换为响应格式
	userResponse := UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	return &TokenResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      userResponse,
	}, nil
}

// GetUserByID 根据ID获取用户信息
func (s *UserService) GetUserByID(id uint) (*UserResponse, error) {
	var user *migration.User

	// 首先尝试从数据库查找
	if s.db != nil {
		var dbUser migration.User
		if err := s.db.First(&dbUser, id).Error; err == nil {
			user = &dbUser
		}
	}

	// 如果数据库不可用或用户不存在，尝试从内存存储查找
	if user == nil {
		s.mutex.Lock()
		defer s.mutex.Unlock()
		if u, exists := s.users[id]; exists {
			user = u
		}
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	return &UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(id uint, req UserUpdateRequest) (*UserResponse, error) {
	var user *migration.User
	var dbUser migration.User

	// 首先尝试从数据库查找
	if s.db != nil {
		if err := s.db.First(&dbUser, id).Error; err == nil {
			user = &dbUser
		}
	}

	// 如果数据库不可用或用户不存在，尝试从内存存储查找
	if user == nil {
		s.mutex.Lock()
		defer s.mutex.Unlock()
		if u, exists := s.users[id]; exists {
			user = u
		}
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	// 更新邮箱
	if req.Email != "" && req.Email != user.Email {
		// 检查新邮箱是否已存在
		var existingUser migration.User
		emailExists := false

		if s.db != nil {
			if err := s.db.Where("email = ? AND id != ?", req.Email, id).First(&existingUser).Error; err == nil {
				emailExists = true
			}
		}

		if !emailExists {
			s.mutex.Lock()
			defer s.mutex.Unlock()
			for _, u := range s.users {
				if u.Email == req.Email && u.ID != id {
					emailExists = true
					break
				}
			}
		}

		if emailExists {
			return nil, errors.New("email already exists")
		}
		user.Email = req.Email
	}

	// 更新密码
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.Password = string(hashedPassword)
	}

	// 更新时间
	user.UpdatedAt = time.Now()

	// 保存更新
	if s.db != nil && user == &dbUser {
		if err := s.db.Save(user).Error; err != nil {
			return nil, err
		}
	} else {
		// 更新内存存储
		s.mutex.Lock()
		s.users[id] = user
		s.mutex.Unlock()
	}

	return &UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

// generateToken 生成JWT令牌
func (s *UserService) generateToken(userID uint) (string, time.Time, error) {
	// 设置过期时间
	expiresAt := time.Now().Add(time.Duration(s.config.JWT.Expiration) * time.Second)

	// 创建JWT声明
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     expiresAt.Unix(),
		"iat":     time.Now().Unix(),
	}

	// 创建令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名令牌
	tokenString, err := token.SignedString([]byte(s.config.JWT.Secret))
	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expiresAt, nil
}

// ValidateToken 验证JWT令牌
func (s *UserService) ValidateToken(tokenString string) (uint, error) {
	// 解析令牌
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// 验证签名算法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.config.JWT.Secret), nil
	})

	if err != nil {
		return 0, err
	}

	// 验证令牌声明
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// 获取用户ID
		userID, ok := claims["user_id"].(float64)
		if !ok {
			return 0, errors.New("invalid token claims")
		}
		return uint(userID), nil
	}

	return 0, errors.New("invalid token")
}
