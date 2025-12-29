package services

import (
	"errors"

	"github.com/trng-tr/golab6/internal2/app/dtos/requests"
	"github.com/trng-tr/golab6/internal2/app/dtos/responses"
	"github.com/trng-tr/golab6/internal2/app/repositories/repo"
	"github.com/trng-tr/golab6/internal2/domain"
)

// CustomerService structure use generic repository
type CustomerService struct {
	repo repo.Repository[domain.Customer]
}

// NewCustomerService constructor function
func NewCustomerService(r repo.Repository[domain.Customer]) *CustomerService {
	return &CustomerService{
		repo: r,
	}
}

// CreateCustomer method of structure
func (cs *CustomerService) CreateCustomer(dto requests.CreateCustomerDto) (
	*domain.Customer, error) {
	if err := validateStringFields(dto.Firstname, dto.Lastname, dto.Email, dto.Phone,
		dto.AddressId); err != nil {
		return nil, err
	}
	if _, err := validateCustomerEmail(dto.Email); err != nil {
		return nil, err
	}
	var cm = requests.ToCustomer(dto) // return pointer
	cm.Id = generateUUID(dto.Lastname)
	cm.CreatedAt = getDateTime()
	sc, err := cs.repo.Save(cm)
	if err != nil {
		return nil, err
	}
	return sc, nil
}

// UpdateCustomer method of structure
func (cs *CustomerService) UpdateCustomer(id string, dto requests.PatchCustomerDTO) (
	*domain.Customer, error) {
	m, err := cs.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if *dto.Email != "" {
		if _, err := validateCustomerEmail(*dto.Email); err != nil {
			return nil, err
		}
	}
	requests.ApplyCustomerPatchDTO(dto, m)
	updated, err := cs.repo.Update(m)
	if err != nil {
		return nil, err
	}
	updated.UpdatedAt = getDateTime()
	return updated, nil
}

// GetCustomerByID method of structure
func (cs *CustomerService) GetCustomerByID(id string) (*domain.Customer, error) {
	if id == "" {
		return nil, errors.New("error: invalid id")
	}
	cm, err := cs.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return cm, nil
}

// DeleteCustomerByID method of structure
func (cs *CustomerService) DeleteCustomerByID(id string) string {
	_, err := cs.repo.FindByID(id)
	if err != nil {
		errResp := getReturnMessage(id, responses.FAIL, err.Error())
		return errResp.String()
	}
	errD := cs.repo.Delete(id)
	if errD != nil {
		errResp := getReturnMessage(id, responses.FAIL, errD.Error())
		return errResp.String()
	}

	successResp := getReturnMessage(id, responses.Success, responses.SuccessMsg)
	return successResp.String()
}
