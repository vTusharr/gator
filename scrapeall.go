package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vtusharr/gator/internal/database"
)

func Scrapeall(s *state, cmd Command) error {
	nxt_feed, err := s.db.GetNextfeedtofetch(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get next feed to fetch: %w", err)
	}

	for _, feed := range nxt_feed {
		err := s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
			ID:            feed.ID,
			LastFetchedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
		})
		if err != nil {
			return fmt.Errorf("failed to mark feed fetched: %w", err)
		}

		rssData, err := fetchFeed(context.Background(), feed.Url)
		if err != nil {
			fmt.Printf("couldn't fetch feed (%s): %v\n", feed.Name, err)
			continue
		}

		fmt.Printf("Fetched %d posts from %s\n", len(rssData.Channel.Item), feed.Name)

		for _, item := range rssData.Channel.Item {
			parsedTime := parsePubDate(item.PubDate)

			_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
				ID:          uuid.New(),
				CreatedAt:   time.Now().UTC(),
				UpdatedAt:   time.Now().UTC(),
				Title:       item.Title,
				Url:         item.Link,
				Description: item.Description,
				PublishedAt: parsedTime,
				FeedID:      feed.ID,
			})

			if err != nil {
				if !strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
					fmt.Printf("Error saving post: %v\n", err)
				}
			}
		}
	}

	return nil
}

func parsePubDate(pubdate string) time.Time {
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC3339,
		"2006-01-02T15:04:05Z",
	}

	for _, layout := range layouts {
		t, err := time.Parse(layout, pubdate)
		if err == nil {
			return t
		}
	}

	return time.Now().UTC()
}
