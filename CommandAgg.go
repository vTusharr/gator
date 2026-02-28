package main

import (
	"fmt"
	"time"
)

func handlerAgg(s *state, cmd Command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("not enough arguments: requires time duration")
	}
	time_bw_req := cmd.args[0]

	fmt.Println("Starting feed aggregation")
	timey, err := time.ParseDuration(time_bw_req)
	if err != nil {
		return fmt.Errorf("invalid duration: %v", err)
	}

	ticker := time.NewTicker(timey)
	for ; ; <-ticker.C {
		Scrapeall(s, cmd)
	}

	return nil
}
