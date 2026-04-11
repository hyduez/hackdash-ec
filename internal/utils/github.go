package utils

import (
	"encoding/json"
	"net/http"

	tea "charm.land/bubbletea/v2"
)

type GitHubUsersMsg struct{ Users []string }
type GitHubErrMsg struct{ Err error }

func FetchGitHubUsers() tea.Cmd {
	return func() tea.Msg {
		resp, err := http.Get("https://committers.top/rank_only/ecuador.json")
		if err != nil {
			return GitHubErrMsg{Err: err}
		}
		defer resp.Body.Close()

		var data struct {
			Users []string `json:"user"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return GitHubErrMsg{Err: err}
		}

		if len(data.Users) > 30 {
			data.Users = data.Users[:30]
		}

		return GitHubUsersMsg{Users: data.Users}
	}
}
