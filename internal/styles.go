package internal

import "charm.land/lipgloss/v2"

type styles struct {
	doc         lipgloss.Style
	inactiveTab lipgloss.Style
	activeTab   lipgloss.Style
	tabFiller   lipgloss.Style
	window      lipgloss.Style
}

func initialStyles() *styles {
	highlightColor := lipgloss.Color("#D0A215")
	mutedColor := lipgloss.Color("#878580")
	activeBg := lipgloss.Color("#282726")

	s := new(styles)

	s.doc = lipgloss.NewStyle().
		Padding(2, 4).
		Align(lipgloss.Center)

	baseTab := lipgloss.NewStyle().
		Padding(0, 3).
		Height(1)

	s.inactiveTab = baseTab.
		Foreground(mutedColor)

	s.activeTab = baseTab.
		Foreground(highlightColor).
		Background(activeBg).
		Bold(true)

	s.tabFiller = lipgloss.NewStyle().
		Foreground(highlightColor)

	s.window = lipgloss.NewStyle().
		Padding(1, 5)

	return s
}
