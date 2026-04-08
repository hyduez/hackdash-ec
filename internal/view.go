package internal

import tea "charm.land/bubbletea/v2"

func (m model) View() tea.View {
	v := tea.NewView("Hello world")
	v.AltScreen = true

	if m.state == weatherView {
		v.Content = "weather"
	}

	if m.state == githubView {
		v.Content = "github"
	}

	return v
}
