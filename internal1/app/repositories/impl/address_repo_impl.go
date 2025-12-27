package impl

import (
	"errors"

	"github.com/trng-tr/golab6/internal1/domain"
)

// AddressRepoImpl : structure to implement AddressRepo interface
type AddressRepoImpl struct {
	data map[string]*domain.Address
}

func NewAddressRepoImpl() *AddressRepoImpl {
	return &AddressRepoImpl{
		data: make(map[string]*domain.Address),
	}
}

// Save la structure AddressRepoImpl implement l interface AddressRepo
func (ad *AddressRepoImpl) Save(a *domain.Address) (*domain.Address, error) {
	if a == nil {
		return nil, errors.New("address is nil")
	}
	if a.Id == "" {
		return nil, errors.New("address id is nil")
	}
	ad.data[a.Id] = a
	return a, nil
}

func (ad *AddressRepoImpl) FindByID(id string) (*domain.Address, error) {
	for _, a := range ad.data {
		if a != nil && a.Id == id {
			return a, nil
		}
	}
	return nil, errors.New("address not found")
}
