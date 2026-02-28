package main

import (
	"context"
	"fmt"

	//"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/vtusharr/gator/internal/database"
	// "github.com/vtusharr/gator/internal/database"
)

func handlerFollowing(s *state, cmd Command, user database.User) error {
	ctx := context.Background()

	follows, err := s.db.GetFeedFollowsForUser(ctx, user.ID)
	if err != nil {
		return err
	}

	for _, follow := range follows {
		fmt.Println(follow.FeedName)
	}

	return nil
}
