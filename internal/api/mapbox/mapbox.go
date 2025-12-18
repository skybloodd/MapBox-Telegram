package mapbox

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type Client struct {
	accessToken string
	httpClient  *http.Client
}

type GeocodeResponse struct {
	Type     string    `json:"type"`
	Features []Feature `json:"features"`
}

type Feature struct {
	Type      string    `json:"type"`
	PlaceName string    `json:"place_name"`
	Center    []float64 `json:"center"`
	Context   []Context `json:"context"`
}

type Context struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type DirectionsResponse struct {
	Routes []Route `json:"routes"`
}

type Route struct {
	Distance float64  `json:"distance"`
	Duration float64  `json:"duration"`
	Geometry Geometry `json:"geometry"`
}

type Geometry struct {
	Coordinates [][]float64 `json:"coordinates"`
}

func NewClient(accessToken string) *Client {
	return &Client{
		accessToken: accessToken,
		httpClient:  &http.Client{},
	}
}

func (c *Client) Geocode(address string) (*GeocodeResponse, error) {
	baseURL := "https://api.mapbox.com/geocoding/v5/mapbox.places/"
	encodedAddress := url.QueryEscape(address)
	apiURL := fmt.Sprintf("%s%s.json?access_token=%s&limit=5", baseURL, encodedAddress, c.accessToken)

	resp, err := c.httpClient.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("помилка HTTP запиту: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("помилка читання відповіді: %v", err)
	}

	var geocodeResp GeocodeResponse
	err = json.Unmarshal(body, &geocodeResp)
	if err != nil {
		return nil, fmt.Errorf("помилка парсингу JSON: %v", err)
	}

	if len(geocodeResp.Features) == 0 {
		return nil, fmt.Errorf("адресу не знайдено")
	}

	return &geocodeResp, nil
}

func (c *Client) GetDirections(fromLon, fromLat, toLon, toLat float64) (*DirectionsResponse, error) {
	baseURL := "https://api.mapbox.com/directions/v5/mapbox/driving/"
	coordinates := fmt.Sprintf("%.6f,%.6f;%.6f,%.6f", fromLon, fromLat, toLon, toLat)
	apiURL := fmt.Sprintf("%s%s?access_token=%s&geometries=geojson", baseURL, coordinates, c.accessToken)

	resp, err := c.httpClient.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("помилка HTTP запиту: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("помилка читання відповіді: %v", err)
	}

	var directionsResp DirectionsResponse
	err = json.Unmarshal(body, &directionsResp)
	if err != nil {
		return nil, fmt.Errorf("помилка парсингу JSON: %v", err)
	}

	if len(directionsResp.Routes) == 0 {
		return nil, fmt.Errorf("маршрут не знайдено")
	}

	return &directionsResp, nil
}

func (c *Client) GetStaticMapURL(fromLon, fromLat, toLon, toLat float64) string {
	return fmt.Sprintf(
		"https://api.mapbox.com/styles/v1/mapbox/streets-v11/static/pin-s-a+ff0000(%.6f,%.6f),pin-s-b+0000ff(%.6f,%.6f)/auto/800x600?access_token=%s",
		fromLon, fromLat, toLon, toLat, c.accessToken,
	)
}
