package sites

import "go-scrapers/models"

type Scraper interface {
	FetchData() ([]models.JobItem, error)
}
