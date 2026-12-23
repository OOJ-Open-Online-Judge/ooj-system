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
	country             = "BRA"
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
	exp := "{dougalves, dougalves@gmail.com, Douglas, BRA, Sao Paulo, UFCG, 1500, true}"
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

func TestFnNewInvalidEmail(t *testing.T) {
	invalidEmail := "iamnotavalidemail"
	_, err := contestant.New(handle, invalidEmail, pass, name, &country, &city, &university)
	if err == nil {
		t.Fatalf("Unexpected struct creation, an error was expected when trying to create with email %v", invalidEmail)
	}
}

func TestFnNewWeakPassword(t *testing.T) {
	weakPass := "pass123"
	_, err := contestant.New(handle, email, weakPass, name, &country, &city, &university)
	if err == nil {
		t.Fatalf("Unexpected struct creation, an error was expected when trying to create with a weakpass %v", weakPass)
	}
}

func TestFnNewNameWithEmojis(t *testing.T) {
	invalidName := ")())(;;;/?iamaninvalidname🤣🤣🤣🤣🤪👻"
	_, err := contestant.New(handle, email, pass, invalidName, &country, &city, &university)
	if err == nil {
		t.Fatalf("Unexpected struct creation, an error was expected when trying to create with a an invalid name %v", invalidName)
	}
}

func TestFnNewNonExistentCountry(t *testing.T) {
	invalidCountry := "ABC"
	_, err := contestant.New(handle, email, pass, name, &invalidCountry, &city, &university)
	if err == nil {
		t.Fatalf("Unexpected struct creation, an error was expected when trying to create with a an invalid country code %v", invalidCountry)
	}
}

func TestFnNewCountryNotCountryCode(t *testing.T) {
	invalidCountry := "iamnota3charcountrycode"
	_, err := contestant.New(handle, email, pass, name, &invalidCountry, &city, &university)
	if err == nil {
		t.Fatalf("Unexpected struct creation, an error was expected when trying to create with a an invalid country code %v", invalidCountry)
	}
}

func TestFnNewInvalidCity(t *testing.T) {
	invalidCity := "acitycannothaveanemoji🤡initsname"
	_, err := contestant.New(handle, email, pass, name, &country, &invalidCity, &university)
	if err == nil {
		t.Fatalf("Unexpected struct creation, an error was expected when trying to create with a an invalid city name %v", invalidCity)
	}
}

func TestFnNewInvalidUniversity(t *testing.T) {
	invalidUniversity := "auniversitycannothaveanemoji🤡initsname"
	_, err := contestant.New(handle, email, pass, name, &country, &city, &invalidUniversity)
	if err == nil {
		t.Fatalf("Unexpected struct creation, an error was expected when trying to create with a an invalid university name %v", invalidUniversity)
	}
}
