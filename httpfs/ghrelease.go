package httpfs


import (
	"fmt"
	"context"
	"errors"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
	"log"

	// "github.com/envsh/fedind/envcfg"
	"github.com/google/go-github/v69/github"
)

var currgh_userrepo = "envsh/fedind"
var currgh_relname = "cloudappfs"
var currgh_token = ""

func GhsetCurr(userrepo, relname string) (string, string) {
	s0, s1 := currgh_userrepo, currgh_relname
	currgh_userrepo = userrepo
	currgh_relname = relname
	return s0, s1
}
func GhsetToken(token string) string {
	s0 := currgh_token
	currgh_token = token
	return s0
}

func GhgetBytes(filename string) ([]byte, error) {
	return GhgetBytesFull(currgh_userrepo, currgh_relname, filename)
}
func GhgetBytesFull(userrepo, relname string, filename string) ([]byte, error) {
	owner, repo, err := parseUserRepo(userrepo)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()

	data, err := ghgetBytesWithClient(ctx, owner, repo, relname, filename, "")
	if err == nil {
		return data, nil
	}

	if shouldRetryWithToken(err) || isNotFoundError(err) {
		log.Println("need retry", currgh_token != "",  err)
		if currgh_token != "" {
			return ghgetBytesWithClient(ctx, owner, repo, relname, filename, currgh_token)
		}
		return nil, errors.New("github token required")
	}

	if isNotFoundError(err) && currgh_token == "" {
		return nil, errors.New("maybe github token required")
	}
	log.Println(filename, relname, err)
	return nil, err
}
func ghgetBytesWithClient(ctx context.Context, owner, repo, relname, filename string, token string) ([]byte, error) {
	var client *github.Client
	var dbgcli = ghdebugClient()
	dbgcli = nil // disable debug
	if token != "" {
		client = github.NewClient(dbgcli).WithAuthToken(token)
	} else {
		client = github.NewClient(dbgcli)
	}

	release, err := findRelease(ctx, client, owner, repo, relname)
	if err != nil {
		return nil, err
	}

	asset, err := findAsset(ctx, client, owner, repo, release.GetID(), filename)
	if err != nil {
		return nil, err
	}

	rc, redirurl, err := client.Repositories.DownloadReleaseAsset(ctx, owner, repo, asset.GetID(), http.DefaultClient)
	if err != nil {
		return nil, err
	}
	if redirurl != "" {
		return nil, errors.New("redirect not supported, use followRedirectsClient")
	}
	defer rc.Close()

	return ioutil.ReadAll(rc)
}

func GhgetFile(filename string, savefile string) error {
	return GhgetFileFull(currgh_userrepo, currgh_relname, filename, savefile)
}
func GhgetFileFull(userrepo, relname string, filename, savefile string) error {
	data, err := GhgetBytesFull(userrepo, relname, filename)
	if err != nil {
		return err
	}
	return os.WriteFile(savefile, data, 0644)
}

func GhputBytes(filename string, data []byte) error {
	return GhputBytesFull(currgh_userrepo, currgh_relname, filename, data)
}
func GhputBytesFull(userrepo, relname string, filename string, data []byte) error {
	owner, repo, err := parseUserRepo(userrepo)
	if err != nil {
		return err
	}

	ghtoken := currgh_token
	if ghtoken == "" {
		return errors.New("github token not set, set env: githubtoken")
	}

	client := github.NewClient(nil).WithAuthToken(ghtoken)
	ctx := context.Background()

	release, err := findRelease(ctx, client, owner, repo, relname)
	if err != nil {
		return err
	}

	tmpfile, err := ioutil.TempFile("", "httpfs-ghrelease-*")
	if err != nil {
		return err
	}
	tmppath := tmpfile.Name()
	defer os.Remove(tmppath)

	if _, err := tmpfile.Write(data); err != nil {
		tmpfile.Close()
		return err
	}
	tmpfile.Close()

	f, err := os.Open(tmppath)
	if err != nil {
		return err
	}
	defer f.Close()

	opts := &github.UploadOptions{Name: filename}
	_, _, err = client.Repositories.UploadReleaseAsset(ctx, owner, repo, release.GetID(), opts, f)
	return err
}

func GhputFile(filename string, putfile string) error {
	return GhputFileFull(currgh_userrepo, currgh_relname, filename, putfile)
}
func GhputFileFull(userrepo, relname string, filename string, putfile string) error {
	owner, repo, err := parseUserRepo(userrepo)
	if err != nil {
		return err
	}

	ghtoken := currgh_token
	if ghtoken == "" {
		return errors.New("github token not set, set env: githubtoken")
	}

	client := github.NewClient(nil).WithAuthToken(ghtoken)
	ctx := context.Background()

	release, err := findRelease(ctx, client, owner, repo, relname)
	if err != nil {
		return err
	}

	f, err := os.Open(putfile)
	if err != nil {
		return err
	}
	defer f.Close()

	opts := &github.UploadOptions{Name: filename}
	_, _, err = client.Repositories.UploadReleaseAsset(ctx, owner, repo, release.GetID(), opts, f)
	return err
}

func parseUserRepo(userrepo string) (owner, repo string, err error) {
	parts := strings.Split(userrepo, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", errors.New("invalid userrepo format, expected owner/repo, got: " + userrepo)
	}
	return parts[0], parts[1], nil
}

func findRelease(ctx context.Context, client *github.Client, owner, repo, relname string) (*github.RepositoryRelease, error) {
	page := 1
	var matched *github.RepositoryRelease
	for {
		releases, resp, err := client.Repositories.ListReleases(ctx, owner, repo, &github.ListOptions{Page: page, PerPage: 100})
		if err != nil {
			return nil, err
		}
		for _, r := range releases {
			if r.GetName() == relname {
				if matched != nil {
					return nil, errors.New("multiple releases found with name: " + relname)
				}
				matched = r
			}
		}
		if resp.NextPage == 0 {
			break
		}
		page = resp.NextPage
	}
	if matched == nil {
		return nil, errors.New("release not found: " + relname)
	}
	return matched, nil
}

func findAsset(ctx context.Context, client *github.Client, owner, repo string, releaseID int64, filename string) (*github.ReleaseAsset, error) {
	page := 1
	var matched *github.ReleaseAsset
	for {
		assets, resp, err := client.Repositories.ListReleaseAssets(ctx, owner, repo, releaseID, &github.ListOptions{Page: page, PerPage: 100})
		if err != nil {
			return nil, err
		}
		for _, a := range assets {
			if a.GetName() == filename {
				if matched != nil {
					return nil, errors.New("multiple assets found with name: " + filename)
				}
				matched = a
			}
		}
		if resp.NextPage == 0 {
			break
		}
		page = resp.NextPage
	}
	if matched == nil {
		return nil, errors.New("asset not found: " + filename)
	}
	return matched, nil
}

func isNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	if rerr, ok := err.(*github.ErrorResponse); ok && rerr.Response != nil {
		return rerr.Response.StatusCode == http.StatusNotFound
	}
	return false
}

func shouldRetryWithToken(err error) bool {
	if err == nil {
		return false
	}

	if _, ok := err.(*github.RateLimitError); ok {
		return true
	}

	if _, ok := err.(*github.AbuseRateLimitError); ok {
		return true
	}

	if rerr, ok := err.(*github.ErrorResponse); ok && rerr.Response != nil {
		if rerr.Response.StatusCode == http.StatusUnauthorized {
			return true
		}
		if rerr.Response.StatusCode == http.StatusForbidden {
			msg := strings.ToLower(rerr.Message)
			if strings.Contains(msg, "rate limit") ||
				strings.Contains(msg, "resource not accessible") ||
				strings.Contains(msg, "bad credentials") ||
				strings.Contains(msg, "permission") {
				return true
			}
			return true
		}
	} else {
		log.Println(err)
	}

	return false
}

type debugTransport struct {
    Transport http.RoundTripper
}

func (d *debugTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    // Log Request
    fmt.Printf("Request: %s %s\n", req.Method, req.URL)

    resp, err := d.Transport.RoundTrip(req)
    if err != nil {
		log.Println(err)
        return nil, err
    }

    // Log Response Status
    fmt.Printf("Response: %s\n", resp.Status)
    return resp, nil
}

func ghdebugClient() *http.Client {
	// Setup the client
	tp := &debugTransport{Transport: http.DefaultTransport}
	httpClient := &http.Client{Transport: tp}
	return httpClient
}

func Ghdel(filename string) error {
	return GhdelFull(currgh_userrepo, currgh_relname, filename)
}
func GhdelFull(userrepo, relname string, filename string) error {
	owner, repo, err := parseUserRepo(userrepo)
	if err != nil {
		return err
	}

	ghtoken := currgh_token
	if ghtoken == "" {
		return errors.New("github token not set, set env: githubtoken")
	}

	client := github.NewClient(nil).WithAuthToken(ghtoken)
	ctx := context.Background()

	release, err := findRelease(ctx, client, owner, repo, relname)
	if err != nil {
		return err
	}

	asset, err := findAsset(ctx, client, owner, repo, release.GetID(), filename)
	if err != nil {
		return err
	}

	_, err = client.Repositories.DeleteReleaseAsset(ctx, owner, repo, asset.GetID())
	return err
}

func Ghrename(oldname, newname string) error {
	return GhrenameFull(currgh_userrepo, currgh_relname, oldname, newname)
}
func GhrenameFull(userrepo, relname string, oldname, newname string) error {
	owner, repo, err := parseUserRepo(userrepo)
	if err != nil {
		return err
	}

	ghtoken := currgh_token
	if ghtoken == "" {
		return errors.New("github token not set, set env: githubtoken")
	}

	client := github.NewClient(nil).WithAuthToken(ghtoken)
	ctx := context.Background()

	release, err := findRelease(ctx, client, owner, repo, relname)
	if err != nil {
		return err
	}

	asset, err := findAsset(ctx, client, owner, repo, release.GetID(), oldname)
	if err != nil {
		return err
	}

	updatedAsset := &github.ReleaseAsset{
		Name: github.String(newname),
	}
	_, _, err = client.Repositories.EditReleaseAsset(ctx, owner, repo, asset.GetID(), updatedAsset)
	return err
}
