package app

import (
	"context"
	"math"
	"time"

	"interactivetools/pomo/pomodoro"

	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/widgets/barchart"
	"github.com/mum4k/termdash/widgets/linechart"
)

type summary struct {
	bcDay        *barchart.BarChart
	lcWeekly     *linechart.LineChart
	updateDaily  chan bool
	updateWeekly chan bool
}

func (s *summary) update(redrawCh chan<- bool) {
	s.updateDaily <- true
	s.updateWeekly <- true
	redrawCh <- true
}

// newSummary creates a new summary struct and initializes its daily and weekly
// charts. The daily chart is a bar chart that shows the number of pomodoros
// and breaks in a day. The weekly chart is a line chart that shows the total
// number of pomodoros and breaks in a week. The summary struct also has two
// channels, updateDaily and updateWeekly, which are used to update the charts.
// The redrawCh channel is used to redraw the charts when they are updated.
// The errorCh channel is used to report any errors that occur while updating the charts.
func newSummary(ctx context.Context, config *pomodoro.IntervalConfig, errorCh chan<- error) (*summary, error) {
	s := &summary{}
	var err error
	s.updateDaily = make(chan bool)
	s.updateWeekly = make(chan bool)

	s.bcDay, err = newBarChart(ctx, config, s.updateDaily, errorCh)
	if err != nil {
		return nil, err
	}
	s.lcWeekly, err = newLineChart(ctx, config, s.updateWeekly, errorCh)
	if err != nil {
		return nil, err
	}

	return s, nil
}

// newBarChart creates a new bar chart struct and initializes it with the given
// intervalConfig. The bar chart shows the number of pomodoros and breaks
// in a day. The chart is updated when the update channel receives a value.
// The errorCh channel is used to report any errors that occur while updating
// the chart.
func newBarChart(
	ctx context.Context,
	config *pomodoro.IntervalConfig,
	update <-chan bool,
	errorCh chan<- error,
) (*barchart.BarChart, error) {
	// initialize chart
	bc, err := barchart.New(
		barchart.ShowValues(),
		barchart.BarColors([]cell.Color{
			cell.ColorBlue,
			cell.ColorYellow,
		}),
		barchart.ValueColors([]cell.Color{
			cell.ColorBlack,
			cell.ColorBlack,
		}),
		barchart.Labels([]string{
			"Pomodoro",
			"Break",
		}),
	)
	if err != nil {
		return nil, err
	}

	updateWidget := func() error {
		ds, err := pomodoro.DailySummary(time.Now(), config)
		if err != nil {
			return err
		}
		max := math.Max(ds[0].Minutes(), ds[1].Minutes())
		if max < 1 {
			max = 1
		}
		return bc.Values(
			[]int{
				int(ds[0].Minutes()),
				int(ds[1].Minutes()),
			},
			int(max),
		)
	}

	go func() {
		for {
			select {
			case <-update:
				errorCh <- updateWidget()
			case <-ctx.Done():
				return
			}
		}
	}()

	if err := updateWidget(); err != nil {
		return nil, err
	}

	return bc, nil
}

func newLineChart(
	ctx context.Context,
	config *pomodoro.IntervalConfig,
	update <-chan bool,
	errorCh chan<- error,
) (*linechart.LineChart, error) {
	lc, err := linechart.New(
		linechart.AxesCellOpts(cell.FgColor(cell.ColorRed)),
		linechart.YLabelCellOpts(cell.FgColor(cell.ColorBlue)),
		linechart.XLabelCellOpts(cell.FgColor(cell.ColorCyan)),
		linechart.YAxisFormattedValues(linechart.ValueFormatterSingleUnitDuration(time.Second, 0)),
	)
	if err != nil {
		return nil, err
	}
	updateWidgets := func() error {
		ws, err := pomodoro.RangeSummary(time.Now(), 7, config)
		if err != nil {
			return err
		}
		err = lc.Series(
			ws[0].Name,
			ws[0].Values,
			linechart.SeriesCellOpts(cell.FgColor(cell.ColorBlue)),
			linechart.SeriesXLabels(ws[0].Labels),
		)
		if err != nil {
			return err
		}
		return lc.Series(
			ws[1].Name,
			ws[1].Values,
			linechart.SeriesCellOpts(cell.FgColor(cell.ColorYellow)),
			linechart.SeriesXLabels(ws[1].Labels),
		)
	}
	go func() {
		for {
			select {
			case <-update:
				errorCh <- updateWidgets()
			case <-ctx.Done():
				return
			}
		}
	}()
	if err := updateWidgets(); err != nil {
		return nil, err
	}
	return lc, nil
}
