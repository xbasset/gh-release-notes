package ghapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/repository"
)

type Release struct {
	ID      int64  `json:"id"`
	TagName string `json:"tag_name"`
	Name    string `json:"name"`
	Body    string `json:"body"`
}

type CreateReleaseRequest struct {
	TagName    string `json:"tag_name"`
	Name       string `json:"name"`
	Body       string `json:"body"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

type UpdateReleaseRequest struct {
	Body       string  `json:"body"`
	Draft      *bool   `json:"draft,omitempty"`
	Prerelease *bool   `json:"prerelease,omitempty"`
	Name       *string `json:"name,omitempty"`
}

func clientForRepo() (*api.RESTClient, repository.Repository, error) {
	repo, err := repository.Current()
	if err != nil {
		return nil, repository.Repository{}, fmt.Errorf("failed to determine repository: %w", err)
	}
	c, err := api.NewRESTClient(api.ClientOptions{Host: repo.Host})
	if err != nil {
		return nil, repository.Repository{}, fmt.Errorf("failed to create GitHub REST client: %w", err)
	}
	return c, repo, nil
}

func GetReleaseByTag(ctx context.Context, tag string) (*Release, error) {
	_ = ctx
	c, repo, err := clientForRepo()
	if err != nil {
		return nil, err
	}
	var r Release
	endpoint := fmt.Sprintf("repos/%s/%s/releases/tags/%s", repo.Owner, repo.Name, tag)
	if err := c.Get(endpoint, &r); err != nil {
		var httpErr *api.HTTPError
		if errors.As(err, &httpErr) && httpErr != nil {
			if httpErr.StatusCode == 404 {
				return nil, nil
			}
		}
		return nil, err
	}
	return &r, nil
}

func CreateRelease(ctx context.Context, tag string, body string, draft bool, prerelease bool) (*Release, error) {
	_ = ctx
	c, repo, err := clientForRepo()
	if err != nil {
		return nil, err
	}
	req := CreateReleaseRequest{TagName: tag, Name: tag, Body: body, Draft: draft, Prerelease: prerelease}
	var r Release
	endpoint := fmt.Sprintf("repos/%s/%s/releases", repo.Owner, repo.Name)
	b, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	if err := c.Post(endpoint, bytes.NewReader(b), &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func UpdateRelease(ctx context.Context, id int64, body string) (*Release, error) {
	_ = ctx
	c, repo, err := clientForRepo()
	if err != nil {
		return nil, err
	}
	req := UpdateReleaseRequest{Body: body}
	var r Release
	endpoint := fmt.Sprintf("repos/%s/%s/releases/%d", repo.Owner, repo.Name, id)
	b, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	if err := c.Patch(endpoint, bytes.NewReader(b), &r); err != nil {
		return nil, err
	}
	return &r, nil
}
