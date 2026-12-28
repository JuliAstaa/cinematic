// Package file keeps accounts in a JSON file, so they survive restarts while the
// rest of the data is still in memory. PostgreSQL can replace it later.
package file

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

type Users struct {
	mu       sync.RWMutex
	path     string // empty keeps accounts in memory only
	accounts []model.Account
}

var _ repository.Users = (*Users)(nil)

func OpenUsers(path string) (*Users, error) {
	u := &Users{path: path}
	if path == "" {
		return u, nil
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return u, nil
	} else if err != nil {
		return nil, err
	}
	// A damaged file must stop the server: treating it as empty would recreate the admin.
	if err := json.Unmarshal(raw, &u.accounts); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return u, nil
}

// replace writes the new list to disk before using it, so memory never runs ahead of the file.
func (u *Users) replace(next []model.Account) error {
	if u.path != "" {
		raw, err := json.MarshalIndent(next, "", "  ")
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(u.path), 0o700); err != nil {
			return err
		}
		tmp, err := os.CreateTemp(filepath.Dir(u.path), ".users-*") // created with mode 0600
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name()) // does nothing once renamed
		_, err = tmp.Write(raw)
		if err = errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
			return err
		}
		if err := os.Rename(tmp.Name(), u.path); err != nil {
			return err
		}
	}
	u.accounts = next
	return nil
}

func (u *Users) find(match func(model.Account) bool) (model.Account, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	if i := slices.IndexFunc(u.accounts, match); i >= 0 {
		return u.accounts[i], nil
	}
	return model.Account{}, repository.ErrNotFound
}

func (u *Users) List(context.Context) ([]model.Account, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return slices.Clone(u.accounts), nil
}

func (u *Users) Get(_ context.Context, id string) (model.Account, error) {
	return u.find(func(a model.Account) bool { return a.ID == id })
}

func (u *Users) ByUsername(_ context.Context, username string) (model.Account, error) {
	return u.find(func(a model.Account) bool { return a.Username == username })
}

func (u *Users) Create(_ context.Context, a model.Account) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if slices.ContainsFunc(u.accounts, func(x model.Account) bool { return x.ID == a.ID || x.Username == a.Username }) {
		return repository.ErrConflict
	}
	return u.replace(append(slices.Clone(u.accounts), a))
}

func (u *Users) SetPassword(_ context.Context, id, hash string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	next := slices.Clone(u.accounts)
	i := slices.IndexFunc(next, func(a model.Account) bool { return a.ID == id })
	if i < 0 {
		return repository.ErrNotFound
	}
	next[i].PasswordHash = hash
	return u.replace(next)
}

func (u *Users) Delete(_ context.Context, id string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	next := slices.DeleteFunc(slices.Clone(u.accounts), func(a model.Account) bool { return a.ID == id })
	if len(next) == len(u.accounts) {
		return repository.ErrNotFound
	}
	return u.replace(next)
}
