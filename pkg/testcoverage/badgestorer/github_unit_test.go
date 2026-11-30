package badgestorer_test

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-github/v88/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	. "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/badgestorer"
)

func TestGitPublicURL(t *testing.T) {
	t.Parallel()

	const expectedURL = "https://raw.githubusercontent.com/acme/project/main/coverage.svg"

	url := GitPublicURL(Git{
		Owner: "acme", Repository: "project", Branch: "main", FileName: "coverage.svg",
	})
	assert.Equal(t, expectedURL, url)
}

func TestGithubStore(t *testing.T) {
	t.Parallel()

	const badge = "new badge content"

	//nolint:lll // relax
	tests := []struct {
		name       string
		getStatus  int
		getBody    string
		putStatus  int
		wantPut    bool
		wantUpdate bool
		wantErr    string
		wantSHA    string
	}{
		{name: "creates missing badge", getStatus: http.StatusNotFound, putStatus: http.StatusOK, wantPut: true, wantUpdate: true},
		{name: "leaves matching badge", getStatus: http.StatusOK, getBody: contentResponse(badge, "old-sha"), wantUpdate: false},
		{name: "updates changed badge", getStatus: http.StatusOK, getBody: contentResponse("old badge", "old-sha"), putStatus: http.StatusOK, wantPut: true, wantUpdate: true, wantSHA: "old-sha"},
		{name: "returns get error", getStatus: http.StatusInternalServerError, wantErr: "get badge content"},
		{name: "returns update error", getStatus: http.StatusNotFound, putStatus: http.StatusInternalServerError, wantPut: true, wantErr: "update badge contents"},
		{name: "rejects directory", getStatus: http.StatusOK, getBody: `[]`, wantErr: "is not a file"},
		{name: "rejects invalid content", getStatus: http.StatusOK, getBody: `{"encoding":"base64","content":"%"}`, wantErr: "decode badge content"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			putCalls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method {
				case http.MethodGet:
					assert.Equal(t, "/api/v3/repos/acme/project/contents/coverage.svg", r.URL.Path)
					assert.Equal(t, "main", r.URL.Query().Get("ref"))
					w.WriteHeader(tt.getStatus)
					_, err := w.Write([]byte(tt.getBody))
					assert.NoError(t, err)
				case http.MethodPut:
					putCalls++

					assert.Equal(t, tt.wantSHA, requestSHA(t, r))
					w.WriteHeader(tt.putStatus)
					_, err := w.Write([]byte(`{}`))
					assert.NoError(t, err)
				default:
					t.Errorf("unexpected method %s", r.Method)
				}
			}))
			t.Cleanup(server.Close)

			updated, err := newGithubStorer(t, server, Git{
				Owner:      "acme",
				Repository: "project",
				Branch:     "main",
				FileName:   "coverage.svg",
			}).Store([]byte(badge))

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tt.wantUpdate, updated)
			assert.Equal(t, map[bool]int{true: 1, false: 0}[tt.wantPut], putCalls)
		})
	}
}

func TestGithubStoreClientError(t *testing.T) {
	t.Parallel()

	s := NewGithubWithClient(Git{}, func() (*github.Client, error) {
		return nil, errors.New("client failed")
	})
	updated, err := s.Store(nil)

	assert.False(t, updated)
	assert.ErrorContains(t, err, "create github client: client failed")
}

func newGithubStorer(t *testing.T, server *httptest.Server, cfg Git) Storer {
	t.Helper()

	url := github.WithEnterpriseURLs(server.URL+"/api/v3/", server.URL+"/api/uploads/")
	client, err := github.NewClient(url)
	require.NoError(t, err)

	return NewGithubWithClient(cfg, func() (*github.Client, error) {
		return client, nil
	})
}

func contentResponse(content, sha string) string {
	return fmt.Sprintf(`{"encoding":"base64","content":%q,"sha":%q}`,
		base64.StdEncoding.EncodeToString([]byte(content)),
		sha,
	)
}

func requestSHA(t *testing.T, r *http.Request) string {
	t.Helper()

	var options github.RepositoryContentFileOptions
	require.NoError(t, json.NewDecoder(r.Body).Decode(&options))

	return options.GetSHA()
}
