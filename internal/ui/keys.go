package ui

import "github.com/charmbracelet/bubbles/key"

type KeyMap struct {
	Up                key.Binding
	Down              key.Binding
	Left              key.Binding
	Right             key.Binding
	Enter             key.Binding
	Back              key.Binding
	Quit              key.Binding
	ToggleSaved       key.Binding
	ToggleRead        key.Binding
	FilterSaved       key.Binding
	ToggleFull        key.Binding // Reuse for line numbers maybe? No, let's be explicit
	ToggleLineNumbers key.Binding
	OpenBrowser       key.Binding
	Help              key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up: key.NewBinding(
			key.WithKeys("k", "up"),
			key.WithHelp("k/↑", "move up"),
		),
		Down: key.NewBinding(
			key.WithKeys("j", "down"),
			key.WithHelp("j/↓", "move down"),
		),
		Left: key.NewBinding(
			key.WithKeys("h", "left"),
			key.WithHelp("h/←", "back/left"),
		),
		Right: key.NewBinding(
			key.WithKeys("l", "right"),
			key.WithHelp("l/→", "select/right"),
		),
		Enter: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select"),
		),
		Back: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "back"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
		ToggleSaved: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "toggle saved"),
		),
		ToggleRead: key.NewBinding(
			key.WithKeys("u"),
			key.WithHelp("u", "mark unread"),
		),
		FilterSaved: key.NewBinding(
			key.WithKeys("S"),
			key.WithHelp("S", "filter saved"),
		),
		ToggleLineNumbers: key.NewBinding(
			key.WithKeys("#"),
			key.WithHelp("#", "toggle info"),
		),
		OpenBrowser: key.NewBinding(
			key.WithKeys("o"),
			key.WithHelp("o", "open browser"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "toggle help"),
		),
	}
}

// ShortHelp returns keybindings to be shown in the mini help view. It's part of the help.KeyMap interface.
func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Back, k.Quit}
}

// FullHelp returns keybindings for the expanded help view. It's part of the help.KeyMap interface.
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Left, k.Right, k.Enter},
		{k.Back, k.Quit, k.Help},
		{k.ToggleSaved, k.ToggleRead, k.FilterSaved, k.OpenBrowser, k.ToggleLineNumbers},
	}
}
