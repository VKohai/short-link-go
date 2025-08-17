package auth

import (
	"github.com/vkohai/short-link/pkg/db"
)

type AuthUserRepository struct {
	database *db.Db
}

func NewAuthUserRepository(database *db.Db) *AuthUserRepository {
	return &AuthUserRepository{database}
}

func (repos *AuthUserRepository) Create(user *AuthUser) (*AuthUser, error) {
	res := repos.database.DB.Create(user)
	if res.Error != nil {
		return nil, res.Error
	}
	return user, nil
}

func (repos *AuthUserRepository) FindByEmail(email string) (*AuthUser, error) {
	var user AuthUser
	res := repos.database.DB.First(&user, "email = ?", email)
	if res.Error != nil {
		return nil, res.Error
	}
	return &user, nil
}
