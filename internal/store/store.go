package store

import (
	"cmp"
	"errors"
	"slices"
	"sync"

	"github.com/google/uuid"
)

var ErrUserNotFound = errors.New("user not found")

type User struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Bio       string `json:"bio"`
	Id        string `json:"id"`
}

// UserRepo keeps users in memory. HTTP handlers run concurrently, so every
// access to the map goes through the mutex.
type UserRepo struct {
	mu    sync.RWMutex
	users map[string]User
}

func NewUserRepo() *UserRepo {
	return &UserRepo{users: make(map[string]User)}
}

// FindAll returns the users sorted by name, since map order is random.
func (ur *UserRepo) FindAll() []User {
	ur.mu.RLock()
	defer ur.mu.RUnlock()

	// Not nil, so an empty list is encoded as [] and not as null.
	result := make([]User, 0, len(ur.users))
	for _, user := range ur.users {
		result = append(result, user)
	}

	slices.SortFunc(result, func(a, b User) int {
		return cmp.Or(
			cmp.Compare(a.FirstName, b.FirstName),
			cmp.Compare(a.LastName, b.LastName),
			cmp.Compare(a.Id, b.Id),
		)
	})
	return result
}

func (ur *UserRepo) FindById(id string) (User, error) {
	ur.mu.RLock()
	defer ur.mu.RUnlock()

	user, ok := ur.users[id]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return user, nil
}

func (ur *UserRepo) Insert(firstName, lastName, bio string) (User, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return User{}, err
	}

	user := User{
		FirstName: firstName,
		LastName:  lastName,
		Bio:       bio,
		Id:        id.String(),
	}

	ur.mu.Lock()
	defer ur.mu.Unlock()

	ur.users[user.Id] = user
	return user, nil
}

// Update changes only the fields of u that are not empty.
func (ur *UserRepo) Update(id string, u User) (User, error) {
	ur.mu.Lock()
	defer ur.mu.Unlock()

	user, ok := ur.users[id]
	if !ok {
		return User{}, ErrUserNotFound
	}

	if u.FirstName != "" {
		user.FirstName = u.FirstName
	}
	if u.LastName != "" {
		user.LastName = u.LastName
	}
	if u.Bio != "" {
		user.Bio = u.Bio
	}

	ur.users[id] = user
	return user, nil
}

func (ur *UserRepo) Delete(id string) (User, error) {
	ur.mu.Lock()
	defer ur.mu.Unlock()

	user, ok := ur.users[id]
	if !ok {
		return User{}, ErrUserNotFound
	}

	delete(ur.users, id)
	return user, nil
}
