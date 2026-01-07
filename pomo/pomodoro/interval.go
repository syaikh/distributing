package pomodoro

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	// category constants
	CategoryPomodoro   = "Pomodoro"
	CategoryShortBreak = "ShortBreak"
	CategoryLongBreak  = "LongBreak"

	// state constants
	StateNotStarted = iota
	StateRunning
	StatePaused
	StateDone
	StateCancelled
)

type Interval struct {
	ID              int64
	StartTime       time.Time
	PlannedDuration time.Duration
	ActualDuration  time.Duration
	Category        string
	State           int
}

type Repository interface {
	Create(i Interval) (int64, error)
	Update(i Interval) error
	ByID(id int64) (Interval, error)
	Last() (Interval, error)
	Breaks(n int) ([]Interval, error)
	CategorySummary(day time.Time, filter string) (time.Duration, error)
}

var (
	ErrNoIntervals        = errors.New("no intervals")
	ErrIntervalNotRunning = errors.New("interval not running")
	ErrIntervalCompleted  = errors.New("interval is completed or cancelled")
	ErrInvalidState       = errors.New("invalid state")
	ErrInvalidID          = errors.New("invalid ID")
)

type IntervalConfig struct {
	repo               Repository
	PomodoroDuration   time.Duration
	ShortBreakDuration time.Duration
	LongBreakDuration  time.Duration
}

func NewConfig(repo Repository, pomodoro, shortBreak, longBreak time.Duration) *IntervalConfig {
	c := &IntervalConfig{
		repo:               repo,
		PomodoroDuration:   25 * time.Minute,
		ShortBreakDuration: 5 * time.Minute,
		LongBreakDuration:  15 * time.Minute,
	}

	if pomodoro > 0 {
		c.PomodoroDuration = pomodoro
	}
	if shortBreak > 0 {
		c.ShortBreakDuration = shortBreak
	}
	if longBreak > 0 {
		c.LongBreakDuration = longBreak
	}

	return c
}

func nextCategory(r Repository) (string, error) {
	li, err := r.Last()

	// if there is no interval yet, next category is pomodoro
	// if there is other error, return err
	if err != nil {
		if err == ErrNoIntervals {
			return CategoryPomodoro, nil

		}
		return "", err
	}

	// if last interval category is break, next category must be pomodoro
	if li.Category == CategoryLongBreak || li.Category == CategoryShortBreak {
		return CategoryPomodoro, nil
	}

	// last category is pomodoro, next category is break (either short or long break)
	// Check last 3 breaks, stored in reverse (from the last)
	lastBreak, err := r.Breaks(3)
	if err != nil {
		return "", err
	}

	// if break < 3 then nextcategory is short break. long break only happens after 3 short breaks (meaning after last 4 pomodoros)
	if len(lastBreak) < 3 {
		return CategoryShortBreak, nil
	}
	// last breaks count is 3. hence, check from the last, if category = long break, then next interval is short break
	for _, i := range lastBreak {
		if i.Category == CategoryLongBreak {
			return CategoryShortBreak, nil
		}
	}
	// last 3 breaks contain no long break, therefor next category is long break
	return CategoryLongBreak, nil
}

type Callback func(Interval)

// tick starts a ticker that updates the interval every second, and calls the periodic callback.
// When the interval is done or cancelled, it calls the end callback and updates the repository.
// If the context is done, it cancels the interval and updates the repository.
// If the interval is paused, it returns nil.
//
// It returns an error if there is an error while getting the interval from the repository,
// updating the interval in the repository, or if the context is done while the ticker is running.
func tick(ctx context.Context, id int64, config *IntervalConfig, start, periodic, end Callback) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	i, err := config.repo.ByID(id)
	if err != nil {
		return err
	}
	expire := time.After(i.PlannedDuration - i.ActualDuration)
	start(i)

	for {
		select {
		case <-ticker.C:
			i, err := config.repo.ByID(id)
			if err != nil {
				return err
			}
			if i.State == StatePaused {
				return nil
			}

			i.ActualDuration += time.Second
			if err := config.repo.Update(i); err != nil {
				return err
			}
			periodic(i)
		case <-expire:
			i, err := config.repo.ByID(id)
			if err != nil {
				return err
			}
			i.State = StateDone
			end(i)
			return config.repo.Update(i)
		case <-ctx.Done():
			i, err := config.repo.ByID(id)
			if err != nil {
				return err
			}
			i.State = StateCancelled
			return config.repo.Update(i)
		}
	}
}

// newInterval returns a new interval with the next category.
// The new interval is added to the repository.
// If there is an error while adding the interval to the repository,
// the error is returned.
// Otherwise, the new interval is returned.
func newInterval(config *IntervalConfig) (Interval, error) {
	i := Interval{}
	category, err := nextCategory(config.repo)
	if err != nil {
		return i, err
	}
	i.Category = category
	i.State = StateNotStarted // update

	switch category {
	case CategoryPomodoro:
		i.PlannedDuration = config.PomodoroDuration
	case CategoryLongBreak:
		i.PlannedDuration = config.LongBreakDuration
	case CategoryShortBreak:
		i.PlannedDuration = config.ShortBreakDuration

	}
	if i.ID, err = config.repo.Create(i); err != nil {
		return i, err
	}
	return i, nil
}

// GetInterval returns the last created interval. If there are no intervals,
// an error of ErrNoIntervals is returned. If the last interval is
// not cancelled and not done, it is returned. If it is cancelled or done,
// a new interval is returned.
func GetInterval(config *IntervalConfig) (Interval, error) {
	i, err := config.repo.Last()
	if err != nil && err != ErrNoIntervals {
		return i, err
	}
	if err == nil && i.State != StateCancelled && i.State != StateDone {
		return i, nil
	}
	return newInterval(config)
}

// Start starts the interval. If the interval is already running, it returns nil.
// If the interval is not started, it sets the start time to the current time and
// starts the ticker, sets the state to running, update the repo. If the interval is paused, it sets the state back to running,
// update the repo, and starts the ticker. If the interval is cancelled or done, it returns an error.
// The ticker calls the start callback when it starts, and the periodic callback every second
// until the interval is done or cancelled. When the interval is done or cancelled, it calls
// the end callback.
func (i Interval) Start(ctx context.Context, config *IntervalConfig, start, periodic, end Callback) error {
	switch i.State {
	case StateRunning:
		return nil
	case StateNotStarted:
		i.StartTime = time.Now()
		fallthrough
	case StatePaused:
		i.State = StateRunning
		if err := config.repo.Update(i); err != nil {
			return err
		}
		return tick(ctx, i.ID, config, start, periodic, end)
	case StateCancelled, StateDone:
		return fmt.Errorf("%w: cannot start", ErrIntervalCompleted)
	default:
		return fmt.Errorf("%w: %d", ErrInvalidState, i.State)
	}
}

func (i Interval) Pause(config *IntervalConfig) error {
	if i.State != StateRunning {
		return ErrIntervalNotRunning
	}
	i.State = StatePaused
	return config.repo.Update(i)
}
