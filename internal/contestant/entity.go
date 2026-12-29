package contestant

import (
	"fmt"
	"ooj-system/internal/validation"

	ozzo "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

type Contestant struct {

	// mandatory
	Handle   string
	Email    string
	Password string
	Name     string

	// nullable
	Country    *string
	City       *string
	University *string

	// not sent on json
	Rating        int16
	EmailVerified bool
}

// being careful when logging the user password
func (c *Contestant) String() string {
	tryDeref := func(ptr *string) string {
		if ptr == nil {
			return "<nil>"
		}
		return *ptr
	}
	return fmt.Sprintf(
		"{%v, %v, %v, %v, %v, %v, %v, %v}",
		c.Handle,
		c.Email,
		c.Name,
		tryDeref(c.Country),
		tryDeref(c.City),
		tryDeref(c.University),
		c.Rating,
		c.EmailVerified,
	)
}

func (c *Contestant) Validate() error {
	return ozzo.ValidateStruct(c,
		ozzo.Field(&c.Handle, ozzo.RuneLength(3, 32), is.PrintableASCII),
		ozzo.Field(&c.Email, ozzo.RuneLength(1, 255), is.Email),
		ozzo.Field(&c.Password, ozzo.RuneLength(8, 32), is.PrintableASCII, validation.ValidPassword),
		ozzo.Field(&c.Name, ozzo.RuneLength(1, 255), validation.ValidName),
		ozzo.Field(&c.Country, ozzo.RuneLength(1, 255), is.CountryCode3),
		ozzo.Field(&c.City, ozzo.RuneLength(1, 255), validation.ValidName),
		ozzo.Field(&c.University, ozzo.RuneLength(1, 255), validation.ValidName),
	)
}

func New(handle, email, password, name string, country, city, university *string) (*Contestant, error) {
	contestant := Contestant{
		handle,
		email,
		password,
		name,
		country,
		city,
		university,
		1500,
		false,
	}
	err := contestant.Validate()
	if err != nil {
		return nil, err
	}
	return &contestant, nil
}
