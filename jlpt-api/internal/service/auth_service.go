package service

import (
	"context"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"
	generated "github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	db      generated.DBTX
	jwtPriv string
	jwtPub  string
}

func NewAuthService(db generated.DBTX, jwtPriv, jwtPub string) *AuthService {
	return &AuthService{db: db, jwtPriv: jwtPriv, jwtPub: jwtPub}
}

func (s *AuthService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

func (s *AuthService) CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (s *AuthService) GenerateTokens(userID, email string, level int) (accessToken, refreshToken string, err error) {
	accessClaims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"level": level,
		"exp":   time.Now().Add(15 * time.Minute).Unix(),
	}
	access := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessToken, err = access.SignedString([]byte(s.jwtPriv))
	if err != nil {
		return "", "", err
	}

	refresh := make([]byte, 32)
	refreshToken = hex.EncodeToString(refresh)

	return accessToken, refreshToken, nil
}

func (s *AuthService) Register(ctx context.Context, email, password, displayName string, level int, examDate *time.Time) (*generated.User, string, string, error) {
	hash, err := s.HashPassword(password)
	if err != nil {
		return nil, "", "", err
	}

	var examDatePg pgtype.Date
	if examDate != nil {
		examDatePg = pgtype.Date{Time: *examDate, Valid: true}
	}

	queries := generated.New(s.db)
	user, err := queries.CreateUser(ctx, generated.CreateUserParams{
		Email:        email,
		PasswordHash: hash,
		DisplayName:  displayName,
		JlptTarget:   int16(level),
		ExamDate:     examDatePg,
	})
	if err != nil {
		return nil, "", "", err
	}

	access, refresh, err := s.GenerateTokens(user.ID.String(), user.Email, level)
	if err != nil {
		return nil, "", "", err
	}

	return &user, access, refresh, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*generated.User, string, string, error) {
	queries := generated.New(s.db)
	user, err := queries.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, "", "", fmt.Errorf("invalid credentials")
	}

	if !s.CheckPassword(user.PasswordHash, password) {
		return nil, "", "", fmt.Errorf("invalid credentials")
	}

	access, refresh, err := s.GenerateTokens(user.ID.String(), user.Email, int(user.JlptTarget))
	if err != nil {
		return nil, "", "", err
	}

	return &user, access, refresh, nil
}
