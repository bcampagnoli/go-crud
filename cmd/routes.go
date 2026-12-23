package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/bcampagnoli/go-crud/internal/store"
	"github.com/bcampagnoli/go-crud/internal/validator"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

const maxBodyBytes = 1 << 20 // 1 MiB

type userRepo interface {
	FindAll() []store.User
	FindById(id string) (store.User, error)
	Insert(firstName, lastName, bio string) (store.User, error)
	Update(id string, u store.User) (store.User, error)
	Delete(id string) (store.User, error)
}

type application struct {
	db userRepo
}

type UserRequest struct {
	Validator validator.Validator `json:"-"`

	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Bio       string `json:"bio"`
}

func (u *UserRequest) checkFirstName() {
	u.Validator.CheckField(validator.MinChars(u.FirstName, 2) && validator.MaxChars(u.FirstName, 20), "first_name", "first_name must be between 2 and 20 chars long")
}

func (u *UserRequest) checkLastName() {
	u.Validator.CheckField(validator.MinChars(u.LastName, 2) && validator.MaxChars(u.LastName, 20), "last_name", "last_name must be between 2 and 20 chars long")
}

func (u *UserRequest) checkBio() {
	u.Validator.CheckField(validator.MinChars(u.Bio, 20) && validator.MaxChars(u.Bio, 450), "bio", "bio must be between 20 and 450 chars long")
}

func jsonResponse[K comparable, V any](w http.ResponseWriter, status int, response map[K]V) {
	resp, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "unexpected internal server error. try again later", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(resp)
}

// readUser decodes the request body and trims its fields. When the body is
// invalid it writes the error response and returns false.
func readUser(w http.ResponseWriter, r *http.Request, body *UserRequest) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(body)
	if err != nil {
		status := http.StatusUnprocessableEntity
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			status = http.StatusRequestEntityTooLarge
		}
		jsonResponse(w, status, map[string]any{"error": err.Error()})
		return false
	}

	body.FirstName = strings.TrimSpace(body.FirstName)
	body.LastName = strings.TrimSpace(body.LastName)
	body.Bio = strings.TrimSpace(body.Bio)
	return true
}

// readID returns the id from the URL in its canonical form. When it is not a
// UUID it writes the error response and returns false.
func readID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]any{
			"message": "id must be of type uuid",
			"error":   err.Error(),
		})
		return "", false
	}
	return id.String(), true
}

func storeError(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrUserNotFound) {
		jsonResponse(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}

	log.Printf("store error: %v", err)
	jsonResponse(w, http.StatusInternalServerError, map[string]any{
		"error": "unexpected internal server error. try again later",
	})
}

func (app *application) addUser(w http.ResponseWriter, r *http.Request) {
	var body UserRequest
	if !readUser(w, r, &body) {
		return
	}

	// Only the first error of each field is kept, so blank goes first.
	body.Validator.CheckField(validator.NotBlank(body.FirstName), "first_name", "this field cannot be blank")
	body.Validator.CheckField(validator.NotBlank(body.LastName), "last_name", "this field cannot be blank")
	body.Validator.CheckField(validator.NotBlank(body.Bio), "bio", "this field cannot be blank")
	body.checkFirstName()
	body.checkLastName()
	body.checkBio()

	if !body.Validator.Valid() {
		jsonResponse(w, http.StatusBadRequest, body.Validator.FieldErrors)
		return
	}

	user, err := app.db.Insert(body.FirstName, body.LastName, body.Bio)
	if err != nil {
		storeError(w, err)
		return
	}

	jsonResponse(w, http.StatusCreated, map[string]any{"user": user})
}

func (app *application) getAllUsers(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, map[string]any{"users": app.db.FindAll()})
}

func (app *application) getUserById(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}

	user, err := app.db.FindById(id)
	if err != nil {
		storeError(w, err)
		return
	}

	jsonResponse(w, http.StatusOK, map[string]any{"user": user})
}

func (app *application) deleteUserById(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}

	user, err := app.db.Delete(id)
	if err != nil {
		storeError(w, err)
		return
	}

	jsonResponse(w, http.StatusOK, map[string]any{"user": user})
}

// updateUser changes only the fields that were sent. Blank fields are ignored.
func (app *application) updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}

	var body UserRequest
	if !readUser(w, r, &body) {
		return
	}

	if validator.NotBlank(body.FirstName) {
		body.checkFirstName()
	}
	if validator.NotBlank(body.LastName) {
		body.checkLastName()
	}
	if validator.NotBlank(body.Bio) {
		body.checkBio()
	}

	if !body.Validator.Valid() {
		jsonResponse(w, http.StatusBadRequest, body.Validator.FieldErrors)
		return
	}

	user, err := app.db.Update(id, store.User{
		FirstName: body.FirstName,
		LastName:  body.LastName,
		Bio:       body.Bio,
	})
	if err != nil {
		storeError(w, err)
		return
	}

	jsonResponse(w, http.StatusOK, map[string]any{"user": user})
}

func newRouter(db userRepo) http.Handler {
	app := &application{db: db}

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, http.StatusOK, map[string]any{"health": "ok"})
	})

	r.Route("/api/users", func(r chi.Router) {
		r.Post("/", app.addUser)
		r.Get("/", app.getAllUsers)
		r.Get("/{id}", app.getUserById)
		r.Put("/{id}", app.updateUser)
		r.Delete("/{id}", app.deleteUserById)
	})

	return r
}
