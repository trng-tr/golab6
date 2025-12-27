package main

import (
	"fmt"
	"time"

	"github.com/trng-tr/golab6/internal1/app/repositories/impl"
	"github.com/trng-tr/golab6/internal1/app/repositories/repos"
	"github.com/trng-tr/golab6/internal1/app/services"
	"github.com/trng-tr/golab6/internal1/domain"
)

func main() {
	var cr repos.CustomerRepo = impl.NewCustomerRepoImpl()
	var ar repos.AddressRepo = impl.NewAddressRepoImpl()

	cs := services.NewCustomerService(cr)
	as := services.NewAddressService(ar)

	co := services.NewCustomerRegistration(cs, as)

	address := domain.Address{
		Id:           "",
		StreetNumber: "123",
		Street:       "Avenue de Liège",
		Zip:          "12345",
		City:         "Valenciennes",
		Region:       "Nord",
		Country:      "France",
	}

	customer := domain.Customer{
		Id:        "1",
		Firstname: "John",
		Lastname:  "Doe",
		Email:     "john.doe@domain.com",
		Phone:     "123-123-123",
		Address:   &address,
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
		UpdatedAt: "",
	}
	c, err := co.RegisterCustomer(&customer)
	if err != nil {
		fmt.Println(err)
		return
	}
	pc := c.String()
	fmt.Println(pc)

	fmt.Println()
	fmt.Println("######### Find customer by id ##############")
	fmt.Println()
	cc, err := co.FindCustomerById("1")
	if err != nil {
		fmt.Println(err)
		return
	}
	pcc := cc.String()
	fmt.Println(pcc)
}
