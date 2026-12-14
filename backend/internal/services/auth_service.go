// Package services — бизнес-логика. Сервисы зависят от интерфейсов хранилищ,
// а не от конкретных репозиториев, поэтому их можно подменять в тестах.
package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/edumatch/backend/internal/models"
	"github.com/edumatch/backend/internal/repositories"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// UserStore — то, что нужно сервисам от хранилища пользователей.
type UserStore interface {
	Create(ctx context.Context, u *models.User) (string, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByID(ctx context.Context, id string) (*models.User, error)
	UpdateProfile(ctx context.Context, u *models.User) error
	UpdateRole(ctx context.Context, id, role string) error
	SetNotifications(ctx context.Context, id string, enabled bool) error
	List(ctx context.Context, f repositories.UserFilter) ([]models.User, error)
}

type AuthService struct {
	users  UserStore
	secret []byte
	ttl    time.Duration
}

func NewAuthService(users UserStore, secret string, ttl time.Duration) *AuthService {
	return &AuthService{users: users, secret: []byte(secret), ttl: ttl}
}

// SelfRegisterRoles — роли, которые можно выбрать при регистрации. Администратора назначает только администратор.
var SelfRegisterRoles = []string{models.RoleStudent, models.RoleAuthor}

type AuthResult struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

func (s *AuthService) Register(ctx context.Context, email, password, fullName, role string) (*AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)
	if role == "" {
		role = models.RoleStudent
	}
	if role != models.RoleStudent && role != models.RoleAuthor {
		return nil, apperr.BadRequest("при регистрации можно выбрать роль «студент» или «автор проекта»")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &models.User{Email: email, PasswordHash: string(hash), FullName: fullName, Role: role}
	id, err := s.users.Create(ctx, u)
	if err != nil {
		if repositories.IsUniqueViolation(err) {
			return nil, apperr.Conflict("пользователь с таким email уже зарегистрирован")
		}
		return nil, err
	}
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.issue(user)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	user, err := s.users.GetByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperr.Unauthorized("неверный email или пароль")
		}
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, apperr.Unauthorized("неверный email или пароль")
	}
	return s.issue(user)
}

func (s *AuthService) issue(u *models.User) (*AuthResult, error) {
	claims := jwt.MapClaims{
		"user_id": u.ID,
		"role":    u.Role,
		"exp":     time.Now().Add(s.ttl).Unix(),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return nil, err
	}
	return &AuthResult{Token: token, User: u}, nil
}

// Claims — данные пользователя из проверенного токена.
type Claims struct {
	UserID string
	Role   string
}

// ParseToken проверяет подпись и срок действия JWT.
func ParseToken(secret, tokenStr string) (*Claims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, apperr.Unauthorized("сессия истекла или токен недействителен, войдите снова")
	}
	mc, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, apperr.Unauthorized("недействительный токен")
	}
	id, _ := mc["user_id"].(string)
	role, _ := mc["role"].(string)
	if id == "" || role == "" {
		return nil, apperr.Unauthorized("недействительный токен, войдите снова")
	}
	return &Claims{UserID: id, Role: role}, nil
}
