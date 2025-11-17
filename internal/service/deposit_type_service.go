package service

import (
	"context"
	"strings"

	"anditakaesar.com/bank-saving-system/internal/errs"
	"anditakaesar.com/bank-saving-system/internal/models"
	"anditakaesar.com/bank-saving-system/internal/repository"
	"github.com/shopspring/decimal"
)

type DepositTypeService interface {
	ListDepositTypes(ctx context.Context, page, size int) ([]models.DepositType, error)
	CreateDepositType(ctx context.Context, name string, interestRate decimal.Decimal) (*models.DepositType, error)
}

type depositTypeService struct {
	repo repository.DepositTypeRepository
}

func NewDepositTypeService(repo repository.DepositTypeRepository) DepositTypeService {
	return &depositTypeService{repo: repo}
}

func (s *depositTypeService) ListDepositTypes(ctx context.Context, page, size int) ([]models.DepositType, error) {
	return s.repo.GetDepositTypes(ctx, page, size)
}

func (s *depositTypeService) CreateDepositType(ctx context.Context, name string, interestRate decimal.Decimal) (*models.DepositType, error) {
	newName := strings.TrimSpace(name)
	if newName == "" {
		return nil, errs.ErrDepositTypeInvalidName
	}

	if interestRate.Cmp(decimal.Zero) <= 0 {
		return nil, errs.ErrDepositTypeInvalidInterestRate
	}

	return s.repo.CreateDepositType(ctx, newName, interestRate)
}
