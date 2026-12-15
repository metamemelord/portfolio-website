package model

import "encoding/json"

type Repository struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Language     string `json:"language"`
	PushedAt     string `json:"pushed_at"`
	HtmlUrl      string `json:"html_url"`
	Homepage     string `json:"homepage,omitempty"`
	ForkUrl      string `json:"fork_url,omitempty"`
	ForkHomepage string `json:"fork_homepage,omitempty"`
	Private      bool   `json:"private"`
	fork         bool
}

type RepositoryParent struct {
	HtmlUrl  string `json:"html_url"`
	Homepage string `json:"homepage,omitempty"`
	Language string `json:"language"`
}

type RepositoryDetails struct {
	Parent *RepositoryParent `json:"parent"`
}

func (r *Repository) UnmarshalJSON(data []byte) error {
	var repository struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Language    string `json:"language"`
		PushedAt    string `json:"pushed_at"`
		HtmlUrl     string `json:"html_url"`
		Homepage    string `json:"homepage"`
		Fork        bool   `json:"fork"`
		Private     bool   `json:"private"`
	}

	if err := json.Unmarshal(data, &repository); err != nil {
		return err
	}

	*r = Repository{
		Name:        repository.Name,
		Description: repository.Description,
		Language:    repository.Language,
		PushedAt:    repository.PushedAt,
		HtmlUrl:     repository.HtmlUrl,
		Homepage:    repository.Homepage,
		Private:     repository.Private,
		fork:        repository.Fork,
	}

	return nil
}

func (r *Repository) IsFork() bool {
	return r.fork
}
