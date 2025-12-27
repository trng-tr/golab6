package services

import (
	"errors"
	"time"

	"github.com/trng-tr/golab6/internal2/app/dtos"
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
func (cs *CustomerService) CreateCustomer(dto dtos.CreateCustomerDto) (
	*domain.Customer, error) {
	if err := validateFields(dto.Firstname, dto.Lastname, dto.Email, dto.Phone,
		dto.AddressId); err != nil {
		return nil, err
	}
	if _, err := validateCustomerEmail(dto.Email); err != nil {
		return nil, err
	}
	var cm = dtos.ToCustomer(dto) // return pointer
	cm.Id = generateUUID(dto.Lastname)
	cm.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	sc, err := cs.repo.Save(cm)
	if err != nil {
		return nil, err
	}
	return sc, nil
}

// UpdateCustomer method of structure
func (cs *CustomerService) UpdateCustomer(id string, dto dtos.PatchCustomerDTO) (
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
	dtos.ApplyCustomerPatchDTO(dto, m)
	updated, err := cs.repo.Update(m)
	updated.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
	if err != nil {
		return nil, err
	}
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
func (cs *CustomerService) DeleteCustomerByID(id string) (*dtos.ReturnMsg, error) {
	if id == "" {
		return &dtos.ReturnMsg{Status: dtos.FAIL},
			errors.New("error: invalid id")
	}
	sc, err := cs.repo.FindByID(id)
	var now = time.Now().Format("2006-01-02 15:04:05")
	if err != nil {
		return &dtos.ReturnMsg{Status: dtos.FAIL}, err
	}
	errD := cs.repo.Delete(id)
	if errD != nil {
		return &dtos.ReturnMsg{Status: dtos.FAIL}, errD
	}

	return &dtos.ReturnMsg{Id: generateUUID(sc.Lastname), Status: dtos.Success,
		Msg: dtos.SuccessMsg, CreatAt: now}, nil
}
