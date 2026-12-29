package table

import (
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/constants"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/theme"
)

func newTestContext(compact bool) context.ProgramContext {
	cfg := &config.Config{
		Theme: &config.ThemeConfig{},
	}
	cfg.Theme.Ui.Table.Compact = compact
	cfg.Theme.Ui.Table.ShowSeparator = false
	t := *theme.DefaultTheme
	ctx := context.ProgramContext{
		Config: cfg,
		Theme:  t,
	}
	ctx.Styles = context.InitStyles(t)
	return ctx
}

func TestRenderRowSingleLineCJKTruncation(t *testing.T) {
	colWidth := 30
	ctx := newTestContext(true)
	cols := []Column{
		{Title: "Title", Width: &colWidth},
	}
	cjkTitle := "docs: 收敛播放、设备测试与推理接口契约 [CI SKIP]"
	m := NewModel(
		ctx,
		constants.Dimensions{Width: colWidth, Height: 10},
		time.Now(),
		time.Now(),
		cols,
		[]Row{{cjkTitle}},
		"PRs",
		nil,
		"",
		false,
	)

	headerCols := m.renderHeaderColumns()
	rendered := m.renderRow(0, headerCols)
	plain := ansi.Strip(rendered)

	assert.LessOrEqual(t, lipgloss.Width(plain), colWidth, "rendered row should fit within column width")
	assert.Contains(t, plain, "docs: 收敛播放", "CJK text after space must not be dropped by word wrapping")
	assert.Contains(t, plain, constants.Ellipsis, "truncated single-line cell should end with ellipsis")
}

func TestRenderRowSingleLinePureCJKAndShortTitle(t *testing.T) {
	colWidth := 20
	ctx := newTestContext(true)
	cols := []Column{
		{Title: "Title", Width: &colWidth},
	}
	m := NewModel(
		ctx,
		constants.Dimensions{Width: colWidth, Height: 10},
		time.Now(),
		time.Now(),
		cols,
		[]Row{
			{"收敛播放设备测试与推理接口契约"},
			{"short title"},
		},
		"PRs",
		nil,
		"",
		false,
	)

	headerCols := m.renderHeaderColumns()

	pureCJK := ansi.Strip(m.renderRow(0, headerCols))
	assert.LessOrEqual(t, lipgloss.Width(pureCJK), colWidth)
	assert.Contains(t, pureCJK, "收敛播放")
	assert.Contains(t, pureCJK, constants.Ellipsis)

	short := ansi.Strip(m.renderRow(1, headerCols))
	assert.Contains(t, short, "short title")
	assert.NotContains(t, short, constants.Ellipsis)
}

func TestRenderRowNonCompactPreservesTwoLineWrap(t *testing.T) {
	colWidth := 20
	ctx := newTestContext(false)
	cols := []Column{
		{Title: "Title", Width: &colWidth},
	}
	m := NewModel(
		ctx,
		constants.Dimensions{Width: colWidth, Height: 10},
		time.Now(),
		time.Now(),
		cols,
		[]Row{{"first line second line"}},
		"Issues",
		nil,
		"",
		false,
	)

	headerCols := m.renderHeaderColumns()
	plain := ansi.Strip(m.renderRow(0, headerCols))

	require.Contains(t, plain, "first line")
	assert.Contains(t, plain, "second", "non-compact 2-line cells should continue wrapping onto line 2")
}
