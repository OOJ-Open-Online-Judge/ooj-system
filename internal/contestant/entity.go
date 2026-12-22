package contestant

import (
	"fmt"
	"reflect"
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
	s, v := "", reflect.ValueOf(c)
	for i := 0; i < v.NumField(); i += 1 {
		field := v.Type().Field(i).Name
		value := v.Field(i).Interface()
		if field == "Password" {
			continue
		}
		s += fmt.Sprintf("%s: %v", field, value)
	}
	return fmt.Sprintf("Contestant{%s}", s)
}
