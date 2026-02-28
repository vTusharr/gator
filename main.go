package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/vtusharr/gator/internal/config"
	"github.com/vtusharr/gator/internal/database"
)

func main() {
	cfg, _ := config.Read()

	db, err := sql.Open("postgres", *cfg.Url)
	if err != nil {
		log.Fatalf("error connecting to db: %v", err)
	}
	defer db.Close()

	dbQueries := database.New(db)

	programState := &state{
		db:  dbQueries,
		cfg: &cfg,
	}

	new_cmds := Commands{
		commands: make(map[string]func(*state, Command) error),
	}

	// Register the login command handler
	new_cmds.register("login", handlerLogin)
	new_cmds.register("register", handlerRegister)
	new_cmds.register("reset", handlerDelete)
	new_cmds.register("users", handlerGetUsers)
	new_cmds.register("agg", handlerAgg)
	new_cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	new_cmds.register("feeds", handlerListFeeds)
	new_cmds.register("follow", middlewareLoggedIn(handlerFollow))
	new_cmds.register("following", middlewareLoggedIn(handlerFollowing))
	new_cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	new_cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	// Get command-line arguments
	ip := os.Args

	// Check
	if len(ip) < 2 {
		fmt.Println("not enough arguments provided")
		os.Exit(1)
	}

	cmdName := ip[1]
	cmdArgs := []string{}
	if len(ip) > 2 {
		cmdArgs = ip[2:]
	}

	cmd := Command{
		name: cmdName,
		args: cmdArgs,
	}

	// Run
	er := new_cmds.run(programState, cmd)
	if er != nil {
		fmt.Println(er)
		os.Exit(1)
	}
}
