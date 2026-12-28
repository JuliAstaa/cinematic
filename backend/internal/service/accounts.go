package service

import (
	"context"
	"crypto/rand"
	"errors"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"cinematheque/internal/model"
	"cinematheque/internal/repository"
)

var (
	ErrBadCredentials = errors.New("wrong username or password")
	ErrThrottled      = errors.New("too many failed attempts")
	ErrProtected      = errors.New("admin accounts cannot be deleted")
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,31}$`)

func cleanUsername(v string) string { return strings.ToLower(strings.TrimSpace(v)) }

// passwordProblem returns a message, or an empty string when the password is fine.
func passwordProblem(p string) string {
	switch n := utf8.RuneCountInString(p); {
	case n < 8:
		return "Use at least 8 characters."
	case n > 200:
		return "Use at most 200 characters."
	}
	return ""
}

func (s *Service) hash(password string) (string, error) {
	return hashPassword(password, s.HashIterations)
}

// verify runs one password check at a time per slot, since each is deliberately slow.
func (s *Service) verify(ctx context.Context, hash, password string) (bool, error) {
	select {
	case s.hashing <- struct{}{}:
		defer func() { <-s.hashing }()
		return checkPassword(hash, password), nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

// SignIn checks the credentials and returns a new session token.
func (s *Service) SignIn(ctx context.Context, username, password, client string) (model.User, string, error) {
	username = cleanUsername(username)
	if !usernamePattern.MatchString(username) || passwordProblem(password) != "" {
		return model.User{}, "", ErrBadCredentials // no account can match, so skip the costly check
	}
	key := client + "\n" + username
	if !s.throttle.attempt(key) {
		return model.User{}, "", ErrThrottled
	}
	a, err := s.Users.ByUsername(ctx, username)
	missing := errors.Is(err, repository.ErrNotFound)
	if err != nil && !missing {
		return model.User{}, "", err
	}
	if missing {
		// Take as long as a real check, so timing does not reveal which usernames exist.
		a.PasswordHash = s.decoy
	}
	ok, err := s.verify(ctx, a.PasswordHash, password)
	if err != nil {
		return model.User{}, "", err
	}
	if !ok || missing {
		return model.User{}, "", ErrBadCredentials
	}
	s.throttle.clear(key)
	return a.User, s.sessions.start(a.ID), nil
}

func (s *Service) SignOut(token string) { s.sessions.end(token) }

func (s *Service) SessionUser(ctx context.Context, token string) (model.User, error) {
	id, ok := s.sessions.user(token)
	if !ok {
		return model.User{}, repository.ErrNotFound
	}
	a, err := s.Users.Get(ctx, id)
	return a.User, err
}

// ChangePassword signs the account out everywhere and returns a token for a fresh session.
func (s *Service) ChangePassword(ctx context.Context, user model.User, current, next, client string) (string, error) {
	key := client + "\n" + user.Username
	if !s.throttle.attempt(key) {
		return "", ErrThrottled
	}
	a, err := s.Users.Get(ctx, user.ID)
	if err != nil {
		return "", err
	}
	ok, err := s.verify(ctx, a.PasswordHash, current)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", &ValidationError{map[string]string{"currentPassword": "That is not your current password."}}
	}
	s.throttle.clear(key)
	if err := s.setPassword(ctx, user.ID, next, "newPassword"); err != nil {
		return "", err
	}
	return s.sessions.start(user.ID), nil
}

func (s *Service) setPassword(ctx context.Context, id, password, field string) error {
	if problem := passwordProblem(password); problem != "" {
		return &ValidationError{map[string]string{field: problem}}
	}
	hash, err := s.hash(password)
	if err != nil {
		return err
	}
	if err := s.Users.SetPassword(ctx, id, hash); err != nil {
		return err
	}
	s.sessions.endAll(id)
	return nil
}

// ---- Administration ----

func (s *Service) ListUsers(ctx context.Context) ([]model.User, error) {
	accounts, err := s.Users.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]model.User, len(accounts))
	for i, a := range accounts {
		out[i] = a.User
	}
	return out, nil
}

// CreateUser adds a viewer. There is deliberately no way to create another admin here.
func (s *Service) CreateUser(ctx context.Context, actor model.User, in model.UserInput) (model.User, error) {
	u, err := s.createAccount(ctx, newID("user"), model.RoleViewer, in)
	if err != nil {
		return u, err
	}
	return u, s.record(ctx, "added", "Created the account "+u.Username, actor.Name)
}

func (s *Service) createAccount(ctx context.Context, id string, role model.Role, in model.UserInput) (model.User, error) {
	u := model.User{ID: id, Username: cleanUsername(in.Username), Name: strings.TrimSpace(in.Name), Email: strings.TrimSpace(in.Email), Role: role, CreatedAt: s.Now().UTC()}
	if u.Name == "" {
		u.Name = u.Username
	}
	bad := map[string]string{}
	if !usernamePattern.MatchString(u.Username) {
		bad["username"] = "Use 3 to 32 letters, numbers, dots, dashes or underscores, starting with a letter or number."
	}
	if utf8.RuneCountInString(u.Name) > 80 {
		bad["name"] = "Keep the name under 80 characters."
	}
	if u.Email != "" {
		if a, err := mail.ParseAddress(u.Email); err != nil || a.Address != u.Email {
			bad["email"] = "Enter a valid email address, or leave this empty."
		}
	}
	if problem := passwordProblem(in.Password); problem != "" {
		bad["password"] = problem
	}
	if len(bad) > 0 {
		return u, &ValidationError{bad}
	}
	u.Avatar = initials(u.Name)
	hash, err := s.hash(in.Password)
	if err != nil {
		return u, err
	}
	err = s.Users.Create(ctx, model.Account{User: u, PasswordHash: hash})
	if errors.Is(err, repository.ErrConflict) {
		return u, &ValidationError{map[string]string{"username": "That username is taken."}}
	}
	return u, err
}

func initials(name string) string {
	var out []rune
	for _, word := range strings.Fields(name) {
		r, _ := utf8.DecodeRuneInString(word)
		if out = append(out, r); len(out) == 2 {
			break
		}
	}
	return strings.ToUpper(string(out))
}

// ResetPassword sets a new password for someone who has forgotten theirs.
func (s *Service) ResetPassword(ctx context.Context, actor model.User, id, password string) error {
	a, err := s.Users.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.setPassword(ctx, id, password, "password"); err != nil {
		return err
	}
	return s.record(ctx, "edited", "Reset the password for "+a.Username, actor.Name)
}

func (s *Service) DeleteUser(ctx context.Context, actor model.User, id string) error {
	a, err := s.Users.Get(ctx, id)
	if err != nil {
		return err
	}
	if a.Role == model.RoleAdmin {
		return ErrProtected
	}
	if err := s.Users.Delete(ctx, id); err != nil {
		return err
	}
	s.sessions.endAll(id)
	if err := errors.Join(s.Watchlist.Clear(ctx, id), s.Progress.Clear(ctx, id)); err != nil {
		return err
	}
	return s.record(ctx, "removed", "Deleted the account "+a.Username, actor.Name)
}

// CreateFirstAdmin runs at startup and does nothing once an admin exists. With no
// password given it makes one up and returns it, so there is never a default password.
func (s *Service) CreateFirstAdmin(ctx context.Context, id, username, password string) (generated string, err error) {
	accounts, err := s.Users.List(ctx)
	if err != nil || slices.ContainsFunc(accounts, func(a model.Account) bool { return a.Role == model.RoleAdmin }) {
		return "", err
	}
	if password == "" {
		generated = strings.ToLower(rand.Text()[:16])
		password = generated
	}
	name := cleanUsername(username)
	if name != "" {
		name = strings.ToUpper(name[:1]) + name[1:]
	}
	_, err = s.createAccount(ctx, id, model.RoleAdmin, model.UserInput{Username: username, Name: name, Password: password})
	var invalid *ValidationError
	if errors.As(err, &invalid) {
		for field, message := range invalid.Fields {
			return "", errors.New(field + ": " + message)
		}
	}
	return generated, err
}

// ResetPasswordByUsername recovers an account from the command line.
func (s *Service) ResetPasswordByUsername(ctx context.Context, username string) (string, error) {
	a, err := s.Users.ByUsername(ctx, cleanUsername(username))
	if err != nil {
		return "", err
	}
	password := strings.ToLower(rand.Text()[:16])
	return password, s.setPassword(ctx, a.ID, password, "password")
}
