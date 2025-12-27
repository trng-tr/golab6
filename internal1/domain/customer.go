package domain

type Customer struct {
	Id        string
	Firstname string
	Lastname  string
	Email     string
	Phone     string
	Address   *Address
	CreatedAt string
	UpdatedAt string
}
