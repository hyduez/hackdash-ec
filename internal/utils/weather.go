package utils

import (
	"fmt"
	"io"
	"net/http"
	"time"

	tea "charm.land/bubbletea/v2"
)

type WeatherMsg string

type WeatherErr struct {
	Err error
}

func FetchWeather() tea.Cmd {
	return func() tea.Msg {
		req, err := http.NewRequest("GET", "https://wttr.in/guayaquil", nil)
		if err != nil {
			return WeatherErr{err}
		}

		req.Header.Set("User-Agent", "curl/8.0.0")

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return WeatherErr{err}
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return WeatherMsg(fmt.Sprintf("HTTP error %d", resp.StatusCode))
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return WeatherErr{err}
		}

		return WeatherMsg(body)
	}
}
