package services

import (
	"github.com/trng-tr/golab6/internal2/app/dtos/requests"
	"github.com/trng-tr/golab6/internal2/domain"
)

type CustomerOrchestrator struct {
	CustomerService *CustomerService
	AddressService  *AddressService
}

func NewCustomerOrchestrator(cs *CustomerService, as *AddressService) *CustomerOrchestrator {
	return &CustomerOrchestrator{CustomerService: cs,
		AddressService: as,
	}
}

// RegisterCustomer method of structure
func (co *CustomerOrchestrator) RegisterCustomer(dto requests.CreateCustomerDto) (*domain.Customer,
	error) {
	_, err := co.AddressService.GetAddressByID(dto.AddressId)
	if err != nil {
		return nil, err
	}
	sc, err := co.CustomerService.CreateCustomer(dto)
	if err != nil {
		return nil, err
	}
	return sc, nil
}

// UpdateCustomer method of structure
func (co *CustomerOrchestrator) UpdateCustomer(id string, dto requests.PatchCustomerDTO) (*domain.Customer,
	error) {
	_, err := co.CustomerService.GetCustomerByID(id)
	if err != nil {
		return nil, err
	}
	cu, err := co.CustomerService.UpdateCustomer(id, dto)
	if err != nil {
		return nil, err
	}
	return cu, nil
}
