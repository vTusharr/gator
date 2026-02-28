package main

import (
	"context"
	"fmt"

	_ "github.com/lib/pq"
	"github.com/vtusharr/gator/internal/database"
)

func handlerUnfollow(s *state, cmd Command, user database.User) error {

	if len(cmd.args) != 1 {
		return fmt.Errorf("invalid number of arguments")
	}

	url_id, err := s.db.GetFeedByURL(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("feed not found")
	}

	err = s.db.UnfollowFeed(context.Background(), database.UnfollowFeedParams{
		UserID: user.ID,
		FeedID: url_id.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to unfollow feed")
	}

	return nil
}
