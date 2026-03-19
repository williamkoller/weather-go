package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type WeatherResponse struct {
	Name string `json:"name"`
	Main struct {
		Temp     float64 `json:"temp"`
		Humidity int     `json:"humidity"`
	} `json:"main"`
	Weather []struct {
		Description string `json:"description"`
	} `json:"weather"`
}

func getWeather(city string, apiKey string) (*WeatherResponse, error) {
	url := fmt.Sprintf(
		"https://api.openweathermap.org/data/2.5/weather?q=%s&units=metric&appid=%s&lang=pt_br",
		city,
		apiKey,
	)

	resp, err := http.Get(url)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API retornou status %d", resp.StatusCode)
	}

	var weather WeatherResponse

	err = json.NewDecoder(resp.Body).Decode(&weather)

	if err != nil {
		return nil, err
	}

	return &weather, nil
}

func main() {
	_ = godotenv.Load()
	if len(os.Args) < 2 {
		fmt.Println("Uso: weather <cidade>")
		return
	}

	city := os.Args[1]

	apiKey := os.Getenv("OPENWEATHER_API_KEY")

	if apiKey == "" {
		fmt.Println("Erro: OPENWEATHER_API_KEY não definido")
		return
	}

	weather, err := getWeather(city, apiKey)

	if err != nil {
		fmt.Printf("Erro ao obter dados do clima: %v\n", err)
		return
	}

	fmt.Printf("\nClima em %s\n", weather.Name)
	fmt.Printf("Temperatura: %.1f°C\n", weather.Main.Temp)
	if len(weather.Weather) > 0 {
		fmt.Printf("Condições: %s\n", weather.Weather[0].Description)
	}
	fmt.Printf("Umidade: %d%%\n\n", weather.Main.Humidity)
}
