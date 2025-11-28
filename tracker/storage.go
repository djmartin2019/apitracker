package tracker

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"apitracker/models"
)

func SaveCheck(c models.Check) error {
	file, err := os.OpenFile("logs.csv", os.O_APPEND|os.O_CREATE|os.)_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	record := []string{
		c.URL,
		strconv.Itoa(c.StatusCode),
		strconv.FormatInt(c.ResponseMs, 10),
		c.CheckedAt.Format(time.RFC3339),
	}

	return writer.Write(record)
}
