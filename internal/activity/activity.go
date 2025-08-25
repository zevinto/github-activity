package activity

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Event represents a GitHub event from the API response.
type Event struct {
	Type      string    `json:"type"`
	Repo      Repo      `json:"repo"`
	Payload   Payload   `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
}

// Repo represents the repository in the event.
type Repo struct {
	Name string `json:"name"`
}

// Payload represents the payload of the event, varying by type
type Payload struct {
	Commits []Commits `json:"commits"`
	Action  string    `json:"action"`
}

// Commits represents a commit in PushEvent.
type Commits struct{}

// FetchGitHubActivity fetches recent events for a GitHub user.
func FetchGitHubActivity(username string) ([]Event, error) {
	url := fmt.Sprintf("https://api.github.com/users/%s/events", username)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "go-http-client")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("user %s not found", username)
		}
		return nil, fmt.Errorf("API request failed with status code: %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var events []Event
	if err := json.Unmarshal(body, &events); err != nil {
		return nil, err
	}
	return events, nil
}

// formatTimestamp formats the time to a readable string.
func formatTimestamp(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

// DisplayActivity prints the events in the required format.
func DisplayActivity(events []Event) {
	for i, event := range events {
		if i >= 10 {
			break
		}
		repoName := event.Repo.Name
		createdAt := formatTimestamp(event.CreatedAt)
		var msg string

		switch event.Type {
		case "PushEvent":
			commitCount := len(event.Payload.Commits)
			s := "s"
			if commitCount == 1 {
				s = ""
			}
			msg = fmt.Sprintf("Pushed %d commit(%s) to %s at %s", commitCount, s, repoName, createdAt)
		case "IssuesEvent":
			action := strings.Title(event.Payload.Action)
			msg = fmt.Sprintf("%s an issue in %s at %s", action, repoName, createdAt)
		case "WatchEvent":
			msg = fmt.Sprintf("Starred %s at %s", repoName, createdAt)
		case "PullRequestEvent":
			action := strings.Title(event.Payload.Action)
			msg = fmt.Sprintf("%s a pull request in %s at %s", action, repoName, createdAt)
		default:
			msg = fmt.Sprintf("Performed %s in %s at %s", event.Type, repoName, createdAt)
		}
		fmt.Printf("- %s\n", msg)
	}
}
