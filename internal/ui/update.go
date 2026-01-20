package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/arshharkial/termrss/internal/db"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jaytaylor/html2text"
	"github.com/pkg/browser"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Update list sizes
		h, v := docStyle.GetFrameSize()
		m.feedList.SetSize(msg.Width-h, msg.Height-v)
		m.articleList.SetSize(msg.Width-h, msg.Height-v)

		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height-v)
			m.viewport.YPosition = 0
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - v
		}

	case feedsLoadedMsg:
		items := make([]list.Item, len(msg.feeds))
		for i, f := range msg.feeds {
			// Populate Title with Title if exists, else URL
			t := f.Title
			if t == "" {
				t = f.URL
			}
			f.Title = t // Update original struct copy for list item
			items[i] = feedItem{f: f}
		}
		cmd = m.feedList.SetItems(items)
		cmds = append(cmds, cmd)

	case articlesLoadedMsg:
		items := make([]list.Item, len(msg.articles))
		for i, a := range msg.articles {
			items[i] = articleItem{a: a}
		}

		// Preserve selection index logic
		currentIdx := m.articleList.Index()
		cmd = m.articleList.SetItems(items)
		cmds = append(cmds, cmd)

		// Restore index if possible and valid
		if currentIdx >= 0 && currentIdx < len(items) {
			m.articleList.Select(currentIdx)
		}

		// Switch to article view after loading ONLY if coming from feed view?
		// If we are already reading or in list, we don't want to force switch/reset.
		if m.state != articleReadingView {
			m.state = articleListView
		}

	case errMsg:
		m.err = msg.err
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Quit):
			if m.state == feedListView {
				return m, tea.Quit
			} else if m.state == articleListView {
				m.state = feedListView
				return m, nil
			} else if m.state == articleReadingView {
				m.state = articleListView
				return m, nil
			}

		case key.Matches(msg, m.keys.Back):
			if m.state == articleListView {
				// If showing saved globally or strictly filtered, go back to normal feed list
				if m.showSaved {
					m.showSaved = false
					m.state = feedListView
					m.activeFeed = db.Feed{} // Clear active feed
					return m, nil
				}
				m.state = feedListView
			} else if m.state == articleReadingView {
				m.state = articleListView
			} else if m.state == feedListView && m.showSaved {
				// Clear global filter
				m.showSaved = false
				m.feedList.Title = "Feeds"
				return m, nil
			}
			return m, nil

		case key.Matches(msg, m.keys.Enter):
			if m.state == feedListView {
				i, ok := m.feedList.SelectedItem().(feedItem)
				if ok {
					m.activeFeed = i.f
					return m, loadArticles(m.db, m.activeFeed.ID, m.showSaved)
				}
			} else if m.state == articleListView {
				i, ok := m.articleList.SelectedItem().(articleItem)
				if ok {
					// Mark as read
					if !i.a.IsRead {
						i.a.IsRead = true
						m.db.Save(&i.a)
						// Refresh list item
						m.articleList.SetItem(m.articleList.Index(), articleItem{a: i.a})
					}

					m.activeArticle = i.a
					m.state = articleReadingView

					// Render content
					content := fmtArticle(m.activeArticle, m.width, m.showLineNumbers)
					m.viewport.SetContent(content)
				}
			}

		case key.Matches(msg, m.keys.OpenBrowser):
			if m.state == articleReadingView {
				browser.OpenURL(m.activeArticle.Link)
				return m, nil
			}

		case key.Matches(msg, m.keys.ToggleSaved):
			if m.state == articleListView {
				i, ok := m.articleList.SelectedItem().(articleItem)
				if ok {
					toBeSaved := !i.a.IsSaved
					i.a.IsSaved = toBeSaved
					m.db.Model(&i.a).Update("is_saved", toBeSaved)

					// Update list item
					m.articleList.SetItem(m.articleList.Index(), articleItem{a: i.a})
					return m, nil
				}
			} else if m.state == articleReadingView {
				m.activeArticle.IsSaved = !m.activeArticle.IsSaved
				m.db.Model(&m.activeArticle).Update("is_saved", m.activeArticle.IsSaved)
				return m, nil
			}

		case key.Matches(msg, m.keys.ToggleRead):
			if m.state == articleListView {
				i, ok := m.articleList.SelectedItem().(articleItem)
				if ok {
					i.a.IsRead = !i.a.IsRead // Toggle read status
					m.db.Model(&i.a).Update("is_read", i.a.IsRead)
					m.articleList.SetItem(m.articleList.Index(), articleItem{a: i.a})
					return m, nil
				}
			}

		case key.Matches(msg, m.keys.FilterSaved):
			m.showSaved = !m.showSaved
			if m.showSaved {
				// Load global saved articles
				m.state = articleListView
				m.activeFeed = db.Feed{} // No specific feed
				m.articleList.Title = "Saved Articles (Global)"
				return m, loadArticles(m.db, 0, true)
			} else {
				// Go back to feed list
				m.state = feedListView
				m.articleList.Title = "Articles"
				return m, nil
			}

		case key.Matches(msg, m.keys.ToggleLineNumbers):
			if m.state == articleReadingView {
				m.showLineNumbers = !m.showLineNumbers
				content := fmtArticle(m.activeArticle, m.width, m.showLineNumbers)
				m.viewport.SetContent(content)
				return m, nil
			}

		case key.Matches(msg, m.keys.Help):
			m.help.ShowAll = !m.help.ShowAll
		}

	case tickMsg:
		// Re-trigger tick
		cmd = tea.Tick(30*time.Second, func(t time.Time) tea.Msg {
			return tickMsg(t)
		})
		cmds = append(cmds, cmd)

		// Refresh data based on view
		if m.state == feedListView {
			// Reload feeds
			cmd = loadFeeds(m.feedMgr) // Use feedMgr here, not db directly based on model.go
			cmds = append(cmds, cmd)
		} else if m.state == articleListView || m.state == articleReadingView {
			// Reload articles for current feed (or global)
			// If we are reading, we still want to update the list in background
			if m.activeFeed.ID != 0 || m.showSaved {
				cmd = loadArticles(m.db, m.activeFeed.ID, m.showSaved)
				cmds = append(cmds, cmd)
			}
		}
	}

	// Update sub-models based on state
	switch m.state {
	case feedListView:
		m.feedList, cmd = m.feedList.Update(msg)
		cmds = append(cmds, cmd)
	case articleListView:
		m.articleList, cmd = m.articleList.Update(msg)
		cmds = append(cmds, cmd)
	case articleReadingView:
		m.viewport, cmd = m.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func fmtArticle(a db.Article, width int, showLineNumbers bool) string {
	// 1. Calculate Widths
	// Viewport Width = width parameter (screen width)
	// Target Content Width = 80 chars or 60% of screen, whichever is smaller?
	// Actually user prefers 60% constraint, but let's make it more readable.
	// Let's cap max width for readability (e.g., 100 chars).

	maxContentWidth := 100
	w := int(float64(width) * 0.6)
	if w > maxContentWidth {
		w = maxContentWidth
	}
	if w < 40 {
		w = width - 4 // Fallback
	}

	// Gutter Width: 4 digits + 1 padding/border
	gutterWidth := 5
	if !showLineNumbers {
		gutterWidth = 0
	}
	// Content Wrap Width MUST be strictly less than total w to account for gutter
	wrapWidth := w - gutterWidth - 2 // -2 for extra safety padding

	// 2. Styles
	titleStyle := lipgloss.NewStyle().
		Width(w).
		Bold(true).
		Foreground(lipgloss.Color("205")). // Pink
		Padding(0, 0, 1, gutterWidth)      // Left padding to align with text? Or Just aligned.
		// Let's align title with text body, so push it by gutterWidth

	metaStyle := lipgloss.NewStyle().
		Width(w).
		Foreground(lipgloss.Color("240")).
		Padding(0, 0, 1, gutterWidth)

	// Body Style: High contrast, off-white
	bodyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#EEEEEE")).
		Width(wrapWidth)

	// Gutter Style: Dimmed, Right Aligned
	gutterStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Width(4).
		Align(lipgloss.Right).
		MarginRight(1)

		// 3. Prepare Content
	raw := a.Description
	if a.Content != "" {
		raw = a.Content
	}

	text, err := html2text.FromString(raw, html2text.Options{PrettyTables: true})
	if err != nil {
		text = raw
	}

	// 4. Wrap and Layout
	// First, render the body text wrapped
	wrappedBody := bodyStyle.Render(text)
	lines := strings.Split(wrappedBody, "\n")

	var bodyBuilder strings.Builder

	for i, line := range lines {
		if showLineNumbers {
			// Render Gutter Number
			lineNum := fmt.Sprintf("%d", i+1)
			gutter := gutterStyle.Render(lineNum)
			bodyBuilder.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, gutter, line))
		} else {
			bodyBuilder.WriteString(line)
		}

		bodyBuilder.WriteRune('\n')
	}

	// 5. Final Assembly
	// Title and Meta are separate blocks above the guttered text
	title := titleStyle.Render(a.Title)
	meta := metaStyle.Render(a.PublishedAt.Format("Monday, 02 Jan 2006 15:04:05 MST"))

	return title + "\n" + meta + "\n" + bodyBuilder.String()
}
