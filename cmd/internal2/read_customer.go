package main

import (
	"fmt"
	"net/mail"
	"strings"

	"github.com/trng-tr/golab6/internal2/app/dtos/requests"
)

func inputAddress() (requests.CreateAddressDto, error) {
	fmt.Print("Enter address number of house: ")
	num, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateAddressDto{}, fmt.Errorf(readingError)
	}
	num = strings.TrimSpace(num)
	if num == "" {
		return requests.CreateAddressDto{}, fmt.Errorf(emptyStrError)
	}
	fmt.Print("Enter street name: ")
	street, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateAddressDto{}, fmt.Errorf(readingError)
	}
	street = strings.TrimSpace(street)
	if street == "" {
		return requests.CreateAddressDto{}, fmt.Errorf(emptyStrError)
	}
	fmt.Print("Enter zip code : ")
	zipCode, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateAddressDto{}, fmt.Errorf(readingError)
	}
	zipCode = strings.TrimSpace(zipCode)
	if zipCode == "" {
		return requests.CreateAddressDto{}, fmt.Errorf(emptyStrError)
	}
	fmt.Print("Enter city: ")
	city, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateAddressDto{}, fmt.Errorf(readingError)
	}
	city = strings.TrimSpace(city)
	if city == "" {
		return requests.CreateAddressDto{}, fmt.Errorf(emptyStrError)
	}

	fmt.Print("Enter state: ")
	state, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateAddressDto{}, fmt.Errorf(readingError)
	}
	state = strings.TrimSpace(state)
	if state == "" {
		return requests.CreateAddressDto{}, fmt.Errorf(emptyStrError)
	}
	fmt.Print("Enter country: ")
	country, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateAddressDto{}, fmt.Errorf(readingError)
	}
	country = strings.TrimSpace(country)
	if country == "" {
		return requests.CreateAddressDto{}, fmt.Errorf(emptyStrError)
	}
	fmt.Print("Enter complement: ")
	complement, err := streamReader.ReadString('\n')

	var address = requests.CreateAddressDto{
		StreetNumber: street,
		StreetName:   street,
		ZipCode:      zipCode,
		City:         city,
		State:        state,
		Country:      country,
		Complement:   complement,
	}

	return address, nil
}

func inputCustomer() (requests.CreateCustomerDto, error) {
	fmt.Print("Enter customer firstname: ")
	firstname, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateCustomerDto{}, fmt.Errorf(readingError)
	}
	firstname = strings.TrimSpace(firstname)
	if firstname == "" {
		return requests.CreateCustomerDto{}, fmt.Errorf(emptyStrError)
	}
	fmt.Print("Enter customer lastname: ")
	lastname, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateCustomerDto{}, fmt.Errorf(readingError)
	}
	lastname = strings.TrimSpace(lastname)
	if lastname == "" {
		return requests.CreateCustomerDto{}, fmt.Errorf(emptyStrError)
	}
	fmt.Print("Enter customer email: ")
	email, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateCustomerDto{}, fmt.Errorf(readingError)
	}
	email = strings.TrimSpace(email)
	if email == "" {
		return requests.CreateCustomerDto{}, fmt.Errorf(emptyStrError)
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return requests.CreateCustomerDto{}, err
	}
	fmt.Print("Enter customer phone: ")
	phone, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateCustomerDto{}, fmt.Errorf(readingError)
	}
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return requests.CreateCustomerDto{}, fmt.Errorf(emptyStrError)
	}

	return requests.CreateCustomerDto{
		Firstname: firstname,
		Lastname:  lastname,
		Email:     email,
		Phone:     phone,
	}, nil
}
