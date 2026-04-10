package utils

import (
	"fmt"
	"io"
	"net/http"
	"time"

	tea "charm.land/bubbletea/v2"
)

type WeatherMsg string

func FetchWeather() tea.Cmd {
	return func() tea.Msg {
		req, err := http.NewRequest("GET", "https://wttr.in/guayaquil", nil)
		if err != nil {
			return WeatherMsg("Error creating request: " + err.Error())
		}

		req.Header.Set("User-Agent", "curl/8.0.0")

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return WeatherMsg("Error fetching weather:\n" + err.Error())
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return WeatherMsg(fmt.Sprintf("HTTP error %d", resp.StatusCode))
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return WeatherMsg("Error reading response:\n" + err.Error())
		}

		return WeatherMsg(body)
	}
}
