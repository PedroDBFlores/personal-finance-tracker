package usecases

import (
	"context"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
)

//counterfeiter:generate . UserCreator
type UserCreator interface {
	Create(ctx context.Context, user domain.User) (*domain.Id, error)
}

//counterfeiter:generate . UserByEmailGetter
type UserByEmailGetter interface {
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}
