package table

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/dlvhdr/gh-dash/v4/internal/tui/common"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/listviewport"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/constants"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
)

type Model struct {
	ctx            context.ProgramContext
	Columns        []Column
	Rows           []Row
	EmptyState     *string
	loadingMessage string
	isLoading      bool
	loadingSpinner spinner.Model
	dimensions     constants.Dimensions
	rowsViewport   listviewport.Model
	ContentHeight  int // Optional: override content height (0 = use default from config)
}

type Column struct {
	Title         string
	Hidden        *bool
	Width         *int
	ComputedWidth int
	Grow          *bool
	Align         *lipgloss.Position // Optional alignment (defaults to left)
}

type Row []string

func NewModel(
	ctx context.ProgramContext,
	dimensions constants.Dimensions,
	lastUpdated time.Time,
	createdAt time.Time,
	columns []Column,
	rows []Row,
	itemTypeLabel string,
	emptyState *string,
	loadingMessage string,
	isLoading bool,
) Model {
	itemHeight := 1
	if !ctx.Config.Theme.Ui.Table.Compact {
		itemHeight += 1
	}
	if ctx.Config.Theme.Ui.Table.ShowSeparator {
		itemHeight += 1
	}

	loadingSpinner := spinner.New()
	loadingSpinner.Spinner = spinner.Dot
	loadingSpinner.Style = lipgloss.NewStyle().Foreground(ctx.Theme.SecondaryText)

	return Model{
		ctx:            ctx,
		Columns:        columns,
		Rows:           rows,
		EmptyState:     emptyState,
		loadingMessage: loadingMessage,
		isLoading:      isLoading,
		loadingSpinner: loadingSpinner,
		dimensions:     dimensions,
		rowsViewport: listviewport.NewModel(
			ctx,
			dimensions,
			lastUpdated,
			createdAt,
			itemTypeLabel,
			len(rows),
			itemHeight,
		),
	}
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	if m.isLoading {
		m.loadingSpinner, cmd = m.loadingSpinner.Update(msg)
	}
	return m, cmd
}

func (m Model) StartLoadingSpinner() tea.Cmd {
	return m.loadingSpinner.Tick
}

func (m Model) View() string {
	header := m.renderHeader()
	body := m.renderBody()

	return lipgloss.JoinVertical(lipgloss.Left, header, body)
}

func (m *Model) SetIsLoading(isLoading bool) {
	m.isLoading = isLoading
}

func (m *Model) SetDimensions(dimensions constants.Dimensions) {
	m.dimensions = dimensions
	m.rowsViewport.SetDimensions(constants.Dimensions{
		Width:  m.dimensions.Width,
		Height: m.dimensions.Height,
	})
}

func (m *Model) ResetCurrItem() {
	m.rowsViewport.ResetCurrItem()
}

func (m *Model) GetCurrItem() int {
	return m.rowsViewport.GetCurrItem()
}

func (m *Model) PrevItem() int {
	currItem := m.rowsViewport.PrevItem()
	m.SyncViewPortContent()

	return currItem
}

func (m *Model) NextItem() int {
	currItem := m.rowsViewport.NextItem()
	m.SyncViewPortContent()

	return currItem
}

func (m *Model) FirstItem() int {
	currItem := m.rowsViewport.FirstItem()
	m.SyncViewPortContent()

	return currItem
}

func (m *Model) LastItem() int {
	currItem := m.rowsViewport.LastItem()
	m.SyncViewPortContent()

	return currItem
}

func (m *Model) cacheColumnWidths() {
	columns := m.renderHeaderColumns()
	for i, col := range columns {
		if m.Columns[i].Hidden != nil && *m.Columns[i].Hidden {
			continue
		}
		m.Columns[i].ComputedWidth = lipgloss.Width(col)
	}
}

func (m *Model) SyncViewPortContent() {
	headerColumns := m.renderHeaderColumns()
	m.cacheColumnWidths()
	renderedRows := make([]string, 0, len(m.Rows))
	for i := range m.Rows {
		renderedRows = append(renderedRows, m.renderRow(i, headerColumns))
	}

	m.rowsViewport.SyncViewPort(
		lipgloss.JoinVertical(lipgloss.Left, renderedRows...),
	)
}

func (m *Model) SetRows(rows []Row) {
	m.Rows = rows
	m.rowsViewport.SetNumItems(len(m.Rows))
	m.SyncViewPortContent()
}

// SetContentHeight sets a custom content height for rows (use 0 to use default config-based height)
func (m *Model) SetContentHeight(height int) {
	m.ContentHeight = height
	// Recalculate item height for viewport
	itemHeight := height
	if m.ctx.Config.Theme.Ui.Table.ShowSeparator {
		itemHeight += 1
	}
	m.rowsViewport.SetItemHeight(itemHeight)
}

func (m *Model) OnLineDown() {
	m.rowsViewport.NextItem()
}

func (m *Model) OnLineUp() {
	m.rowsViewport.PrevItem()
}

func (m *Model) getShownColumns() []Column {
	shownColumns := make([]Column, 0, len(m.Columns))
	for _, col := range m.Columns {
		if col.Hidden != nil && *col.Hidden {
			continue
		}

		shownColumns = append(shownColumns, col)
	}
	return shownColumns
}

func (m *Model) renderHeaderColumns() []string {
	shownColumns := m.getShownColumns()
	renderedColumns := make([]string, len(shownColumns))
	takenWidth := 0
	numGrowingColumns := 0
	for i, column := range shownColumns {
		if column.Grow != nil && *column.Grow {
			numGrowingColumns += 1
			continue
		}

		if column.Width != nil {
			title := column.Title
			style := m.ctx.Styles.Table.TitleCellStyle
			// Align headers for right-aligned columns
			// Use padding-free style to avoid truncation from PlaceHorizontal + padding
			if column.Align != nil && *column.Align == lipgloss.Right {
				// Center short headers (icons), right-align longer headers (text)
				headerAlign := lipgloss.Right
				if lipgloss.Width(title) <= 2 {
					headerAlign = lipgloss.Center
				}
				title = lipgloss.PlaceHorizontal(*column.Width, headerAlign, title)
				style = lipgloss.NewStyle().Bold(true).Foreground(m.ctx.Theme.PrimaryText)
			}
			renderedColumns[i] = style.
				Width(*column.Width).
				MaxWidth(*column.Width).
				Render(title)
			takenWidth += *column.Width
			continue
		}

		cell := m.ctx.Styles.Table.TitleCellStyle.Render(column.Title)
		renderedColumns[i] = cell
		takenWidth += lipgloss.Width(cell)
	}

	if numGrowingColumns == 0 {
		return renderedColumns
	}

	leftoverWidth := m.dimensions.Width - takenWidth
	growCellWidth := leftoverWidth / numGrowingColumns
	for i, column := range shownColumns {
		if column.Grow == nil || !*column.Grow {
			continue
		}

		renderedColumns[i] = m.ctx.Styles.Table.TitleCellStyle.
			Width(growCellWidth).
			MaxWidth(growCellWidth).
			Render(column.Title)
	}

	return renderedColumns
}

func (m *Model) renderHeader() string {
	headerColumns := m.renderHeaderColumns()
	header := ansi.Truncate(
		lipgloss.JoinHorizontal(lipgloss.Top, headerColumns...),
		m.dimensions.Width,
		constants.Ellipsis,
	)
	return m.ctx.Styles.Table.HeaderStyle.
		Width(m.dimensions.Width).
		Height(common.TableHeaderHeight).
		Render(header)
}

func (m *Model) renderBody() string {
	bodyStyle := lipgloss.NewStyle().
		Height(m.dimensions.Height).
		Width(m.dimensions.Width)

	if m.isLoading {
		return lipgloss.Place(
			m.dimensions.Width,
			m.dimensions.Height,
			lipgloss.Center,
			lipgloss.Center,
			fmt.Sprintf("%s%s", m.loadingSpinner.View(), m.loadingMessage),
		)
	}

	if len(m.Rows) == 0 && m.EmptyState != nil {
		return bodyStyle.Render(*m.EmptyState)
	}

	return m.rowsViewport.View()
}

func (m *Model) renderRow(rowId int, headerColumns []string) string {
	var style lipgloss.Style

	if m.rowsViewport.GetCurrItem() == rowId {
		style = m.ctx.Styles.Table.SelectedCellStyle
	} else {
		style = m.ctx.Styles.Table.CellStyle
	}

	renderedColumns := make([]string, 0, len(m.Columns))
	headerColId := 0

	for i, column := range m.Columns {
		if column.Hidden != nil && *column.Hidden {
			continue
		}

		colWidth := lipgloss.Width(headerColumns[headerColId])
		colHeight := 1
		if m.ContentHeight > 0 {
			// Use custom content height if set
			colHeight = m.ContentHeight
		} else if !m.ctx.Config.Theme.Ui.Table.Compact {
			colHeight = 2
		}
		col := m.Rows[rowId][i]
		// For multi-line content, truncate long lines and pad short lines
		// so lines don't wrap and background color extends properly
		// Account for cell padding (1 left + 1 right = 2)
		contentWidth := max(colWidth-2, 1)
		var renderedCol string
		if strings.Contains(col, "\n") {
			// For multi-line content, apply cell style to each line individually
			// This ensures background color extends properly despite ANSI resets in content
			lines := strings.Split(col, "\n")
			renderedLines := make([]string, len(lines))
			for j, line := range lines {
				lineWidth := lipgloss.Width(line)
				if lineWidth > contentWidth {
					line = ansi.Truncate(line, contentWidth, "")
				}
				lineStyle := style.Width(colWidth).MaxWidth(colWidth).Height(1)
				if column.Align != nil {
					lineStyle = lineStyle.Align(*column.Align)
				}
				renderedLines[j] = lineStyle.Render(line)
			}
			renderedCol = strings.Join(renderedLines, "\n")
		} else {
			// For single-line cells, truncate by terminal display width before
			// applying lipgloss Width/MaxHeight so long tokens without spaces
			// (such as CJK titles) are not word-wrapped onto a clipped second line.
			if colHeight == 1 && lipgloss.Width(col) > contentWidth {
				tail := constants.Ellipsis
				if contentWidth <= lipgloss.Width(tail) {
					tail = ""
				}
				col = ansi.Truncate(col, contentWidth, tail)
			}
			cellStyle := style.
				Width(colWidth).
				MaxWidth(colWidth).
				Height(colHeight).
				MaxHeight(colHeight)
			if column.Align != nil {
				cellStyle = cellStyle.Align(*column.Align)
			}
			renderedCol = cellStyle.Render(col)
		}

		renderedColumns = append(renderedColumns, renderedCol)
		headerColId++
	}

	return m.ctx.Styles.Table.RowStyle.
		BorderBottom(m.ctx.Config.Theme.Ui.Table.ShowSeparator).
		MaxWidth(m.dimensions.Width).
		Render(lipgloss.JoinHorizontal(lipgloss.Top, renderedColumns...))
}

func (m *Model) UpdateProgramContext(ctx *context.ProgramContext) {
	m.ctx = *ctx
	m.rowsViewport.UpdateProgramContext(ctx)
}

func (m *Model) LastUpdated() time.Time {
	return m.rowsViewport.LastUpdated
}

func (m *Model) CreatedAt() time.Time {
	return m.rowsViewport.CreatedAt
}

func (m *Model) SetCreatedAt(t time.Time) {
	m.rowsViewport.CreatedAt = t
}

func (m *Model) SetLastUpdated(t time.Time) {
	m.rowsViewport.LastUpdated = t
}

func (m *Model) UpdateTotalItemsCount(count int) {
	m.rowsViewport.SetTotalItems(count)
}

func (m *Model) IsLoading() bool {
	return m.isLoading
}
