package services

import (
	"errors"

	"github.com/trng-tr/golab6/internal2/app/dtos/requests"
	"github.com/trng-tr/golab6/internal2/app/dtos/responses"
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
func (as *AddressService) CreateAddress(dto requests.CreateAddressDto) (*domain.Address, error) {
	if err := validateStringFields(dto.StreetNumber, dto.StreetName, dto.ZipCode, dto.City,
		dto.State, dto.Country); err != nil {
		return nil, err
	}
	ad := requests.ToAddress(dto) // map from dto to model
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
func (as *AddressService) PatchAddress(id string, dto requests.PatchAddressDto) (*domain.Address,
	error) {
	a, err := as.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	requests.ApplyAddressPatchDTo(dto, a) // patch address mapping
	au, err := as.repo.Update(a)
	if err != nil {
		return nil, err
	}
	return au, nil
}

// DeleteAddressById method of structure
func (as *AddressService) DeleteAddressById(id string) string {
	_, err := as.repo.FindByID(id)

	if err != nil {
		errResp := getReturnMessage(id, responses.FAIL, err.Error())
		return errResp.String()
	}
	errD := as.repo.Delete(id)
	if errD != nil {
		errResp := getReturnMessage(id, responses.FAIL, errD.Error())
		return errResp.String()
	}
	successResp := getReturnMessage(id, responses.Success, responses.SuccessMsg)
	return successResp.String()
}
