package main

import (
	"context"
	"fmt"

	"github.com/vtusharr/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd Command, user database.User) error) func(*state, Command) error {
	return func(s *state, cmd Command) error {
		curr_user := s.cfg.Curr_user
		if curr_user == nil {
			return fmt.Errorf("no current user")
		}

		user, err := s.db.GetUser(context.Background(), *curr_user)
		if err != nil {
			return fmt.Errorf("user not found")
		}

		return handler(s, cmd, user)
	}
}
