# Reddit News Fetcher

## Overview
This project is a command-line interface (CLI) application that fetches the top posts from a specified subreddit on Reddit. It utilizes the Reddit API to retrieve data and display it in a user-friendly format.

## Project Structure
```
reddit-fetcher
├── main.go
├── src
│   ├── reddit.go
│   └── utils.go
├── go.mod
└── README.md
```

## Getting Started

### Prerequisites
- Go (version 1.16 or higher) installed on your machine.
- An internet connection to fetch data from Reddit.

### Installation
1. Clone the repository:
   ```
   git clone <repository-url>
   cd reddit-fetcher
   ```

2. Initialize the Go module (if not already done):
   ```
   go mod init reddit-fetcher
   ```

### Running the Application
To run the application, execute the following command in your terminal:
```
go run main.go
```

### Fetching Data
The application currently fetches the top posts from the subreddit "ArtificialIntelligence". You can modify the subreddit in the `src/reddit.go` file to fetch data from other subreddits.

### Future Improvements
- Implement error handling for HTTP requests.
- Add functionality to fetch posts from different subreddits based on user input.
- Enhance the output format for better readability.

## License
This project is open-source and available under the MIT License.