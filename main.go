package main

import (
	"fmt"
	"time"
	"apitracker/tracker"
)

func main() {
	urls := []string{
		"https://www.google.com",
		"https://www.github.com",
	}

	for {
		for _, url := range urls {
			result := tracker.CheckURL(url)
			tracker.SaveCheck(result)
			fmt.Printf("%s => %d (%dms)\n", result.URL, result.StatusCode, result.ResponseMs)
		}
		time.Sleep(5 * time.Minute)
	}
}
