package main

import (
	"fmt"

	"github.com/trng-tr/golab6/internal2/app/dtos"
	"github.com/trng-tr/golab6/internal2/app/repositories/impl"
	"github.com/trng-tr/golab6/internal2/app/repositories/repo"
	"github.com/trng-tr/golab6/internal2/app/services"
	"github.com/trng-tr/golab6/internal2/domain"
)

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
	var addressDto = dtos.CreateAddressDto{
		StreetNumber: "123",
		StreetName:   "Avenue de Liège",
		ZipCode:      "12345",
		City:         "Valenciennes",
		State:        "Nord",
		Country:      "France",
		Complement:   "Bat c, app 31",
	}
	createdA, err := as.CreateAddress(addressDto)
	if err != nil {
		fmt.Println(err)
		return
	}
	var customerDto = dtos.CreateCustomerDto{
		Firstname: "John",
		Lastname:  "Doe",
		Email:     "john.doe@domain.com",
		Phone:     "123-123-123",
		AddressId: createdA.Id,
	}
	fmt.Println()
	fmt.Println(">>>>>>>>>>>>>> create customer >>>>>>>>>>>>>>>")
	fmt.Println()
	sc, err := cso.RegisterCustomer(customerDto)
	if err != nil {
		fmt.Println(err)
		return
	}
	var custResp = dtos.ToCustomerResponseDTO(sc, createdA)
	var formatedC = custResp.String()
	fmt.Println(formatedC)
	fmt.Println()
	fmt.Println(">>>>>>>>>>>>>> update customer >>>>>>>>>>>>>>>")
	fmt.Println()
	var firstname, lastname, email, phone = "Alice", "Smith", "alice.smith@domain.com", "123-123-123"
	var cUpdate = dtos.PatchCustomerDTO{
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
	var custRespUp = dtos.ToCustomerResponseDTO(cup, createdA)
	var formatedCUp = custRespUp.String()
	fmt.Println(formatedCUp)
	fmt.Println()
	fmt.Println(">>>>>>>>>>>>>> delete customer >>>>>>>>>>>>>>>")
	fmt.Println()
	msg, err := cs.DeleteCustomerByID(cup.Lastname)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(msg)
}
