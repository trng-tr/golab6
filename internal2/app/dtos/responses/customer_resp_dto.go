package responses

import (
	"fmt"

	"github.com/trng-tr/golab6/internal2/domain"
)

type CustomerResponseDTO struct {
	Customer *domain.Customer
	Address  *domain.Address
}

func ToCustomerResponseDTO(c *domain.Customer, d *domain.Address) *CustomerResponseDTO {
	return &CustomerResponseDTO{
		Customer: c,
		Address:  d,
	}
}
func (c CustomerResponseDTO) String() string {
	return fmt.Sprintf(`Customer: {
 Id: %s
 FirstName: %s
 LastName: %s
 Email: %s
 Phone: %s
 Address: {
  Id: %s,
  N°: %s
  Street: %s
  Zip Code: %s
  City: %s	
  State: %s	
  Country: %s
  Complement: %s	
 }
 Creation Date: %s
 Update Date: %s
}`,
		c.Customer.Id, c.Customer.Firstname, c.Customer.Lastname, c.Customer.Email,
		c.Customer.Phone, c.Address.Id, c.Address.StreetNumber, c.Address.StreetName,
		c.Address.ZipCode, c.Address.City, c.Address.State, c.Address.Country,
		c.Address.Complement, c.Customer.CreatedAt, c.Customer.UpdatedAt,
	)
}
