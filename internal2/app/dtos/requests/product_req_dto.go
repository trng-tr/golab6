package requests

import "github.com/trng-tr/golab6/internal2/domain"

// CreateProductDto for CREATE
type CreateProductDto struct {
	ProductName string
	Description string
	UnitPrice   float64
	Currency    string
}

// ToProduct a mapper
func ToProduct(dto CreateProductDto) *domain.Product {
	var price = domain.Price{
		UnitPrice: dto.UnitPrice,
		Currency:  dto.Currency,
	}
	return &domain.Product{
		ProductName: dto.ProductName,
		Description: dto.Description,
		Price:       price,
	}
}

// PatchProductDto for UPDATE
type PatchProductDto struct {
	ProductName *string
	Description *string
	UnitPrice   *float64
	Currency    *string
}

// ApplyProductPatchDto : a patch mapper
func ApplyProductPatchDto(dto PatchProductDto, product *domain.Product) {
	if dto.ProductName != nil {
		product.ProductName = *dto.ProductName
	}
	if dto.Description != nil {
		product.Description = *dto.Description
	}
	if dto.UnitPrice != nil {
		product.Price.UnitPrice = *dto.UnitPrice
	}
	if dto.Currency != nil {
		product.Price.Currency = *dto.Currency
	}
}
