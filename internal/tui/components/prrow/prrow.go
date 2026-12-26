package prrow

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
	"github.com/charmbracelet/x/ansi"
	checks "github.com/dlvhdr/x/gh-checks"

	"github.com/dlvhdr/gh-dash/v4/internal/format"
	"github.com/dlvhdr/gh-dash/v4/internal/git"
	ansiutils "github.com/dlvhdr/gh-dash/v4/internal/tui/ansi"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/common"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/table"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/constants"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
)

type PullRequest struct {
	Ctx            *context.ProgramContext
	Data           *Data
	Branch         git.Branch
	Columns        []table.Column
	ShowAuthorIcon bool
}

func (pr *PullRequest) getTextStyle() lipgloss.Style {
	return pr.Ctx.Theme.GetIssueTextStyle()
}

// renderLinkedIssues renders the number of issues the PR fixes -- or the empty-cell placeholder, if it fixes none.
func (pr *PullRequest) renderLinkedIssues() string {
	if pr.Data == nil || pr.Data.Primary == nil || pr.Data.Primary.LinkedIssues.TotalCount == 0 {
		return components.RenderEmptyCell(pr.Ctx)
	}
	return pr.Ctx.Styles.Common.FaintTextStyle.Render(
		fmt.Sprintf("%d", pr.Data.Primary.LinkedIssues.TotalCount),
	)
}

// HasConflicts reports whether the PR is open and GitHub found conflicts with its base branch. GitHub computes that
// lazily, so a PR whose mergeability it hasn't computed yet reports no conflicts.
func (pr *PullRequest) HasConflicts() bool {
	if pr.Data == nil || pr.Data.Primary == nil {
		return false
	}
	return pr.Data.Primary.State == "OPEN" && pr.Data.Primary.Mergeable == "CONFLICTING"
}

// renderConflicts renders a warning icon if the PR has conflicts with its base branch -- or the empty-cell
// placeholder, if it doesn't.
func (pr *PullRequest) renderConflicts() string {
	if !pr.HasConflicts() {
		return components.RenderEmptyCell(pr.Ctx)
	}
	return lipgloss.NewStyle().Foreground(pr.Ctx.Theme.WarningText).Render(constants.ConflictIcon)
}

// UnresolvedThreads is the number of the PR's review threads that aren't resolved. That comes from the enriched query,
// since fetching every thread's state for every PR would slow down the PR list -- so it's 0 until the PR's been enriched.
func (pr *PullRequest) UnresolvedThreads() int {
	if pr.Data == nil || !pr.Data.IsEnriched {
		return 0
	}
	return pr.Data.Enriched.ReviewThreads.UnresolvedCount()
}

// renderCommits renders the number of commits in the PR -- or the empty-cell placeholder, if it isn't known.
func (pr *PullRequest) renderCommits() string {
	if pr.Data == nil || pr.Data.Primary == nil || pr.Data.Primary.Commits.TotalCount == 0 {
		return components.RenderEmptyCell(pr.Ctx)
	}
	return pr.Ctx.Styles.Common.FaintTextStyle.Render(
		format.FormatNumber(pr.Data.Primary.Commits.TotalCount),
	)
}

// renderNumComments renders the number of the PR's comments and review threads -- or the empty-cell placeholder, if
// it has none. If any of those threads are unresolved, their number comes first, in the warning color: "1/5" is 1
// unresolved thread out of 5 comments and threads.
func (pr *PullRequest) renderNumComments() string {
	if pr.Data == nil || pr.Data.Primary == nil {
		return "-"
	}

	numCommentsStyle := pr.Ctx.Styles.Common.FaintTextStyle
	total := pr.Data.Primary.Comments.TotalCount + pr.Data.Primary.ReviewThreads.TotalCount
	if total == 0 {
		return components.RenderEmptyCell(pr.Ctx)
	}
	unresolved := pr.UnresolvedThreads()
	if unresolved == 0 {
		return numCommentsStyle.Render(fmt.Sprintf("%d", total))
	}

	// The table paints a selected row's background around each cell's content, so a reset between the unresolved
	// count and the total would clear that background behind the total.
	unresolvedCount := ansiutils.RemoveLastReset(
		lipgloss.NewStyle().
			Foreground(pr.Ctx.Theme.WarningText).
			Render(fmt.Sprintf("%d", unresolved)),
	)
	return unresolvedCount + numCommentsStyle.Render(fmt.Sprintf("/%d", total))
}

func (pr *PullRequest) renderReviewStatus() string {
	if pr.Data.Primary == nil {
		return "-"
	}
	reviewCellStyle := pr.getTextStyle()
	if pr.Data.Primary.ReviewDecision == "APPROVED" {
		reviewCellStyle = reviewCellStyle.Foreground(
			pr.Ctx.Theme.SuccessText,
		)
		return reviewCellStyle.Render(constants.ApprovedIcon)
	}

	if pr.Data.Primary.ReviewDecision == "CHANGES_REQUESTED" {
		reviewCellStyle = reviewCellStyle.Foreground(
			pr.Ctx.Theme.ErrorText,
		)
		return reviewCellStyle.Render(constants.ChangesRequestedIcon)
	}

	if pr.Data.Primary.Reviews.TotalCount > 0 {
		return reviewCellStyle.Render(pr.Ctx.Styles.Common.CommentGlyph)
	}

	return reviewCellStyle.Render(pr.Ctx.Styles.Common.WaitingGlyph)
}

func (pr *PullRequest) renderState() string {
	mergeCellStyle := lipgloss.NewStyle()

	if pr.Data.Primary == nil {
		return mergeCellStyle.Foreground(pr.Ctx.Theme.SuccessText).Render("󰜛")
	}

	switch pr.Data.Primary.State {
	case "OPEN":
		if pr.Data.Primary.IsInMergeQueue {
			return mergeCellStyle.Foreground(pr.Ctx.Theme.WarningText).
				Render(constants.MergeQueueIcon)
		}
		if pr.Data.Primary.IsDraft {
			return mergeCellStyle.Foreground(pr.Ctx.Theme.FaintText).Render(constants.DraftIcon)
		} else {
			return mergeCellStyle.Foreground(pr.Ctx.Styles.Colors.OpenPR).Render(constants.OpenIcon)
		}
	case "CLOSED":
		return mergeCellStyle.Foreground(pr.Ctx.Styles.Colors.ClosedPR).
			Render(constants.ClosedIcon)
	case "MERGED":
		return mergeCellStyle.Foreground(pr.Ctx.Styles.Colors.MergedPR).
			Render(constants.MergedIcon)
	default:
		return mergeCellStyle.Foreground(pr.Ctx.Theme.FaintText).Render("-")
	}
}

func (pr *PullRequest) GetStatusChecksRollup() checks.CommitState {
	if pr.Data == nil || pr.Data.Primary == nil {
		return checks.CommitStateUnknown
	}
	commits := pr.Data.Primary.Commits.Nodes
	if len(commits) == 0 {
		return checks.CommitStateUnknown
	}

	return checks.CommitState(commits[0].Commit.StatusCheckRollup.State)
}

func (pr *PullRequest) renderCiStatus() string {
	if pr.Data.Primary == nil {
		return "-"
	}

	accStatus := pr.GetStatusChecksRollup()
	ciCellStyle := pr.getTextStyle()

	switch accStatus {
	case checks.CommitStateSuccess:
		ciCellStyle = ciCellStyle.Foreground(pr.Ctx.Theme.SuccessText)
		return ciCellStyle.Render(constants.SuccessIcon)
	case checks.CommitStateExpected, checks.CommitStatePending:
		return ciCellStyle.Render(pr.Ctx.Styles.Common.WaitingGlyph)
	case checks.CommitStateError, checks.CommitStateFailure:
		ciCellStyle = ciCellStyle.Foreground(pr.Ctx.Theme.ErrorText)
		return ciCellStyle.Render(constants.FailureIcon)
	default:
		ciCellStyle = ciCellStyle.Foreground(pr.Ctx.Theme.FaintText)
		return ciCellStyle.Render(constants.EmptyIcon)
	}
}

func (pr *PullRequest) RenderLines(isSelected bool) string {
	if pr.Data.Primary == nil {
		return "-"
	}
	deletions := max(pr.Data.Primary.Deletions, 0)

	var additionsFg, deletionsFg compat.AdaptiveColor
	additionsFg = pr.Ctx.Theme.SuccessText
	deletionsFg = pr.Ctx.Theme.ErrorText

	baseStyle := lipgloss.NewStyle()
	if isSelected {
		baseStyle = baseStyle.Background(pr.Ctx.Theme.SelectedBackground)
	}

	additionsText := baseStyle.
		Foreground(additionsFg).
		Render(fmt.Sprintf("+%s", format.FormatNumber(pr.Data.Primary.Additions)))
	deletionsText := baseStyle.
		Foreground(deletionsFg).
		Render(fmt.Sprintf("-%s", format.FormatNumber(deletions)))

	return pr.getTextStyle().Render(
		keepSameSpacesOnAddDeletions(
			lipgloss.JoinHorizontal(
				lipgloss.Left,
				additionsText,
				baseStyle.Render(" "),
				deletionsText,
			)),
	)
}

func keepSameSpacesOnAddDeletions(str string) string {
	strAsList := strings.Split(str, " ")
	return fmt.Sprintf(
		"%7s",
		strAsList[0],
	) + " " + fmt.Sprintf(
		"%7s",
		strAsList[1],
	)
}

func (pr *PullRequest) renderTitle() string {
	return components.RenderIssueTitle(
		pr.Ctx,
		pr.Data.Primary.State,
		pr.Data.Primary.Title,
		pr.Data.Primary.Number,
	)
}

func (pr *PullRequest) renderExtendedTitle(isSelected bool) string {
	baseStyle := lipgloss.NewStyle()
	if isSelected {
		baseStyle = baseStyle.Foreground(pr.Ctx.Theme.SecondaryText).
			Background(pr.Ctx.Theme.SelectedBackground)
	}

	author := ansiutils.RemoveLastReset(baseStyle.Bold(true).Render(fmt.Sprintf("@%s",
		pr.Data.Primary.GetAuthor(pr.Ctx.Theme, pr.ShowAuthorIcon))))
	top := ansiutils.RemoveLastReset(
		lipgloss.JoinHorizontal(lipgloss.Top, pr.Data.Primary.Repository.NameWithOwner,
			fmt.Sprintf(" #%d by %s", pr.Data.Primary.Number, author)),
	)
	branchHidden := pr.Ctx.Config.Defaults.Layout.Prs.Base.Hidden
	if branchHidden == nil || !*branchHidden {
		branch := baseStyle.Render(pr.Data.Primary.HeadRefName)
		top = lipgloss.JoinHorizontal(lipgloss.Top, top, baseStyle.Render(" · "), branch)
	}
	title := pr.Data.Primary.Title
	var titleColumn table.Column
	for _, column := range pr.Columns {
		if column.Grow != nil && *column.Grow {
			titleColumn = column
		}
	}
	width := titleColumn.ComputedWidth - 1
	top = ansiutils.RemoveLastReset(ansi.Truncate(baseStyle.Foreground(pr.Ctx.Theme.SecondaryText).
		Height(1).
		MaxHeight(1).
		Render(top), width-1, constants.Ellipsis))

	// Need to remove the last reset to prevent the selected row background from stopping.
	title = ansiutils.RemoveLastReset(ansi.Truncate(baseStyle.Foreground(pr.Ctx.Theme.PrimaryText).
		Bold(true).
		Height(1).
		MaxHeight(1).
		Render(title), width-1, constants.Ellipsis))

	return baseStyle.Render(lipgloss.JoinVertical(lipgloss.Left, top, title))
}

func (pr *PullRequest) renderAuthor() string {
	return pr.getTextStyle().Render(pr.Data.Primary.GetAuthor(pr.Ctx.Theme, pr.ShowAuthorIcon))
}

func (pr *PullRequest) renderAssignees() string {
	if pr.Data.Primary == nil {
		return ""
	}
	assignees := make([]string, 0, len(pr.Data.Primary.Assignees.Nodes))
	for _, assignee := range pr.Data.Primary.Assignees.Nodes {
		assignees = append(assignees, assignee.Login)
	}
	return pr.getTextStyle().Render(strings.Join(assignees, ","))
}

func (pr *PullRequest) renderLabels(isSelected bool) string {
	if pr.Data == nil || pr.Data.Primary == nil || len(pr.Data.Primary.Labels.Nodes) == 0 {
		return ""
	}

	labelsWidth := 0
	for _, column := range pr.Columns {
		if column.Title != constants.LabelsIcon {
			continue
		}

		labelsWidth = column.ComputedWidth
		if labelsWidth == 0 && column.Width != nil {
			labelsWidth = *column.Width
		}
		break
	}

	if labelsWidth <= 2 {
		return ""
	}

	maxRows := 2
	if pr.Ctx != nil &&
		pr.Ctx.Config != nil &&
		pr.Ctx.Config.Theme != nil &&
		pr.Ctx.Config.Theme.Ui.Table.Compact {
		maxRows = 1
	}

	pillStyle := pr.getTextStyle()
	if pr.Ctx != nil {
		pillStyle = pr.Ctx.Styles.PrView.PillStyle
	}

	rowStyle := lipgloss.NewStyle()
	if isSelected && pr.Ctx != nil {
		rowStyle = rowStyle.Background(pr.Ctx.Theme.SelectedBackground)
		pillStyle = pillStyle.
			BorderLeftBackground(pr.Ctx.Theme.SelectedBackground).
			BorderRightBackground(pr.Ctx.Theme.SelectedBackground)
	}

	return common.RenderLabels(
		pr.Data.Primary.Labels.Nodes,
		common.LabelOpts{
			Width:     labelsWidth - 2,
			MaxRows:   maxRows,
			PillStyle: pillStyle,
			RowStyle:  rowStyle,
		},
	)
}

func (pr *PullRequest) renderRepoName() string {
	repoName := ""
	if !pr.Ctx.Config.Theme.Ui.Table.Compact {
		repoName = pr.Data.Primary.Repository.NameWithOwner
	} else {
		repoName = pr.Data.Primary.HeadRepository.Name
	}
	return pr.getTextStyle().Foreground(pr.Ctx.Theme.FaintText).Render(repoName)
}

func (pr *PullRequest) renderUpdateAt() string {
	timeFormat := pr.Ctx.Config.Defaults.DateFormat

	updatedAtOutput := ""
	t := pr.Branch.LastUpdatedAt
	if pr.Data.Primary != nil {
		t = &pr.Data.Primary.UpdatedAt
	}

	if t == nil {
		return ""
	}

	if timeFormat == "" || timeFormat == "relative" {
		updatedAtOutput = format.TimeElapsed(*t)
	} else {
		updatedAtOutput = t.Format(timeFormat)
	}

	return pr.getTextStyle().Foreground(pr.Ctx.Theme.FaintText).Render(updatedAtOutput)
}

func (pr *PullRequest) renderCreatedAt() string {
	timeFormat := pr.Ctx.Config.Defaults.DateFormat

	createdAtOutput := ""
	t := pr.Branch.CreatedAt
	if pr.Data.Primary != nil {
		t = &pr.Data.Primary.CreatedAt
	}

	if t == nil {
		return ""
	}

	if timeFormat == "" || timeFormat == "relative" {
		createdAtOutput = format.TimeElapsed(*t)
	} else {
		createdAtOutput = t.Format(timeFormat)
	}

	return pr.getTextStyle().Foreground(pr.Ctx.Theme.FaintText).Render(createdAtOutput)
}

func (pr *PullRequest) renderBaseName() string {
	if pr.Data.Primary == nil {
		return ""
	}
	return pr.getTextStyle().Render(pr.Data.Primary.BaseRefName)
}

func (pr *PullRequest) RenderState() string {
	switch pr.Data.Primary.State {
	case "OPEN":
		if pr.Data.Primary.IsInMergeQueue {
			return constants.MergeQueueIcon + " Queued"
		}
		if pr.Data.Primary.IsDraft {
			return constants.DraftIcon + " Draft"
		} else {
			return constants.OpenIcon + " Open"
		}
	case "CLOSED":
		return constants.ClosedIcon + " Closed"
	case "MERGED":
		return constants.MergedIcon + " Merged"
	default:
		return ""
	}
}

func (pr *PullRequest) RenderMergeStateStatus() string {
	switch pr.Data.Primary.MergeStateStatus {
	case "CLEAN":
		return constants.SuccessIcon + " Up-to-date"
	case "BLOCKED":
		return constants.BlockedIcon + " Blocked"
	case "BEHIND":
		return constants.BehindIcon + " Behind"
	default:
		return ""
	}
}

func (pr *PullRequest) ToTableRow(isSelected bool) table.Row {
	if !pr.Ctx.Config.Theme.Ui.Table.Compact {
		return table.Row{
			pr.renderState(),
			pr.renderExtendedTitle(isSelected),
			pr.renderLabels(isSelected),
			pr.renderAssignees(),
			pr.renderBaseName(),
			pr.renderLinkedIssues(),
			pr.renderNumComments(),
			pr.renderReviewStatus(),
			pr.renderCiStatus(),
			pr.renderConflicts(),
			pr.renderCommits(),
			pr.RenderLines(isSelected),
			pr.renderUpdateAt(),
			pr.renderCreatedAt(),
		}
	}

	return table.Row{
		pr.renderState(),
		pr.renderRepoName(),
		pr.renderTitle(),
		pr.renderAuthor(),
		pr.renderLabels(isSelected),
		pr.renderAssignees(),
		pr.renderBaseName(),
		pr.renderLinkedIssues(),
		pr.renderNumComments(),
		pr.renderReviewStatus(),
		pr.renderCiStatus(),
		pr.renderConflicts(),
		pr.renderCommits(),
		pr.RenderLines(isSelected),
		pr.renderUpdateAt(),
		pr.renderCreatedAt(),
	}
}
