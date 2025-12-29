package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/trng-tr/golab6/internal2/app/dtos/requests"
	"github.com/trng-tr/golab6/internal2/app/dtos/responses"
	"github.com/trng-tr/golab6/internal2/app/repositories/impl"
	"github.com/trng-tr/golab6/internal2/app/repositories/repo"
	"github.com/trng-tr/golab6/internal2/app/services"
	"github.com/trng-tr/golab6/internal2/domain"
)

var streamReader = bufio.NewReader(os.Stdin)

func main() {
	var customerRepo repo.Repository[domain.Customer] = impl.NewRepositoryImpl(func(c *domain.Customer) string {
		return c.Id
	})

	var addressRepo repo.Repository[domain.Address] = impl.NewRepositoryImpl(func(a *domain.Address) string {
		return a.Id
	})

	var cs = services.NewCustomerService(customerRepo)
	var as = services.NewAddressService(addressRepo)

	var cso = services.NewCustomerOrchestrator(cs, as)
	addressDto, err := inputAddress()
	if err != nil {
		fmt.Println(err)
		return
	}
	createdA, err := as.CreateAddress(addressDto)
	if err != nil {
		fmt.Println(err)
		return
	}
	customerDto, err := inputCustomer()
	if err != nil {
		fmt.Println(err)
		return
	}
	customerDto.AddressId = createdA.Id
	fmt.Println()
	fmt.Println(">>>>>>>>>>>>>> create customer >>>>>>>>>>>>>>>")
	fmt.Println()
	sc, err := cso.RegisterCustomer(customerDto)
	if err != nil {
		fmt.Println(err)
		return
	}
	var custResp = responses.ToCustomerResponseDTO(sc, createdA)
	var formatedC = custResp.String()
	fmt.Println(formatedC)
	fmt.Println()
	fmt.Println(">>>>>>>>>>>>>> patch customer >>>>>>>>>>>>>>>")
	fmt.Println()
	var firstname, lastname, email, phone = "Alice", "Smith", "alice.smith@domain.com", "123-123-123"
	var cUpdate = requests.PatchCustomerDTO{
		Firstname: &firstname,
		Lastname:  &lastname,
		Email:     &email,
		Phone:     &phone,
		AddressId: &createdA.Id,
	}
	cup, err := cso.UpdateCustomer(sc.Id, cUpdate)
	if err != nil {
		fmt.Println(err)
		return
	}
	var custRespUp = responses.ToCustomerResponseDTO(cup, createdA)
	var formatedCUp = custRespUp.String()
	fmt.Println(formatedCUp)
	fmt.Println()
	fmt.Println(">>>>>>>>>>>>>> delete customer >>>>>>>>>>>>>>>")
	fmt.Println()
	msg := cs.DeleteCustomerByID(cup.Id)
	fmt.Println(msg)
	fmt.Println()
	fmt.Println(">>>>>>>>>>>>>> create product and stock>>>>>>>>>>>>>>>")
	fmt.Println()

	var prodRep repo.Repository[domain.Product] = impl.NewRepositoryImpl(func(product *domain.Product) string {
		return product.Id
	})
	var prodSvc = services.NewProductService(prodRep)

	var stockRepo repo.Repository[domain.Stock] = impl.NewRepositoryImpl(func(s *domain.Stock) string {
		return s.Id
	})

	var stockSvc = services.NewStockService(stockRepo)

	var stockOrcSvc = services.NewStockOrchestrator(stockSvc, prodSvc)

	prodDto, err := inputProduct()
	if err != nil {
		fmt.Println(err)
		return
	}
	savedProd, err := prodSvc.CreateProduct(prodDto)
	if err != nil {
		fmt.Println(err)
		return
	}
	var stockDto = requests.CreateStockDto{
		ProductId: savedProd.Id,
		Quantity:  10,
	}
	savedStock, err := stockOrcSvc.RegisterStockProduct(stockDto)
	if err != nil {
		fmt.Println(err)
		return
	}
	stockRespDto := responses.ToStockResponseDTO(savedStock, savedProd)
	printedStock := stockRespDto.String()
	fmt.Println(printedStock)

	fmt.Println()
	fmt.Println(">>>>>>>>>>>>>> patch stock>>>>>>>>>>>>>>>")
	fmt.Println()
	var qty float64 = 15
	var newQty = requests.PatchStockDto{
		Quantity: &qty,
	}

	updatedStock, err := stockSvc.UpdateStockProductQty(savedStock.Id, newQty)
	if err != nil {
		fmt.Println(err)
		return
	}

	updatedStockDto := responses.ToStockResponseDTO(updatedStock, savedProd)
	printedUpdatedStock := updatedStockDto.String()
	fmt.Println(printedUpdatedStock)

}
