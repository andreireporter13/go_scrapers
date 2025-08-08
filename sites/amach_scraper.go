package sites

import (
	"fmt"
	"go-scrapers/models"
	"go-scrapers/utils"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type AmachScraper struct {
	URL string
}

func (s *AmachScraper) FetchData() ([]models.JobItem, error) {
	doc, err := utils.FetchRawBody(s.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch document: %w", err)
	}

	var jobs []models.JobItem

	doc.Find("div.col-md-9").Each(func(i int, sel *goquery.Selection) {
		title := strings.TrimSpace(sel.Find("h3.h3-list-job-title a").Text())
		link, exists := sel.Find("h3.h3-list-job-title a").Attr("href")
		if !exists || link == "" {
			return
		}

		locationSel := sel.Find("p.job-info").FilterFunction(func(i int, s *goquery.Selection) bool {
			return s.Find("i.glyphicon-map-marker").Length() > 0
		})
		location := strings.TrimSpace(locationSel.Text())

		if location == "" {
			location = ""
		}

		country := "Romania"
		city := []string{location}

		job := models.JobItem{
			JobTitle:    title,
			JobLink:     link,
			Company:     "Crosswork", // schimbă după nevoie
			Country:     country,
			City:        city,
			Remote:      "no",
			County:      []string{},
			LogoCompany: "", // adaugă link logo dacă ai
		}

		jobs = append(jobs, job)
	})

	return jobs, nil
}
