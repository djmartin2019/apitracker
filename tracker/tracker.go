package tracker

import (
	"fmt"
	"net/http"
	"time"
	"apitracker/models"
)

func CheckURL (url string) models.Check {
	start := time.Now()
	resp, err := http.Get(url)
	duration := time.Since(start)

	code := 0
	if err != nil {
		fmt.Println("Error pinging:", url, err)
	} else {
		code = resp.StatusCode
		resp.Body.Close()
	}

	return models.Check{
		URL:		url,
		StatusCode:	code,
		ResponseMs:	duration.Milliseconds(),
		CheckedAt:	time.Now(),
	}
}
