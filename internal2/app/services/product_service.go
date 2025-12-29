package services

import (
	"github.com/trng-tr/golab6/internal2/app/dtos/requests"
	"github.com/trng-tr/golab6/internal2/app/dtos/responses"
	"github.com/trng-tr/golab6/internal2/app/repositories/repo"
	"github.com/trng-tr/golab6/internal2/domain"
)

// ProductService structure uses generic repository
type ProductService struct {
	repo repo.Repository[domain.Product]
}

// NewProductService  constructor function of the structure
func NewProductService(repo repo.Repository[domain.Product]) *ProductService {
	return &ProductService{
		repo: repo,
	}
}

// GetProductByID method of structure
func (ps *ProductService) GetProductByID(id string) (*domain.Product, error) {
	p, err := ps.repo.FindByID(id)
	if err != nil {
		return &domain.Product{}, err
	}
	return p, nil
}

// CreateProduct method of structure
func (ps *ProductService) CreateProduct(dto requests.CreateProductDto) (*domain.Product, error) {
	if err := validateStringFields(dto.ProductName, dto.Description, dto.Currency); err != nil {
		return nil, err
	}
	if err := validateNumberFields(dto.UnitPrice); err != nil {
		return nil, err
	}
	if err := validateCurrency(dto.Currency); err != nil {
		return nil, err
	}
	product := requests.ToProduct(dto)
	product.Id = generateUUID(product.ProductName)
	product.Price.UnitPrice = dto.UnitPrice
	product.Price.Currency = dto.Currency
	product.CreatedAt = getDateTime()
	product.IsActive = true
	// call db service to persist product
	savedProduct, err := ps.repo.Save(product)
	if err != nil {
		return &domain.Product{}, err
	}
	return savedProduct, nil
}

// UpdateProduct method of structure
func (ps *ProductService) UpdateProduct(id string, patch requests.PatchProductDto) (*domain.Product, error) {
	savedProduct, err := ps.repo.FindByID(id)
	if err != nil {
		return &domain.Product{}, err
	}
	requests.ApplyProductPatchDto(patch, savedProduct)
	updatedProduct, err := ps.repo.Update(savedProduct)
	if err != nil {
		return &domain.Product{}, err
	}
	return updatedProduct, nil
}

func (ps *ProductService) DeleteProductByID(id string) (*responses.ReturnMsg, error) {
	if _, err := ps.repo.FindByID(id); err != nil {
		return &responses.ReturnMsg{Status: responses.FAIL, Msg: responses.FailMsg}, err
	}

	err := ps.repo.Delete(id)
	if err != nil {
		return &responses.ReturnMsg{Status: responses.FAIL, Msg: responses.FailMsg}, err
	}
	return &responses.ReturnMsg{Id: generateUUID(id), Status: responses.Success, Msg: responses.SuccessMsg}, nil
}
