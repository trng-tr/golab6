package domain

import (
	"fmt"
)

func (c *Customer) String() string {
	return fmt.Sprintf(
		`Customer {
  Id: %s
  Firstname: %s
  Lastname: %s
  Email: %s
  Phone: %s
  Address: {
    Id: %s
    StreetNumber: %s
    Street: %s
    Zip: %s
    City: %s
    Region: %s
    Country: %s
  }
  CreatedAt: %s
  UpdatedAt: %s
}`,
		c.Id,
		c.Firstname,
		c.Lastname,
		c.Email,
		c.Phone,
		c.Address.Id,
		c.Address.StreetNumber,
		c.Address.Street,
		c.Address.Zip,
		c.Address.City,
		c.Address.Region,
		c.Address.Country,
		c.CreatedAt,
		c.UpdatedAt,
	)
}
