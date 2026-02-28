package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/vtusharr/gator/internal/database"
)

func handlerBrowse(s *state, cmd Command, user database.User) error {
	limit := 2
	if len(cmd.args) > 0 {
		parsedLimit, err := strconv.Atoi(cmd.args[0])
		if err == nil && parsedLimit > 0 {
			limit = parsedLimit
		} else {
			return fmt.Errorf("invalid limit provided")
		}
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("couldn't get posts: %w", err)
	}

	for _, post := range posts {
		fmt.Printf("[[[ %s ]]]\n", post.Title)
		fmt.Printf("Link: %s\n", post.Url)
		fmt.Printf("Published: %s\n", post.PublishedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("%s\n\n", post.Description)
	}

	return nil
}
