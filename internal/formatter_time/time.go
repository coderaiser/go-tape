package formatter_time

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/coderaiser/go-tape/internal/formatter_progress_bar"
	"github.com/coderaiser/go-tape/internal/stream"
)

const defaultColor = "#218bff"

type TimeFormatter struct {
	*formatter_progress_bar.ProgressBarFormatter
	startTime time.Time
	clock     string
	show      bool
	w         io.Writer
}

func New(total int, w io.Writer) *TimeFormatter {
	clock := os.Getenv("TAPE_TIME_CLOCK")
	if clock == "" {
		clock = "\u23f3"
	}
	bar := formatter_progress_bar.New(total)
	bar.Color = os.Getenv("TAPE_TIME_COLOR")
	if bar.Color == "" {
		bar.Color = defaultColor
	}
	bar.Silence(os.Getenv("TAPE_TIME_STACK"))
	show := formatter_progress_bar.Shown(total, "TAPE_TIME", "TAPE_TIME_MIN")
	return &TimeFormatter{
		ProgressBarFormatter: bar,
		clock:                clock,
		show:                 show,
		w:                    w,
	}
}

// Event handles test-end to write the time-enhanced progress line;
// all other event types are delegated to ProgressBarFormatter.Event.
func (f *TimeFormatter) Event(e stream.Event) string {
	if f.startTime.IsZero() {
		f.startTime = time.Now()
	}
	if e.Type != stream.TypeTestEnd {
		return f.ProgressBarFormatter.Event(e)
	}
	if !f.show || e.Skipped {
		return ""
	}
	elapsed := time.Since(f.startTime)
	m := int(elapsed.Minutes())
	s := int(elapsed.Seconds()) % 60
	timeStr := fmt.Sprintf("%s %02d:%02d", f.clock, m, s)

	e.Count = formatter_progress_bar.Position(e)
	failStr := formatter_progress_bar.OkEmoji
	if e.Failed > 0 {
		failStr = fmt.Sprintf("\033[31m%d\033[0m", e.Failed)
	}
	total := max(e.Total, e.Count)
	bar := formatter_progress_bar.RenderBar(e.Count, total, f.Color)
	pct := 0
	if total > 0 {
		pct = e.Count * 100 / total
	}
	truncName := formatter_progress_bar.Truncate(e.Test, 30)
	line := fmt.Sprintf("%s %d%% | %s | %d/%d | %s | %s",
		bar, pct, failStr, e.Count, total, timeStr, truncName)
	fmt.Fprint(f.w, formatter_progress_bar.DrawLine(line))
	return ""
}

func (f *TimeFormatter) End(passed, failed, skipped int) string {
	result := f.ProgressBarFormatter.End(passed, failed, skipped)
	if !f.show {
		return result
	}
	fmt.Fprint(f.w, "\r\033[2K\033[?7h\033[?25h")
	return "\r" + result
}
