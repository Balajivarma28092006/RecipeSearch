package main

import (
	Err "cooking/error"
	recipies "cooking/recipies"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
)

/*
 * The final thing we gonna complete is
 * Create Post /recipies
 * List Get /recipies
 * Read Get /recipies/<id>
 * Update Put /recipies/<id>
 * Delete Delete /recipies/<id>
 */

var (
	RecipieRe       = regexp.MustCompile(`^/recipies/*$`)
	RecipieReWithID = regexp.MustCompile(`^/recipies/([A-Za-z0-9]+(?:-[A-Za-z0-9]+)+)$`)
)

type apiHandler struct{}

// any handler should implement the ServeHttp functions
func (api *apiHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello this is an empty page"))
}

// some of the functions that recipie should implement are
type recipieStore interface {
	Add(name string, recipie recipies.Recipie) error
	Get(name string) (recipies.Recipie, error)
	Update(name string, recipie recipies.Recipie) error
	Remove(name string) error
	List() ([]recipies.Recipie, error)
}

// a simple rest api for a recipie book
// and recipie handler should implement the recipie store
type RecipieHandler struct {
	store recipieStore
}

func NewRecipieHandler(s recipieStore) *RecipieHandler {
	return &RecipieHandler{
		store: s,
	}
}

func (Recipie *RecipieHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodPost && RecipieRe.MatchString(r.URL.Path):
		Recipie.CreateARecipie(w, r)
		return
	case r.Method == http.MethodPut && RecipieReWithID.MatchString(r.URL.Path):
		Recipie.UpdateRecipie(w, r)
		return
	case r.Method == http.MethodGet && RecipieRe.MatchString(r.URL.Path):
		Recipie.ListAllRecipies(w, r)
		return
	case r.Method == http.MethodGet && RecipieReWithID.MatchString(r.URL.Path):
		Recipie.ReadARecipie(w, r)
		return
	case r.Method == http.MethodDelete && RecipieReWithID.MatchString(r.URL.Path):
		Recipie.DeleteARecipie(w, r)
		return
	default:
		return
	}
}

// helps for creating a new Recipie which is post method
func (Recipie *RecipieHandler) CreateARecipie(w http.ResponseWriter, r *http.Request) {
	var recipie recipies.Recipie
	if err := json.NewDecoder(r.Body).Decode(&recipie); err != nil {
		Err.InternalServerErrorHandler(w, r)
		return
	}

	// for now assume that all the things we got are url friendly
	name := recipie.Name
	if err := Recipie.store.Add(name, recipie); err != nil {
		Err.InternalServerErrorHandler(w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// reads a recipie with an id which is a get method
func (Recipie *RecipieHandler) ReadARecipie(w http.ResponseWriter, r *http.Request) {
	// use the regular expression matcher for getting the id of the recipie
	matcher := RecipieReWithID.FindStringSubmatch(r.URL.Path)
	recipie, err := Recipie.store.Get(matcher[1])
	if err != nil {
		if err == recipies.Notfound {
			Err.NotFoundErrorHandler(w, r)
			return
		}
		Err.InternalServerErrorHandler(w, r)
		return
	}

	jsonBytes, err := json.Marshal(recipie)
	if err != nil {
		Err.InternalServerErrorHandler(w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(jsonBytes)
}

// list all the recipies which is a get
func (Recipie *RecipieHandler) ListAllRecipies(w http.ResponseWriter, r *http.Request) {
	all_recipies, err := Recipie.store.List()
	if err != nil {
		Err.InternalServerErrorHandler(w, r)
		return
	}
	jsonBytes, err := json.Marshal(all_recipies)
	if err != nil {
		Err.InternalServerErrorHandler(w, r)
		fmt.Printf("Some Error here: %q", err)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(jsonBytes)
}

// update an existing recipie which is a post method
func (Recipie *RecipieHandler) UpdateRecipie(w http.ResponseWriter, r *http.Request) {
	// get the id of the recipie we wanna update
	matcher := RecipieReWithID.FindStringSubmatch(r.URL.Path)
	var recipie recipies.Recipie
	if err := json.NewDecoder(r.Body).Decode(&recipie); err != nil {
		Err.InternalServerErrorHandler(w, r)
		return
	}

	if err := Recipie.store.Update(matcher[1], recipie); err != nil {
		if err == recipies.Notfound {
			Err.NotFoundErrorHandler(w, r)
			return
		}
		Err.InternalServerErrorHandler(w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Sucessfully updates"))
}

// delete a recipie we use delete method
func (Recipie *RecipieHandler) DeleteARecipie(w http.ResponseWriter, r *http.Request) {
	matcher := RecipieReWithID.FindStringSubmatch(r.URL.Path)
	if err := Recipie.store.Remove(matcher[1]); err != nil {
		if err == recipies.Notfound {
			Err.NotFoundErrorHandler(w, r)
			return
		}
		Err.InternalServerErrorHandler(w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func main() {
	store := recipies.NewMemStore()
	recipieHandler := NewRecipieHandler(store)
	mux := http.NewServeMux()

	// the main entry point for the entire application
	mux.Handle("/{$}", &apiHandler{})

	// everything related to the recipies will be handled here
	mux.Handle("/recipies", recipieHandler)
	mux.Handle("/recipies/{id}", recipieHandler)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
