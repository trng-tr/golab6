package requests

import "github.com/trng-tr/golab6/internal2/domain"

// CreateAddressDto for CREATE
type CreateAddressDto struct {
	StreetNumber, StreetName, ZipCode, City, State, Country, Complement string
}

// ToAddress : a mapper for CREATE
func ToAddress(dto CreateAddressDto) *domain.Address {
	return &domain.Address{StreetNumber: dto.StreetNumber, StreetName: dto.StreetName,
		ZipCode: dto.ZipCode, City: dto.City, State: dto.State, Country: dto.Country,
		Complement: dto.Complement,
	}
}

// PatchAddressDto for UPDATE
type PatchAddressDto struct {
	StreetNumber, StreetName, ZipCode, City, State, Country, Complement *string
}

// ApplyAddressPatchDTo  : a mapper for UPDATE
func ApplyAddressPatchDTo(dto PatchAddressDto, model *domain.Address) {
	if dto.StreetNumber != nil {
		model.StreetName = *dto.StreetNumber
	}
	if dto.StreetName != nil {
		model.StreetName = *dto.StreetName
	}
	if dto.ZipCode != nil {
		model.ZipCode = *dto.ZipCode
	}
	if dto.City != nil {
		model.City = *dto.City
	}
	if dto.State != nil {
		model.State = *dto.State
	}
	if dto.Country != nil {
		model.Country = *dto.Country
	}
	if dto.Complement != nil {
		model.Complement = *dto.Complement
	}
}
