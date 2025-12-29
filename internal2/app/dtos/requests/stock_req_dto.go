package requests

import "github.com/trng-tr/golab6/internal2/domain"

// CreateStockDto for CREATE
type CreateStockDto struct {
	ProductId string  // related product
	Quantity  float64 // quantity for the product in stock
}

// NewCreatStockDto struct  function constructor
func NewCreatStockDto(id string, qte float64) *CreateStockDto {
	return &CreateStockDto{
		ProductId: id,
		Quantity:  qte,
	}
}

// ToStock : a mapper
func ToStock(dto CreateStockDto) *domain.Stock {
	return &domain.Stock{
		ProductId: dto.ProductId,
		Quantity:  dto.Quantity,
	}
}

// PatchStockDto to UPDATE
type PatchStockDto struct {
	Quantity *float64
}

// ApplyPatchStockDto : a patch mapper to update product qty in stock
func ApplyPatchStockDto(patch PatchStockDto, stock *domain.Stock) {
	if patch.Quantity != nil {
		stock.Quantity += *patch.Quantity
	}
}
