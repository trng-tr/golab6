package domain

type Customer struct {
	Id        string
	Firstname string
	Lastname  string
	Email     string
	Phone     string
	AddressId string
	CreatedAt string
	UpdatedAt string
}

type Address struct {
	Id           string
	StreetNumber string
	StreetName   string
	ZipCode      string
	City         string
	State        string
	Country      string
	Complement   string
}
type Product struct {
	Id          string
	Sku         string
	ProductName string
	Description string
	Price       Price
	Stock       Stock
	CreatedAt   string
	UpdatedAt   string
	IsActive    bool
}

type Price struct {
	UnitPrice string
	Currency  string
}
type Stock struct {
	Id       string
	Quantity float64
}
