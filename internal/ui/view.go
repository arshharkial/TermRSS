package ui

import (
	"github.com/charmbracelet/lipgloss"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

func (m Model) View() string {
	if m.err != nil {
		return m.err.Error()
	}

	var content string
	switch m.state {
	case feedListView:
		content = docStyle.Render(m.feedList.View())
	case articleListView:
		content = docStyle.Render(m.articleList.View())
	case articleReadingView:
		content = docStyle.Render(m.viewport.View())
	default:
		content = "Unknown state"
	}

	// Help view
	helpView := m.help.View(m.keys)
	return content + "\n" + helpView
}
