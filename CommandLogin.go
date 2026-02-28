package main

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"os"
)

func handlerLogin(s *state, cmd Command) error {

	if len(cmd.args) <= 0 {
		return fmt.Errorf("username is required")
	}

	name := cmd.args[0]

	_, err := s.db.GetUser(context.Background(), name)
	if err != nil {
		// user not found
		if err == sql.ErrNoRows {
			os.Exit(1)
		}
		// other DB error
		return fmt.Errorf("couldn't find user: %w", err)
	}

	if err := s.cfg.Setuser(name); err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Println("User switched successfully!")
	return nil
}
