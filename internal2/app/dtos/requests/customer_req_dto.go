package requests

import "github.com/trng-tr/golab6/internal2/domain"

// CreateCustomerDto for CREATE
type CreateCustomerDto struct {
	Firstname string
	Lastname  string
	Email     string
	Phone     string
	AddressId string
}

// ToCustomer : a mapper for CREATE
func ToCustomer(dto CreateCustomerDto) *domain.Customer {
	return &domain.Customer{
		Firstname: dto.Firstname,
		Lastname:  dto.Lastname,
		Email:     dto.Email,
		Phone:     dto.Phone,
		AddressId: dto.AddressId,
	}
}

// PatchCustomerDTO for UPDATE
type PatchCustomerDTO struct {
	Firstname, Lastname, Email, Phone, AddressId *string // pointers
}

// ApplyCustomerPatchDTO  : a mapper for UPDATE
func ApplyCustomerPatchDTO(dto PatchCustomerDTO, model *domain.Customer) {
	if dto.Firstname != nil {
		model.Firstname = *dto.Firstname
	}
	if dto.Lastname != nil {
		model.Lastname = *dto.Lastname
	}
	if dto.Email != nil {
		model.Email = *dto.Email
	}
	if dto.Phone != nil {
		model.Phone = *dto.Phone
	}
	if dto.AddressId != nil {
		model.AddressId = *dto.AddressId
	}
}
