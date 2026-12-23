package store

import (
	"sync"
	"testing"
)

// Fails under `go test -race`, or with a fatal error, if the map is unprotected.
func TestConcurrentAccess(t *testing.T) {
	repo := NewUserRepo()

	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			user, err := repo.Insert("Ana", "Silva", "bio")
			if err != nil {
				t.Error(err)
				return
			}
			repo.FindAll()
			if _, err := repo.Update(user.Id, User{Bio: "new bio"}); err != nil {
				t.Error(err)
			}
			if _, err := repo.Delete(user.Id); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	if got := len(repo.FindAll()); got != 0 {
		t.Errorf("got %d users, want 0", got)
	}
}

func TestFindAllIsSorted(t *testing.T) {
	repo := NewUserRepo()
	for _, name := range []string{"Carla", "Ana", "Bruno"} {
		if _, err := repo.Insert(name, "Silva", "bio"); err != nil {
			t.Fatal(err)
		}
	}

	users := repo.FindAll()
	for i, want := range []string{"Ana", "Bruno", "Carla"} {
		if users[i].FirstName != want {
			t.Errorf("position %d: got %s, want %s", i, users[i].FirstName, want)
		}
	}
}
