package contestant_test

import (
	"fmt"
	"ooj-system/internal/contestant"
	"testing"
)

var (
	handle              = "dougalves"
	email               = "dougalves@gmail.com"
	pass                = "MyStrongP4ss"
	name                = "Douglas"
	country             = "Brazil"
	city                = "Sao Paulo"
	university          = "UFCG"
	rating        int16 = 1500
	emailVerified       = true
)

func createSampleContestant() *contestant.Contestant {
	return &contestant.Contestant{
		handle, email, pass, name, &country, &city, &university, rating, emailVerified,
	}
}

func TestFnString(t *testing.T) {
	c := createSampleContestant()
	out := fmt.Sprint(c)
	exp := "{dougalves, dougalves@gmail.com, Douglas, Brazil, Sao Paulo, UFCG, 1500, true}"
	if out != exp {
		t.Fatalf("Unexpected return of string function:\nout:%v\nexp:%v\n", out, exp)
	}
}

func TestFnNewWithValidValues(t *testing.T) {
	_, err := contestant.New(handle, email, pass, name, &country, &city, &university)
	if err != nil {
		t.Fatalf("Failed to create struct with valid values, err: %v", err)
	}
}
