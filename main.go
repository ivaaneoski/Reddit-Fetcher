package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type RedditResponse struct {
	Data struct {
		Children []struct {
			Data struct {
				Title  string
				URL    string
				Author string
			}
		}
	}
}

func main() {
	data := fetchDatafromJSON()
	// fmt.Println(string(fetchedData))

	var redditResp RedditResponse
	err := json.Unmarshal(data, &redditResp)

	if err!= nil {
		log.Fatal("Error Parsing the JSON : ",err)
	}
	for i, post := range redditResp.Data.Children {
		fmt.Printf("%d. %s\n   by %s\n   %s\n\n", i+1, post.Data.Title, post.Data.Author, post.Data.URL)
	}
}

func fetchDatafromJSON() []byte {
	url := "https://www.reddit.com/r/ArtificialInteligence/top.json?limit=5"
	
	req,err := http.NewRequest("GET",url,nil)
	if err!= nil {
		log.Fatal("Error creating request: ", err)

	}
	req.Header.Set(
		"User-Agent","go:reddit.fetcher:0.1v (by /u/TemperatureProud180)")


	client := &http.Client{}
	resp, err := client.Do(req)
    if err != nil {
		log.Fatal("Error Fetching the link:", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("Error reading response", err)
	}
	return body
}
