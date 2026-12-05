package main

import (
	"context"
	"errors"
	"os"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

type memoryStore struct {
	mu     sync.RWMutex
	users  map[string]User
	notes  []Note
	nextID int
}

func openStore() (*memoryStore, func(), error) {
	userPassword := os.Getenv("DEMO_USER_PASSWORD")
	adminPassword := os.Getenv("DEMO_ADMIN_PASSWORD")
	if userPassword == "" {
		userPassword = "Student123!"
	}
	if adminPassword == "" {
		adminPassword = "DemoAdmin123!"
	}
	s := &memoryStore{users: make(map[string]User), nextID: 1}
	for i, account := range []struct{ username, password, role string }{
		{"student", userPassword, roleUser},
		{"admin", adminPassword, roleAdmin},
	} {
		if !validCredentials(credentials{account.username, account.password}) {
			return nil, nil, errors.New("демонстрационный пароль должен содержать от 8 до 72 байт")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(account.password), bcrypt.DefaultCost)
		if err != nil {
			return nil, nil, errors.New("не удалось подготовить тестовых пользователей")
		}
		s.users[account.username] = User{ID: i + 1, Username: account.username, PasswordHash: string(hash), Role: account.role}
	}
	return s, func() {}, nil
}

func (s *memoryStore) findUser(_ context.Context, username string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[username]
	if !ok {
		return User{}, errNotFound
	}
	return user, nil
}
func (s *memoryStore) list(_ context.Context, user principal) ([]Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := []Note{}
	for _, note := range s.notes {
		if user.Role == roleAdmin || note.OwnerID == user.ID {
			result = append(result, note)
		}
	}
	return result, nil
}
func (s *memoryStore) create(_ context.Context, user principal, value inputResource) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	note := Note{ID: s.nextID, Title: value.Title, Content: value.Content, OwnerID: user.ID}
	s.nextID++
	s.notes = append(s.notes, note)
	return note, nil
}
func (s *memoryStore) delete(_ context.Context, id int, user principal) error {
	if user.Role != roleAdmin {
		return errForbidden
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, note := range s.notes {
		if note.ID == id {
			s.notes = append(s.notes[:i], s.notes[i+1:]...)
			return nil
		}
	}
	return errNotFound
}
