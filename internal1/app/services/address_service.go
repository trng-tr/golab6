package services

import (
	"errors"

	"github.com/trng-tr/golab6/internal1/app/repositories/repos"
	"github.com/trng-tr/golab6/internal1/domain"
)

// AddressService : structure using AddressRepo
type AddressService struct {
	AddressRepo repos.AddressRepo
}

// NewAddressService constructor of structure AddressService
func NewAddressService(addressRepo repos.AddressRepo) *AddressService {
	return &AddressService{
		AddressRepo: addressRepo,
	}
}

// CreateAddress is AddressService method
func (ad *AddressService) CreateAddress(a *domain.Address) (*domain.Address, error) {
	if a == nil {
		return nil, errors.New("address is nil")
	}
	if a.Id == "" {
		return nil, errors.New("address id is empty")
	}
	savedAddress, err := ad.AddressRepo.Save(a)
	if err != nil {
		return nil, err
	}
	return savedAddress, nil
}

func (ad *AddressService) GetAddressById(id string) (*domain.Address, error) {
	a, err := ad.AddressRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return a, nil
}
