package format

import (
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	cmdTruncateLen    = 30
	approxDaysInYear  = 365
	approxDaysInMonth = 28
	daysInWeek        = 7
)

func TruncateCommand(cmd string) string {
	cmd = strings.ReplaceAll(cmd, "\n", "")
	if len(cmd) > cmdTruncateLen {
		return cmd[:cmdTruncateLen] + "..."
	}
	return cmd
}

func FormatNumber(num int) string {
	if num >= 1000000 {
		million := float64(num) / 1000000.0
		return strconv.FormatFloat(million, 'f', 1, 64) + "M"
	} else if num >= 1000 {
		kilo := float64(num) / 1000.0
		return strconv.FormatFloat(kilo, 'f', 1, 64) + "k"
	}

	return strconv.Itoa(num)
}

func ShortNumber(n int) string {
	if n < 1000 {
		return strconv.Itoa(n)
	}

	if n < 1000000 {
		return strconv.Itoa(n/1000) + "k"
	}

	return strconv.Itoa(n/1000000) + "m"
}

func TimeElapsed(then time.Time) string {
	var parts []string
	var text string

	now := time.Now()
	diff := now.Sub(then)
	day := math.Round(diff.Hours() / 24)
	year := math.Round(day / approxDaysInYear)
	month := math.Round(day / approxDaysInMonth)
	week := math.Round(day / daysInWeek)
	hour := math.Round(math.Abs(diff.Hours()))
	minute := math.Round(math.Abs(diff.Minutes()))
	second := math.Round(math.Abs(diff.Seconds()))

	if year > 0 {
		parts = append(parts, strconv.Itoa(int(year))+"y")
	}

	if month > 0 {
		parts = append(parts, strconv.Itoa(int(month))+"mo")
	}

	if week > 0 {
		parts = append(parts, strconv.Itoa(int(week))+"w")
	}

	if day > 0 {
		parts = append(parts, strconv.Itoa(int(day))+"d")
	}

	if hour > 0 {
		parts = append(parts, strconv.Itoa(int(hour))+"h")
	}

	if minute > 0 {
		parts = append(parts, strconv.Itoa(int(minute))+"m")
	}

	if second > 0 {
		parts = append(parts, strconv.Itoa(int(second))+"s")
	}

	if len(parts) == 0 {
		return "now"
	}

	return parts[0] + text
}
