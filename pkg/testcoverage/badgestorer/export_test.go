package badgestorer

import "github.com/google/go-github/v88/github"

var CreateS3Client = createS3Client

func NewGithubWithClient(cfg Git, newClient func() (*github.Client, error)) Storer {
	return &githubStorer{cfg: cfg, newClient: newClient}
}
