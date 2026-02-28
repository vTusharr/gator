package main

import (
	"context"
	_ "github.com/lib/pq"
)

func handlerDelete(s *state, cmd Command) error {
	e := s.db.DeleteAll(context.Background())
	return e
}
