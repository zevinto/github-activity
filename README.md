# GitHub User Activity CLI Tool

## Overview

This is a simple command-line interface (CLI) tool that fetches and displays a GitHub user's recent activity. It uses the GitHub API to retrieve user events and outputs them in a clear format, such as commit pushes, issue creation, or repository starring.

Source: https://roadmap.sh/projects/github-user-activity

## Features

- Accepts a GitHub username as a command-line argument.
- Fetches recent activity via the GitHub API (`https://api.github.com/users/<username>/events`).
- Displays up to 10 recent events in the following format:
  - Pushed 3 commits to username/repository
  - Opened an issue in username/repository
  - Starred username/repository
- Handles errors gracefully, such as invalid usernames or API failures.
- Built with Go standard library, no external dependencies.

## Installation

Ensure you have Go (version 1.16 or higher) installed on your system.

1. Clone or download this project:

   ```bash
   git clone <repository-url>
   cd github-activity-cli
   ```

2. Run the program directly:

   ```bash
   go run github_activity.go <username>
   ```

3. (Optional) Build an executable:

   ```bash
   go build -o github-activity github_activity.go
   ./github-activity <username>
   ```

## Usage

Run the following command in your terminal, replacing `<username>` with the target GitHub username:

```bash
go run github_activity.go <username>
```

### Example

```bash
go run github_activity.go kamranahmedse
```

Example output:

```
Recent activity for kamranahmedse:
- Pushed 3 commits to kamranahmedse/developer-roadmap at 2025-09-01 12:34:56
- Opened an issue in kamranahmedse/developer-roadmap at 2025-09-01 10:22:33
- Starred torvalds/linux at 2025-08-31 15:45:22
```

### Error Handling

- If no username is provided, the program displays usage instructions and exits:

  ```
  Usage: go run github_activity.go <username>
  ```

- If the username is invalid or the API request fails, an appropriate error is shown:

  ```
  Error: user 'invaliduser' not found
  ```

## Development

### Prerequisites

- Go (version 1.16 or higher).
- Internet connection to access the GitHub API.

### Project Structure

- `github_activity.go`: Main program file containing all logic.

### Building and Testing

Run tests (if added):

```bash
go test
```

Build the program:

```bash
go build
```

## Contributing

Contributions are welcome! Please follow these steps:

1. Fork this repository.
2. Create a new branch (`git checkout -b feature/your-feature`).
3. Commit your changes (`git commit -m 'Add your feature'`).
4. Push to the branch (`git push origin feature/your-feature`).
5. Create a Pull Request.

## Advanced Features

To extend this project, consider:

- Adding command-line flags to filter by event type (e.g., `--type=PushEvent`).
- Implementing local caching to reduce API calls.
- Exploring other GitHub API endpoints to fetch additional user or repository details.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

## Contact

For issues or suggestions, please open an Issue on the GitHub repository.
