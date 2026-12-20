package database

import (
	"context"

	"github.com/pedrodbflores/personal-finance-tracker/app_errors"
	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return UserRepository{db}
}

func (r *UserRepository) Create(ctx context.Context, user domain.User) (*domain.Id, error) {
	u := domainUserToDBUser(user)
	if err := gorm.G[User](r.db).Create(ctx, &u); err != nil {
		return nil, err
	}
	id := domain.Id(u.ID)
	return &id, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	if u, err := gorm.G[User](r.db).Where("email = ?", email).First(ctx); err != nil {
		return nil, app_errors.NewResourceNotFoundError("User", email)
	} else {
		user := dbUserToDomainUser(u)
		return &user, nil
	}
}

func dbUserToDomainUser(user User) domain.User {
	return domain.User{
		Id:           domain.Id(user.ID),
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		CreatedAt:    user.CreatedAt,
	}
}

func domainUserToDBUser(modelUser domain.User) User {
	return User{
		ID:           uint(modelUser.Id),
		Email:        modelUser.Email,
		PasswordHash: modelUser.PasswordHash,
		CreatedAt:    modelUser.CreatedAt,
	}
}
