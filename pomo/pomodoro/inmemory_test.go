//go:build inmemory
// +build inmemory

package pomodoro_test

import (
	"interactivetools/pomo/pomodoro"
	"interactivetools/pomo/pomodoro/repository"
	"testing"
)

func getRepo(t *testing.T) (pomodoro.Repository, func()) {
	t.Helper()
	return repository.NewInMemoryRepo(), func() {}
}
