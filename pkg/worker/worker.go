package worker

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"

	"github.com/metamemelord/portfolio-website/model"
)

var githubWPMutex sync.RWMutex
var workerQueueRWMutex sync.RWMutex

const githubRepoLimit = 50

type Data struct {
	GithubData    []*model.Repository
	WordpressData []*model.Post
}

var data = &Data{}

func GetData() Data {
	githubWPMutex.RLock()
	defer githubWPMutex.RUnlock()
	return *data
}

var dataProcessingQueue = []func(){}

func EnqueueWorkerOps(f func()) {
	log.Println("Enqueuing new operation to run in worker")
	workerQueueRWMutex.Lock()
	defer workerQueueRWMutex.Unlock()
	dataProcessingQueue = append(dataProcessingQueue, f)
}

func ExecuteWorkerOps() {
	log.Println("Executing worker operations")
	workerQueueRWMutex.RLock()
	defer workerQueueRWMutex.RUnlock()
	for _, f := range dataProcessingQueue {
		go f()
	}
}

func init() {
	EnqueueWorkerOps(githubPackageRefresher)
	EnqueueWorkerOps(wordpressPostRefresher)
	EnqueueWorkerOps(CheckAndMarkRedirectionInactive)
}

func githubPackageRefresher() {
	githubResponse := []*model.Repository{}
	sources := []struct {
		name string
		url  string
	}{
		{
			name: "metamemelord",
			url:  "https://api.github.com/users/metamemelord/repos?sort=pushed&direction=desc&per_page=100",
		},
		{
			name: "PlanckProject",
			url:  "https://api.github.com/orgs/PlanckProject/repos?type=public&sort=pushed&direction=desc&per_page=100",
		},
	}
	for _, source := range sources {
		repositories, err := fetchGithubRepos(source.url)
		if err != nil {
			log.Printf("Error while reading Github repositories from %s: %v", source.name, err)
			return
		}
		githubResponse = append(githubResponse, repositories...)
	}

	sort.Slice(githubResponse, func(i, j int) bool {
		return githubResponse[i].PushedAt > githubResponse[j].PushedAt
	})
	if len(githubResponse) > githubRepoLimit {
		githubResponse = githubResponse[:githubRepoLimit]
	}
	for _, repository := range githubResponse {
		if !repository.IsFork() {
			continue
		}

		parent, err := fetchGithubRepoParent(repository.HtmlUrl)
		if err != nil {
			log.Printf("Error while reading parent repository for %s: %v", repository.Name, err)
			continue
		}
		if parent != nil {
			repository.ForkUrl = parent.HtmlUrl
			repository.ForkHomepage = parent.Homepage
			if repository.Language == "" {
				repository.Language = parent.Language
			}
		}
	}

	githubWPMutex.Lock()
	data.GithubData = githubResponse
	githubWPMutex.Unlock()
}

func fetchGithubRepos(url string) ([]*model.Repository, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Github returned status %s", resp.Status)
	}

	repositories := []*model.Repository{}
	if err := json.NewDecoder(resp.Body).Decode(&repositories); err != nil {
		return nil, err
	}

	publicRepositories := repositories[:0]
	for _, repository := range repositories {
		if !repository.Private {
			publicRepositories = append(publicRepositories, repository)
		}
	}

	return publicRepositories, nil
}

func fetchGithubRepoParent(htmlURL string) (*model.RepositoryParent, error) {
	repoPath := strings.TrimPrefix(htmlURL, "https://github.com/")
	resp, err := http.Get(fmt.Sprintf("https://api.github.com/repos/%s", repoPath))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Github returned status %s for %s", resp.Status, repoPath)
	}

	var repository model.RepositoryDetails
	if err := json.NewDecoder(resp.Body).Decode(&repository); err != nil {
		return nil, err
	}
	if repository.Parent == nil {
		return nil, nil
	}

	return repository.Parent, nil
}

func wordpressPostRefresher() {
	resp, err := http.Get("https://public-api.wordpress.com/rest/v1.1/sites/metamemelord.wordpress.com/posts/")
	if err != nil {
		log.Println("Error while reading from WordPress", err)
		return
	}
	defer resp.Body.Close()
	wordpressResponse := &model.WordpressResponse{}
	err = json.NewDecoder(resp.Body).Decode(&wordpressResponse)
	customResponse := model.WordPressResponseToCustomResponse(*wordpressResponse)
	if err != nil {
		log.Println("Error while unmarshalling WordPress response", err)
		return
	}

	upb := len(customResponse)
	for idx, post := range customResponse {
		post.ID = upb - idx
	}
	githubWPMutex.Lock()
	data.WordpressData = customResponse
	githubWPMutex.Unlock()
}
