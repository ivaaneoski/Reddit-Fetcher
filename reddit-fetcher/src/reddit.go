package reddit

import (
	"encoding/json"
	"log"
	"net/http"
)

type RedditResponse struct {
	Data struct {
		Children []struct {
			Data struct {
				Title string `json:"title"`
				URL   string `json:"url"`
			} `json:"data"`
		} `json:"children"`
	} `json:"data"`
}

func FetchTopPosts(subreddit string) ([]string, error) {
	url := "https://www.reddit.com/r/" + subreddit + "/top.json?limit=5"
	resp, err := http.Get(url)
	if err != nil {
		log.Fatal("Error fetching the subreddit:", err)
		return nil, err
	}
	defer resp.Body.Close()

	var redditResponse RedditResponse
	if err := json.NewDecoder(resp.Body).Decode(&redditResponse); err != nil {
		log.Fatal("Error decoding JSON response:", err)
		return nil, err
	}

	var topPosts []string
	for _, child := range redditResponse.Data.Children {
		topPosts = append(topPosts, child.Data.Title+" ("+child.Data.URL+")")
	}

	return topPosts, nil
}