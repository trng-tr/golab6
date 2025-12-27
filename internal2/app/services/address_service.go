package services

import (
	"errors"
	"time"

	"github.com/trng-tr/golab6/internal2/app/dtos"
	"github.com/trng-tr/golab6/internal2/app/repositories/repo"
	"github.com/trng-tr/golab6/internal2/domain"
)

// AddressService structure use generic repository
type AddressService struct {
	repo repo.Repository[domain.Address]
}

func NewAddressService(repo repo.Repository[domain.Address]) *AddressService {
	return &AddressService{
		repo: repo,
	}
}

// CreateAddress method of structure
func (as *AddressService) CreateAddress(dto dtos.CreateAddressDto) (*domain.Address, error) {
	if err := validateFields(dto.StreetNumber, dto.StreetName, dto.ZipCode, dto.City,
		dto.State, dto.Country); err != nil {
		return nil, err
	}
	ad := dtos.ToAddress(dto) // map from dto to model
	ad.Id = generateUUID(dto.City)
	sa, err := as.repo.Save(ad)
	if err != nil {
		return nil, err
	}
	return sa, nil
}

// GetAddressByID method of structure
func (as *AddressService) GetAddressByID(id string) (*domain.Address, error) {
	if id == "" {
		return nil, errors.New("error: invalid id")
	}
	a, err := as.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return a, nil
}

// PatchAddress method of structure
func (as *AddressService) PatchAddress(id string, dto dtos.PatchAddressDto) (*domain.Address,
	error) {
	a, err := as.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	dtos.ApplyAddressPatchDTo(dto, a) // patch address mapping
	au, err := as.repo.Update(a)
	if err != nil {
		return nil, err
	}
	return au, nil
}

// DeleteAddress method of structure
func (as *AddressService) DeleteAddress(id string) *dtos.ReturnMsg {
	a, err := as.repo.FindByID(id)
	var now = time.Now().Format("2006-01-02 15:04:05")
	if err != nil {
		return &dtos.ReturnMsg{Id: generateUUID(err.Error()), Status: dtos.FAIL, Msg: dtos.FailMsg,
			CreatAt: now}
	}
	errD := as.repo.Delete(id)
	if errD != nil {
		return &dtos.ReturnMsg{Id: generateUUID(errD.Error()), Status: dtos.FAIL, Msg: dtos.FailMsg,
			CreatAt: now}
	}
	return &dtos.ReturnMsg{Id: generateUUID(a.City), Status: dtos.Success, Msg: dtos.SuccessMsg,
		CreatAt: now}
}
