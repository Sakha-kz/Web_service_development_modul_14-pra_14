package main

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"
)

var errForbidden = errors.New("forbidden")

type Note struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	OwnerID int    `json:"owner_id"`
}
type inputResource struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func validText(value *string, max int, required bool) bool {
	*value = strings.TrimSpace(*value)
	return (!required || *value != "") && !strings.ContainsRune(*value, 0) && utf8.RuneCountInString(*value) <= max
}

func (a app) list(w http.ResponseWriter, r *http.Request) {
	rows, err := a.store.list(r.Context(), currentUser(r))
	if err != nil {
		resourceError(w, err)
		return
	}
	reply(w, 200, rows)
}

func (a app) create(w http.ResponseWriter, r *http.Request) {
	var input inputResource
	if !readJSON(w, r, &input) {
		return
	}
	if !validateResource(w, &input, true) {
		return
	}

	item, err := a.store.create(r.Context(), currentUser(r), input)
	if err != nil {
		resourceError(w, err)
		return
	}
	reply(w, 201, item)
}

func validateResource(w http.ResponseWriter, value *inputResource, create bool) bool {
	if !validText(&value.Title, 150, true) || !validText(&value.Content, 10000, true) {
		apiError(w, 400, "Проверьте название и текст записи")
		return false
	}

	return true
}

func (a app) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := a.store.delete(r.Context(), id, currentUser(r)); err != nil {
		resourceError(w, err)
		return
	}
	reply(w, 204, nil)
}
