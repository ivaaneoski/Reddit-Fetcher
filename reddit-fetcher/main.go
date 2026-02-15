package main

import (
	"fmt"
	"log"
	"reddit-fetcher/src"
)

func main() {
	fetchedData, err := src.FetchTopPosts("ArtificialIntelligence")
	if err != nil {
		log.Fatal("Error fetching top posts:", err)
	}
	fmt.Println(string(fetchedData))
}