package main

import (
	"fmt"
	"go-scrapers/models"
	"go-scrapers/sites"
)

func main() {

	// Croswork Spider
	jobs, err := run("https://crosswork.sincron.biz")
	if err != nil {
		fmt.Println("Error fetching jobs:", err)
		return
	}

	fmt.Println("Found jobs", len(jobs))
}

func run(url string) ([]models.JobItem, error) {
	scraper := &sites.AmachScraper{
		URL: url,
	}

	return scraper.FetchData()
}
