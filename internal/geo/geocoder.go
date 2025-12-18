package geo

import (
	"fmt"
	"strconv"
	"strings"
)

type Location struct {
	Latitude  float64
	Longitude float64
	PlaceName string
}

func ParseCoordinates(input string) (*Location, error) {
	parts := strings.Split(input, ",")
	if len(parts) != 2 {
		return nil, fmt.Errorf("неправильний формат координат")
	}

	lat, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	if err != nil {
		return nil, fmt.Errorf("неправильна широта")
	}

	lon, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return nil, fmt.Errorf("неправильна довгота")
	}

	if lat < -90 || lat > 90 {
		return nil, fmt.Errorf("широта має бути в діапазоні -90 до 90")
	}

	if lon < -180 || lon > 180 {
		return nil, fmt.Errorf("довгота має бути в діапазоні -180 до 180")
	}

	return &Location{
		Latitude:  lat,
		Longitude: lon,
		PlaceName: fmt.Sprintf("%.6f, %.6f", lat, lon),
	}, nil
}

func IsCoordinates(input string) bool {
	parts := strings.Split(input, ",")
	if len(parts) != 2 {
		return false
	}

	_, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	_, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)

	return err1 == nil && err2 == nil
}
