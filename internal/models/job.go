package models

type Job struct {
	Prompt   string `json:"prompt"`
	Provider string `json:"provider"`
}
