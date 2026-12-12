package tabs

import (
	tea "charm.land/bubbletea/v2"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/section"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/tabs/testdata"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
)

type testModel struct {
	ctx  *context.ProgramContext
	tabs Model
}

type (
	initMsg        struct{}
	dataFetchedMsg struct{}
	changeTabsMsg  struct{}
)

func (m testModel) Init() tea.Cmd {
	return func() tea.Msg { return initMsg{} }
}

func (m testModel) Update(msg tea.Msg) (testModel, tea.Cmd) {
	var cmd tea.Cmd
	cmds := make([]tea.Cmd, 0)
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "l" || msg.String() == "right" {
			m.tabs.SetCurrSectionId(m.tabs.CurrSectionId() + 1)
		}
		if msg.String() == "h" || msg.String() == "left" {
			m.tabs.SetCurrSectionId(m.tabs.CurrSectionId() - 1)
		}

		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case initMsg:
		sections := make([]section.Section, 0)
		search := testdata.TestSection{Config: config.SectionConfig{Title: ""}}
		sections = append(sections, &search)
		for _, cfg := range m.ctx.Config.PRSections {
			s := testdata.TestSection{Config: config.SectionConfig{Title: cfg.Title}}
			cmds = append(cmds, s.SetIsLoading(true))
			sections = append(sections, &s)
		}
		m.tabs.SetSections(sections)
		cmds = append(cmds, m.tabs.SetAllLoading()...)

	case dataFetchedMsg:
		for _, tab := range m.tabs.sectionTabs {
			tab.section.SetIsLoading(false)
		}

	case changeTabsMsg:
		sections := make([]section.Section, 0)
		search := testdata.TestSection{Config: config.SectionConfig{Title: ""}}
		sections = append(sections, &search)
		for _, cfg := range m.ctx.Config.PRSections {
			s := testdata.TestSection{Config: config.SectionConfig{Title: cfg.Title + " New"}}
			cmds = append(cmds, s.SetIsLoading(true))
			sections = append(sections, &s)
		}
		m.tabs.SetSections(sections)
		cmds = append(cmds, m.tabs.SetAllLoading()...)
	}

	tm, cmd := m.tabs.Update(msg)
	m.tabs = tm
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m testModel) View() string {
	return m.tabs.View()
}
