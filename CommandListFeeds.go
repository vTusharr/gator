package main

import (
	"context"
	"fmt"
)

func handlerListFeeds(s *state, cmd Command) error {

	feedarray, _ := s.db.GetFeeds(context.Background())

	for i := range feedarray {
		fmt.Println(feedarray[i].Name)
		fmt.Println(feedarray[i].Url)
		name_user, err := s.db.GetUserNameByID(context.Background(), feedarray[i].UserID)
		if err == nil {
			fmt.Println(name_user)
		}

	}

	return nil
}
