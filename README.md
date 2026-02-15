# Reddit Fetcher

Go application that fetches and displays top posts from Reddit's r/ArtificialInteligence subreddit.

## Requirements

- Go 1.x or higher

## Installation

```bash
git clone <repository-url>
cd reddit-fetcher
```

## Run

```bash
go run main.go
```

## Build

```bash
go build -o reddit-fetcher
./reddit-fetcher
```

## Usage

Run the program to fetch the top 5 posts from r/ArtificialInteligence:

```bash
go run main.go
```

Output format:
```
1. Post Title
   by author_name
   https://post-url.com

2. Another Post Title
   by another_author
   https://another-url.com
```

## Implementation Details

- Fetches top 5 posts from r/ArtificialInteligence using Reddit's JSON API
- Uses custom User-Agent header to comply with Reddit API guidelines
- Parses JSON response and extracts post title, author, and URL
- No Reddit API authentication required (uses public JSON endpoint)

## Customization

To fetch from a different subreddit or change the limit, modify the URL in `fetchDatafromJSON()`:

```go
url := "https://www.reddit.com/r/YOUR_SUBREDDIT/top.json?limit=10"
```

Available sorting options:
- `/hot.json` - Hot posts
- `/new.json` - New posts
- `/top.json` - Top posts
- `/rising.json` - Rising posts

## Dependencies

Uses only Go standard library:
- `encoding/json` - JSON parsing
- `net/http` - HTTP requests
- `io` - Response reading
