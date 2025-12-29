package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/trng-tr/golab6/internal2/app/dtos/requests"
)

const (
	readingError  string = "error: reading input"
	emptyStrError string = "error: empty string input"
	convertError  string = "error: converting input"
)

func inputProduct() (requests.CreateProductDto, error) {
	fmt.Print("input le nom de produit: ")
	prodName, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateProductDto{}, errors.New(readingError)
	}
	prodName = strings.TrimSpace(prodName)
	if prodName == "" {
		return requests.CreateProductDto{}, errors.New(emptyStrError)
	}
	fmt.Print("input la description du produit: ")
	prodDesc, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateProductDto{}, errors.New(readingError)
	}
	prodDesc = strings.TrimSpace(prodDesc)
	if prodDesc == "" {
		return requests.CreateProductDto{}, errors.New(emptyStrError)
	}
	fmt.Print("input unit price du produit: ")
	priceString, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateProductDto{}, errors.New(readingError)
	}
	priceString = strings.TrimSpace(priceString)
	if priceString == "" {
		return requests.CreateProductDto{}, errors.New(emptyStrError)
	}
	up, err := strconv.ParseFloat(priceString, 64)
	if err != nil {
		return requests.CreateProductDto{}, errors.New(convertError)
	}
	fmt.Print("input currency: ")
	curr, err := streamReader.ReadString('\n')
	if err != nil {
		return requests.CreateProductDto{}, errors.New(readingError)
	}
	curr = strings.TrimSpace(curr)
	if curr == "" {
		return requests.CreateProductDto{}, errors.New(emptyStrError)
	}

	return requests.CreateProductDto{
		ProductName: prodName,
		Description: prodDesc,
		UnitPrice:   up,
		Currency:    curr,
	}, nil
}
