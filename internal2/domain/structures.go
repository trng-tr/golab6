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
	CreatedAt   string
	UpdatedAt   string
	IsActive    bool
}

type Price struct {
	UnitPrice float64
	Currency  string
}
type Stock struct {
	Id        string
	ProductId string
	Quantity  float64
	UpdatedAt string
}

type Order struct {
	Id         string
	CustomerId string
	CreatedAt  string
}
type OrderLine struct {
	Id        string
	OderId    string
	ProductId string
	Quantity  float64
}
