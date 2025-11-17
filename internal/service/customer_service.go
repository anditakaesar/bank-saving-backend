package service

import (
	"context"

	"anditakaesar.com/bank-saving-system/internal/models"
	"anditakaesar.com/bank-saving-system/internal/repository"
)

type CustomerService interface {
	ListCustomers(ctx context.Context, page, size int) ([]models.Customer, error)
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
