package models

type JobItem struct {
	JobTitle    string   `json:"job_title"`
	JobLink     string   `json:"job_link"`
	Company     string   `json:"company"`
	Country     string   `json:"country"`
	County      []string `json:"county"`
	City        []string `json:"city"`
	Remote      string   `json:"remote"`
	LogoCompany string   `json:"logo_company"`
}
