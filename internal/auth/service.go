package auth

import (
	"errors"

	"github.com/vkohai/short-link/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	AuthUserRepos *AuthUserRepository
	Jwt           *jwt.JWT
}

func NewService(repos *AuthUserRepository, jwt *jwt.JWT) *Service {
	return &Service{AuthUserRepos: repos, Jwt: jwt}
}

func (service *Service) Register(name, email, password string) (string, error) {
	entity, _ := service.AuthUserRepos.FindByEmail(email)
	if entity != nil {
		return "", errors.New(ErrUserExists)
	}

	hashedPasswrod, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	user := &AuthUser{
		Name:     name,
		Email:    email,
		Password: string(hashedPasswrod),
	}

	_, err = service.AuthUserRepos.Create(user)
	if err != err {
		return "", err
	}

	token, err := service.Jwt.Create(user.Email)
	if err != nil {
		return "", err
	}
	return token, err
}

func (service *Service) Login(email, password string) (string, error) {
	entity, _ := service.AuthUserRepos.FindByEmail(email)
	if entity == nil {
		return "", errors.New(ErrUserNotFound)
	}

	err := bcrypt.CompareHashAndPassword([]byte(entity.Password), []byte(password))
	if err != nil {
		return "", err
	}

	token, err := service.Jwt.Create(entity.Email)
	if err != nil {
		return "", err
	}
	return token, nil
}
