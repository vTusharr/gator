package main

import (
	"context"
	"fmt"
	_ "github.com/lib/pq"
)

func handlerGetUsers(s *state, cmd Command) error {
	rows, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, i := range rows {
		n := i.Name
		if n == *s.cfg.Curr_user {
			n += " (current)"
		}
		fmt.Println(n)
	}
	return nil
}
