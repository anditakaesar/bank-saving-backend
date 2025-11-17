package service

import (
	"context"
	"errors"
	"strings"

	"anditakaesar.com/bank-saving-system/internal/models"
	"anditakaesar.com/bank-saving-system/internal/repository"
)

type CustomerService interface {
	ListCustomers(ctx context.Context, page, size int) ([]models.Customer, error)
	CreateCustomer(ctx context.Context, name string) (*models.Customer, error)
	UpdateCustomer(ctx context.Context, id int64, name string) (*models.Customer, error)
	DeleteCustomer(ctx context.Context, id int64) (*models.Customer, error)
}

type customerService struct {
	repo repository.CustomerRepository
}

func NewCustomerService(repo repository.CustomerRepository) CustomerService {
	return &customerService{repo: repo}
}

func (s *customerService) ListCustomers(ctx context.Context, page, size int) ([]models.Customer, error) {
	return s.repo.GetCustomers(ctx, page, size)
}

func (s *customerService) CreateCustomer(ctx context.Context, name string) (*models.Customer, error) {
	newName := strings.TrimSpace(name)
	if newName == "" {
		return nil, errors.New("name cannot be empty")
	}

	return s.repo.CreateCustomer(ctx, newName)
}

func (s *customerService) UpdateCustomer(ctx context.Context, id int64, name string) (*models.Customer, error) {
	newName := strings.TrimSpace(name)
	if newName == "" {
		return nil, errors.New("name cannot be empty")
	}

	return s.repo.UpdateCustomer(ctx, id, newName)
}

func (s *customerService) DeleteCustomer(ctx context.Context, id int64) (*models.Customer, error) {
	return s.repo.DeleteCustomer(ctx, id)
}
