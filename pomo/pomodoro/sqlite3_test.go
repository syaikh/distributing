//go:build !inmemory
// +build !inmemory

package pomodoro_test

import (
	"interactivetools/pomo/pomodoro"
	"interactivetools/pomo/pomodoro/repository"
	"os"
	"testing"
)

func getRepo(t *testing.T) (pomodoro.Repository, func()) {
	t.Helper()
	tf, err := os.CreateTemp("", "pomo")
	if err != nil {
		t.Fatal(err)
	}
	tf.Close()
	dbRepo, err := repository.NewSQLite3Repo(tf.Name())
	if err != nil {
		t.Fatal(err)
	}
	return dbRepo, func() {
		os.Remove(tf.Name())
	}

}
