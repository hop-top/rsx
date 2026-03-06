package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"hop.top/rsx/internal/model"
)

type item struct {
	title string
	desc  string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

type Model struct {
	list list.Model
}

func New(results []model.AnalysisResult) Model {
	items := make([]list.Item, 0, len(results))
	for _, result := range results {
		items = append(items, item{
			title: fmt.Sprintf("%s/%s", result.Repo.Owner, result.Repo.Name),
			desc:  fmt.Sprintf("score %.1f policy %s", result.Scores.Overall, result.Policy.Profile),
		})
	}
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "rsx cached analyses"
	return Model{list: l}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height)
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	return m.list.View()
}
