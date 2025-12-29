package services

import (
	"github.com/trng-tr/golab6/internal2/app/dtos/requests"
	"github.com/trng-tr/golab6/internal2/domain"
)

/*
StockOrchestrator is a structure using ProductService
and StockService
*/
type StockOrchestrator struct {
	StockService   *StockService
	ProductService *ProductService
}

func NewStockOrchestrator(ss *StockService, ps *ProductService) *StockOrchestrator {
	return &StockOrchestrator{
		StockService:   ss,
		ProductService: ps,
	}
}

func (so *StockOrchestrator) RegisterStockProduct(stockDto requests.CreateStockDto) (
	*domain.Stock, error) {
	if _, err := so.ProductService.GetProductByID(stockDto.ProductId); err != nil {
		return nil, err
	}
	stock, err := so.StockService.CreateProductStock(stockDto)
	if err != nil {
		return nil, err
	}
	return stock, nil
}

func (so *StockOrchestrator) UpdateStockProduct(stockId string, patch requests.PatchStockDto) (*domain.Stock, error) {
	if _, err := so.ProductService.GetProductByID(stockId); err != nil {
		return nil, err
	}
	updateStock, err := so.UpdateStockProduct(stockId, patch)
	if err != nil {
		return nil, err
	}
	return updateStock, nil
}
