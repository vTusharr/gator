package main

import (
	"fmt"
	_ "github.com/lib/pq"
	"github.com/vtusharr/gator/internal/config"
	"github.com/vtusharr/gator/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

type Command struct {
	name string
	args []string
}

type Commands struct {
	commands map[string]func(*state, Command) error
}

func (c *Commands) run(s *state, cmd Command) error {
	torun, ok := c.commands[cmd.name]
	if !ok {
		return fmt.Errorf("command not found")
	}

	if err := torun(s, cmd); err != nil {
		return err
	}

	return nil
}

func (c *Commands) register(name string, f func(*state, Command) error) {

	c.commands[name] = f

}
