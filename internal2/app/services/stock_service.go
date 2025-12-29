package services

import (
	"github.com/trng-tr/golab6/internal2/app/dtos/requests"
	"github.com/trng-tr/golab6/internal2/app/repositories/repo"
	"github.com/trng-tr/golab6/internal2/domain"
)

/*
StockService structure uses generic repository interface
by dependency injection :DI
*/
type StockService struct {
	repo repo.Repository[domain.Stock]
}

/*NewStockService function constructor of struct, constructor injection*/
func NewStockService(repo repo.Repository[domain.Stock]) *StockService {
	return &StockService{
		repo: repo,
	}
}

// CreateProductStock is structure method
func (ss *StockService) CreateProductStock(dto requests.CreateStockDto) (
	*domain.Stock, error) {
	if err := validateStringFields(dto.ProductId); err != nil {
		return nil, err
	}
	if err := validateNumberFields(dto.Quantity); err != nil {
		return nil, err
	}
	stock := requests.ToStock(dto)
	stock.Id = generateUUID(dto.ProductId)
	stock.UpdatedAt = getDateTime()
	savedStock, err := ss.repo.Save(stock)
	if err != nil {
		return nil, err
	}
	return savedStock, nil
}

// GetStockInfoByID : structure methode
func (ss *StockService) GetStockInfoByID(id string) (*domain.Stock, error) {
	stock, err := ss.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return stock, nil
}

func (ss *StockService) UpdateStockProductQty(stockId string, patch requests.PatchStockDto) (*domain.Stock, error) {
	savedStock, err := ss.GetStockInfoByID(stockId)
	if err != nil {
		return nil, err
	}
	requests.ApplyPatchStockDto(patch, savedStock)
	savedStock.UpdatedAt = getDateTime()
	updatedStock, err := ss.repo.Update(savedStock)
	if err != nil {
		return nil, err
	}
	return updatedStock, nil
}
