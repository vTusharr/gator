package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vtusharr/gator/internal/database"
)

func handlerAddFeed(s *state, cmd Command, user database.User) error {

	if len(cmd.args) != 2 {
		return fmt.Errorf("addfeed requires two arguments (name,url)  ")
	}

	name_feed, url := cmd.args[0], cmd.args[1]

	name_feed = strings.Trim(name_feed, "\"'")

	url = strings.Trim(url, "\"'")

	//set arg

	feed, err := s.db.AddFeed(context.Background(), database.AddFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      name_feed,
		Url:       url,
		UserID:    user.ID,
	})
	if err != nil {
		return fmt.Errorf("couldn't add feed: %w", err)
	}

	feed_follow := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	_, errr := s.db.CreateFeedFollow(context.Background(), feed_follow)
	if errr != nil {
		return fmt.Errorf("failed to  follow feed")
	}

	fmt.Printf("added feed :%v and followed by :%v\n", feed.Name, user.Name)

	return nil

}
