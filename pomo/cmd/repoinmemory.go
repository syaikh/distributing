//go:build inmemory || containers
// +build inmemory containers

package cmd

import (
	"interactivetools/pomo/pomodoro"
	"interactivetools/pomo/pomodoro/repository"
)

func getRepo() (pomodoro.Repository, error) {
	return repository.NewInMemoryRepo(), nil
}
