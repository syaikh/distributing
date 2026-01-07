package pomodoro

import (
	"fmt"
	"time"
)

// DailySummary returns the total duration of pomodoros and breaks in a given day.
// The first element of the returned slice is the total duration of pomodoros
// and the second element is the total duration of breaks.
// If there is an error while retrieving the data from the repository, the error is returned.
func DailySummary(day time.Time, config *IntervalConfig) ([]time.Duration, error) {
	dbPomo, err := config.repo.CategorySummary(day, CategoryPomodoro)
	if err != nil {
		return nil, err
	}
	dbBreaks, err := config.repo.CategorySummary(day, "%Break")
	if err != nil {
		return nil, err
	}
	return []time.Duration{dbPomo, dbBreaks}, nil
}

type LineSeries struct {
	Name   string
	Labels map[int]string
	Values []float64
}

// RangeSummary returns a slice of LineSeries, containing the daily summary of
// pomodoros and breaks in a given range of days. The range is specified by a start
// date and a number of days. The function returns an error if it fails to
// retrieve the daily summaries.
// The returned slice contains two LineSeries, one for pomodoros and one for breaks.
// Each LineSeries contains a name, labels and values. The labels are in the
// format "dd/Jan" and the values are the total number of seconds spent on
// pomodoros or breaks on each day.
func RangeSummary(start time.Time, n int, config *IntervalConfig) ([]LineSeries, error) {
	pomodoroSeries := LineSeries{
		Name:   "Pomodoro",
		Labels: make(map[int]string),
		Values: make([]float64, n),
	}
	breakSeries := LineSeries{
		Name:   "Break",
		Labels: make(map[int]string),
		Values: make([]float64, n),
	}

	for i := range n {
		day := start.AddDate(0, 0, -i)
		ds, err := DailySummary(day, config)
		if err != nil {
			return nil, err
		}
		label := fmt.Sprintf("%02d/%s", day.Day(), day.Format("Jan"))

		pomodoroSeries.Labels[i] = label
		pomodoroSeries.Values[i] = ds[0].Seconds()

		breakSeries.Labels[i] = label
		breakSeries.Values[i] = ds[1].Seconds()
	}
	return []LineSeries{
		pomodoroSeries,
		breakSeries,
	}, nil
}
