package responses

import (
	"fmt"

	"github.com/trng-tr/golab6/internal2/domain"
)

type StockProductResponseDTO struct {
	Stock   *domain.Stock
	Product *domain.Product
}

func ToStockResponseDTO(st *domain.Stock, prod *domain.Product) *StockProductResponseDTO {
	return &StockProductResponseDTO{
		Stock:   st,
		Product: prod,
	}
}
func (stk StockProductResponseDTO) String() string {
	return fmt.Sprintf(`Stock : {
Stock ID: %s
  Product: {
	ProductID: %s
	Name: %s
	Description: %s
	Price : {
	  Unit Price: %.2f
	  Currency: %s
	}
	Created At: %s
	Updated At: %s
	Is active	:%v
  }
Prod Quantity: %.2f
Updated At %s
}`,
		stk.Stock.Id,
		stk.Product.Id,
		stk.Product.ProductName,
		stk.Product.Description,
		stk.Product.Price.UnitPrice,
		stk.Product.Price.Currency,
		stk.Product.CreatedAt,
		stk.Product.UpdatedAt,
		stk.Product.IsActive,
		stk.Stock.Quantity,
		stk.Stock.UpdatedAt)
}
