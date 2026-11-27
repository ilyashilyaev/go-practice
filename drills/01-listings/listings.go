package listings

import (
	"fmt"
	"strconv"
)

type Listing struct {
	ID    int
	City  string
	Price int
}

func FilterByBudget(listings []Listing, budget int) []Listing {
	result := make([]Listing, 0, len(listings))
	for _, listing := range listings {
		if listing.Price <= budget {
			result = append(result, listing)
		}
	}

	return result
}

func CountByCity(listings []Listing) map[string]int {
	cities := make(map[string]int)
	for _, listing := range listings {
		cities[listing.City] += 1
	}
	return cities
}

func ParsePrice(raw []string) ([]int, error) {
	result := make([]int, 0, len(raw))
	for idx, rawItem := range raw {
		price, err := strconv.Atoi(rawItem)
		if err != nil {
			return nil, fmt.Errorf("price at index %d: %w", idx, err)
		}
		result = append(result, price)
	}
	return result, nil
}
