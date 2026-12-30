package badgestorer

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/go-github/v88/github"
)

type Git struct {
	Token      string
	Owner      string
	Repository string
	Branch     string
	FileName   string
}

func GitPublicURL(cfg Git) string {
	return fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/%s",
		cfg.Owner, cfg.Repository, cfg.Branch, cfg.FileName,
	)
}

type githubStorer struct {
	cfg       Git
	newClient func() (*github.Client, error)
}

func NewGithub(cfg Git) Storer {
	return &githubStorer{
		cfg: cfg,
		newClient: func() (*github.Client, error) {
			return github.NewClient(github.WithAuthToken(cfg.Token))
		},
	}
}

//nolint:maintidx // relax
func (s *githubStorer) Store(data []byte) (bool, error) {
	git := s.cfg

	client, err := s.newClient()
	if err != nil { // coverage-ignore
		return false, fmt.Errorf("create github client: %w", err)
	}

	updateBadge := func(sha *string) (bool, error) {
		_, _, errUpdate := client.Repositories.UpdateFile(
			context.Background(),
			git.Owner,
			git.Repository,
			git.FileName,
			&github.RepositoryContentFileOptions{
				Message: github.Ptr("update badge " + git.FileName),
				Content: data,
				Branch:  &git.Branch,
				SHA:     sha,
			},
		)
		if errUpdate != nil { // coverage-ignore
			return false, fmt.Errorf("update badge contents: %w", errUpdate)
		}

		return true, nil // has changed
	}

	fc, _, _, err := client.Repositories.GetContents(
		context.Background(),
		git.Owner,
		git.Repository,
		git.FileName,
		&github.RepositoryContentGetOptions{Ref: git.Branch},
	)

	var ghErr *github.ErrorResponse
	if errors.As(err, &ghErr) {
		if ghErr.Response != nil && ghErr.Response.StatusCode == http.StatusNotFound {
			return updateBadge(nil) // when badge is not found create it
		}
	}

	if err != nil { // coverage-ignore
		return false, fmt.Errorf("get badge content: %w", err)
	}

	if fc == nil { // coverage-ignore
		// path exists but is not a file (e.g. a directory)
		return false, fmt.Errorf("badge path %q in %s/%s (branch %s) is not a file",
			git.FileName, git.Owner, git.Repository, git.Branch,
		)
	}

	content, err := fc.GetContent()
	if err != nil { // coverage-ignore
		return false, fmt.Errorf("decode badge content: %w", err)
	}

	if content == string(data) { // same badge already exists... do nothing
		return false, nil
	}

	return updateBadge(fc.SHA)
}
