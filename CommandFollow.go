package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/vtusharr/gator/internal/database"
)

func handlerFollow(s *state, cmd Command, user database.User) error {

	if len(cmd.args) != 1 {
		return fmt.Errorf("invalid number of arguments")
	}

	cmd.args[0] = strings.TrimSpace(cmd.args[0])
	url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("feed not found")
	}

	feed_id := feed.ID

	feed_follow_id := uuid.New()

	feed_follow := database.CreateFeedFollowParams{
		ID:        feed_follow_id,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    feed_id,
	}

	got, err := s.db.CreateFeedFollow(context.Background(), feed_follow)
	if err != nil {
		return fmt.Errorf("failed to create feed follow")
	}

	if len(got) == 0 {
		return fmt.Errorf("insert failed")
	}

	fmt.Printf("followed :%v  by user :%v", got[0].FeedName, got[0].UserName)
	return nil
}
