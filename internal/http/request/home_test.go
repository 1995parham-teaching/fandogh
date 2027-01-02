package request_test

import (
	"testing"

	"github.com/1995parham-teaching/fandogh/internal/http/request"
)

const (
	goodValue       = "good"
	goodTitle       = "sweet"
	goodLocation    = "127.0.0.1"
	goodDescription = "very good home"
)

// nolint: funlen
func TestNewHomeValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		rq      request.NewHome
		isValid bool
	}{
		{
			rq: request.NewHome{
				Title:           "",
				Location:        "",
				Description:     "",
				Peoples:         0,
				Room:            "",
				Bed:             "",
				Rooms:           0,
				Bathrooms:       0,
				Smoking:         false,
				Guest:           false,
				Pet:             false,
				BillsIncluded:   false,
				Contract:        "",
				SecurityDeposit: 0,
				Price:           0,
				Photos:          nil,
			},
			isValid: false,
		},
		{
			rq: request.NewHome{
				Title:           goodTitle,
				Location:        goodLocation,
				Description:     goodDescription,
				Peoples:         4,
				Room:            goodValue,
				Bed:             "single",
				Rooms:           3,
				Bathrooms:       1,
				Smoking:         false,
				Guest:           false,
				Pet:             false,
				BillsIncluded:   false,
				Contract:        goodValue,
				SecurityDeposit: 100,
				Price:           100,
				Photos:          nil,
			},
			isValid: true,
		},
		{
			rq: request.NewHome{
				Title:           goodTitle,
				Location:        goodLocation,
				Description:     goodDescription,
				Peoples:         4,
				Room:            goodValue,
				Bed:             "s",
				Rooms:           3,
				Bathrooms:       1,
				Smoking:         false,
				Guest:           false,
				Pet:             false,
				BillsIncluded:   false,
				Contract:        goodValue,
				SecurityDeposit: 100,
				Price:           100,
				Photos:          nil,
			},
			isValid: false,
		},
	}

	for _, c := range cases {
		err := c.rq.Validate()
		if c.isValid && err != nil {
			t.Fatalf("valid request %+v has error %s", c.rq, err)
		}

		if !c.isValid && err == nil {
			t.Fatalf("invalid request %+v has no error", c.rq)
		}
	}
}

func TestNewHomeNumbers(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		deposit int
		price   int
		isValid bool
	}{
		{name: "no deposit", deposit: 0, price: 100, isValid: true},
		{name: "negative deposit", deposit: -1, price: 100, isValid: false},
		{name: "negative price", deposit: 100, price: -1, isValid: false},
		{name: "no price", deposit: 100, price: 0, isValid: false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			rq := request.NewHome{
				Title:           goodTitle,
				Location:        goodLocation,
				Description:     goodDescription,
				Peoples:         4,
				Room:            goodValue,
				Bed:             "single",
				Rooms:           3,
				Bathrooms:       1,
				Smoking:         false,
				Guest:           false,
				Pet:             false,
				BillsIncluded:   false,
				Contract:        goodValue,
				SecurityDeposit: c.deposit,
				Price:           c.price,
				Photos:          nil,
			}

			if err := rq.Validate(); (err == nil) != c.isValid {
				t.Fatalf("deposit %d and price %d: %v", c.deposit, c.price, err)
			}
		})
	}
}
