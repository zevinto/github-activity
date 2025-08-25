package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/zevinto/github-activity/internal/activity"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: go run github_activity.go <username>\n")
		os.Exit(1)
	}

	if len(os.Args) != 2 {
		flag.Usage()
	}

	username := os.Args[1]
	events, err := activity.FetchGitHubActivity(username)
	if err != nil {
		fmt.Printf("Error: %s\n", err)
		os.Exit(1)
	}

	if len(events) == 0 {
		fmt.Printf("No recent activity found for %s.\n", username)
		return
	}

	fmt.Printf("Recent activity for %s:\n", username)
	activity.DisplayActivity(events)
}
