package repos

import "github.com/trng-tr/golab6/internal1/domain"

// AddressRepo interface
type AddressRepo interface {
	Save(address *domain.Address) (*domain.Address, error)
	FindByID(id string) (*domain.Address, error)
}

// CustomerRepo interface
type CustomerRepo interface {
	Save(c *domain.Customer) error
	FindByID(id string) (*domain.Customer, error)
}
