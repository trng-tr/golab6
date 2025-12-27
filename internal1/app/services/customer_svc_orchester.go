package services

import "github.com/trng-tr/golab6/internal1/domain"

/*
CustomerOrchestration : structure using CustomerService
/and AddressService to create a customer with address
*/
type CustomerOrchestration struct {
	CustomerService *CustomerService
	AddressService  *AddressService
}

func NewCustomerRegistration(cs *CustomerService, as *AddressService) *CustomerOrchestration {
	return &CustomerOrchestration{
		CustomerService: cs,
		AddressService:  as,
	}
}

// RegisterCustomer structure method
func (co *CustomerOrchestration) RegisterCustomer(c *domain.Customer) (*domain.Customer, error) {
	savedAddress, err := co.AddressService.CreateAddress(c.Address)
	if err != nil {
		return nil, err
	}
	c.Address = savedAddress
	savedCustomer, err := co.CustomerService.CreateCustomer(c)
	if err != nil {
		return nil, err
	}
	return savedCustomer, nil
}

// FindCustomerById structure method
func (co *CustomerOrchestration) FindCustomerById(id string) (*domain.Customer, error) {
	c, err := co.CustomerService.GetCustomerById(id)
	if err != nil {
		return nil, err
	}
	a, err := co.AddressService.GetAddressById(c.Address.Id)
	if err != nil {
		return nil, err
	}
	c.Address = a
	return c, nil
}
