package components

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"

	"github.com/dlvhdr/gh-dash/v4/internal/tui/constants"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
)

// RenderEmptyCell renders the placeholder for a table cell that has no value.
func RenderEmptyCell(ctx *context.ProgramContext) string {
	return ctx.Styles.Common.FaintTextStyle.Render(constants.EmptyCell)
}

func RenderIssueTitle(
	ctx *context.ProgramContext,
	state string,
	title string,
	number int,
) string {
	prNumber := ""
	if ctx.Config.Theme.Ui.Table.Compact {
		prNumber = fmt.Sprintf("#%d ", number)
		var prNumberFg compat.AdaptiveColor
		if state != "OPEN" {
			prNumberFg = ctx.Theme.FaintText
		} else {
			prNumberFg = ctx.Theme.SecondaryText
		}
		prNumber = lipgloss.NewStyle().Foreground(prNumberFg).Render(prNumber)
		// TODO: hack - see issue https://github.com/charmbracelet/lipgloss/issues/144
		// Provide ability to prevent insertion of Reset sequence #144
		prNumber = strings.ReplaceAll(prNumber, "\x1b[0m", "")
		prNumber = strings.ReplaceAll(prNumber, "\x1b[m", "")
	}

	rTitle := ctx.Theme.GetIssueTextStyle().Bold(true).Render(title)

	res := fmt.Sprintf("%s%s", prNumber, rTitle)
	return res
}
