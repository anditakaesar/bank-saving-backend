package service

import (
	"context"
	"strings"

	"anditakaesar.com/bank-saving-system/internal/errs"
	"anditakaesar.com/bank-saving-system/internal/models"
	"anditakaesar.com/bank-saving-system/internal/params"
	"anditakaesar.com/bank-saving-system/internal/repository"
	"github.com/shopspring/decimal"
)

type AccountService interface {
	ListAccountsByCustomer(ctx context.Context, param params.GetAccountsParam) ([]models.Account, error)
	CreateAccount(ctx context.Context, param params.CreateAccountParam) (*models.Account, error)
	UpdateAccount(ctx context.Context, param params.UpdateAccountParam) (*models.Account, error)
	DepositAccount(ctx context.Context, param params.UpdateAccountBalance) (*models.Account, error)
	WithdrawAccount(ctx context.Context, param params.UpdateAccountBalance) (*models.Account, error)
	DeleteAccount(ctx context.Context, customerID, accountID int64) (*models.Account, error)
}

type accountService struct {
	repo repository.AccountRepository
}

func NewAccountService(accountRepository repository.AccountRepository) AccountService {
	return &accountService{repo: accountRepository}
}

func (s *accountService) ListAccountsByCustomer(ctx context.Context, param params.GetAccountsParam) ([]models.Account, error) {
	return s.repo.GetAccounts(ctx, param)
}

func (s *accountService) CreateAccount(ctx context.Context, param params.CreateAccountParam) (*models.Account, error) {
	if param.CustomerID <= 0 {
		return nil, errs.ErrCustomerNotFoundOrDeleted
	}

	if param.DepositTypeID <= 0 {
		return nil, errs.ErrDepositTypeNotFoundOrDeleted
	}

	if param.Balance.Cmp(decimal.Zero) <= 0 {
		return nil, errs.ErrAccountInvalidBalance
	}

	return s.repo.CreateAccount(ctx, param)
}

func (s *accountService) UpdateAccount(ctx context.Context, param params.UpdateAccountParam) (*models.Account, error) {
	newName := strings.TrimSpace(param.Name)
	if newName == "" {
		return nil, errs.ErrAccountInvalidName
	}

	return s.repo.UpdateAccount(ctx, param)
}

func (s *accountService) DepositAccount(ctx context.Context, param params.UpdateAccountBalance) (*models.Account, error) {
	return s.repo.UpdateAccountBalance(ctx, param)
}

func (s *accountService) WithdrawAccount(ctx context.Context, param params.UpdateAccountBalance) (*models.Account, error) {
	if param.Amount.IsPositive() {
		param.Amount = param.Amount.Neg()
	}
	return s.repo.UpdateAccountBalance(ctx, param)
}

func (s *accountService) DeleteAccount(ctx context.Context, customerID, accountID int64) (*models.Account, error) {
	return s.repo.DeleteAccount(ctx, customerID, accountID)
}
