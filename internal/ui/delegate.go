package ui

import (
	"io"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

type articleDelegate struct {
	list.DefaultDelegate
	unreadTitle lipgloss.Style
	readTitle   lipgloss.Style
}

func newArticleDelegate() articleDelegate {
	d := list.NewDefaultDelegate()
	d.ShowDescription = true
	d.SetSpacing(0)

	return articleDelegate{
		DefaultDelegate: d,
		// Bright styling for unread
		unreadTitle: d.Styles.NormalTitle.Copy().Foreground(lipgloss.Color("205")).Bold(true),
		// Dim styling for read
		readTitle: d.Styles.NormalTitle.Copy().Foreground(lipgloss.Color("240")).Bold(false),
	}
}

func (d articleDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	a, ok := item.(articleItem)
	if !ok {
		return
	}

	if a.a.IsRead {
		d.Styles.NormalTitle = d.readTitle
		d.Styles.SelectedTitle = d.readTitle.Copy().Foreground(lipgloss.Color("229")) // Keep selected color but dim bold? Or just use selected style?
		// Let's just override NormalTitle for now. Selected usually has its own specific color.
		// If we want "Read" items to look different even when selected, we need to handle that.
		// For now, let's essentially say "if read, normal title is dim".
	} else {
		d.Styles.NormalTitle = d.unreadTitle
	}

	// Check if saved
	if a.a.IsSaved {
		d.Styles.NormalTitle = d.Styles.NormalTitle.Copy().Foreground(lipgloss.Color("220")) // Gold for saved?
	}

	d.DefaultDelegate.Render(w, m, index, item)
}
