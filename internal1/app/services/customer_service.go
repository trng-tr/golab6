package services

import (
	"errors"

	"github.com/trng-tr/golab6/internal1/app/repositories/repos"
	"github.com/trng-tr/golab6/internal1/domain"
)

// CustomerService structure using CustomerRepo
type CustomerService struct {
	CustomerRepo repos.CustomerRepo
}

// NewCustomerService injection by constructor
func NewCustomerService(cr repos.CustomerRepo) *CustomerService {
	return &CustomerService{
		CustomerRepo: cr,
	}
}

// CreateCustomer is a CustomerService method
func (cs *CustomerService) CreateCustomer(c *domain.Customer) (*domain.Customer, error) {
	if c == nil {
		return nil, errors.New("error: invalid param for customer")
	}
	if c.Id == "" {
		return nil, errors.New("error: customer id is empty")
	}
	if err := cs.CustomerRepo.Save(c); err != nil {
		return nil, err
	}
	return c, nil
}

// GetCustomerById is a CustomerService method
func (cs *CustomerService) GetCustomerById(id string) (*domain.Customer, error) {
	c, err := cs.CustomerRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return c, nil
}
