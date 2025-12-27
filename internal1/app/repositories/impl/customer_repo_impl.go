package impl

import (
	"errors"

	"github.com/trng-tr/golab6/internal1/domain"
)

type CustomerRepoImpl struct {
	data map[string]*domain.Customer
}

func NewCustomerRepoImpl() *CustomerRepoImpl {
	return &CustomerRepoImpl{
		data: make(map[string]*domain.Customer),
	}
}

// Save : structure CustomerRepoImpl implements CustomerRepo
func (cr *CustomerRepoImpl) Save(c *domain.Customer) error {
	if c == nil {
		return errors.New("customer is nil")
	}
	if c.Id == "" {
		return errors.New("customer id is empty")
	}
	if c.Address.Id == "" {
		return errors.New("customer address is empty")
	}
	cr.data[c.Id] = c
	return nil
}

// FindByID : structure CustomerRepoImpl implements CustomerRepo
func (cr *CustomerRepoImpl) FindByID(id string) (*domain.Customer, error) {
	for _, c := range cr.data {
		if c != nil && c.Id == id {
			return c, nil
		}
	}
	return nil, errors.New("customer not found")
}
