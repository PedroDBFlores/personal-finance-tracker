package account

import (
	"context"
	"go.uber.org/zap"

	"github.com/pedrodbflores/personal-finance-tracker/domain"
	"github.com/pedrodbflores/personal-finance-tracker/dtos"
	"github.com/pedrodbflores/personal-finance-tracker/usecases"
)

type ListAccountsUseCase struct {
	lister usecases.AccountLister
	logger *zap.Logger
}

func NewListAccountsUseCase(lister usecases.AccountLister, logger *zap.Logger) ListAccountsUseCase {
	return ListAccountsUseCase{lister, logger}
}

func (u *ListAccountsUseCase) Execute(ctx context.Context, userId domain.Id) ([]dtos.AccountDto, error) {
	result, err := u.lister.List(ctx, userId)
	var listAccountDtos []dtos.AccountDto
	if err != nil {
		return listAccountDtos, err
	}
	for _, account := range result {
		listAccountDtos = append(listAccountDtos, dtos.NewAccountDto(account))
	}
	return listAccountDtos, nil
}
