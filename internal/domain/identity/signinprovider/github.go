package signinprovider

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	gh "github.com/google/go-github/v89/github"
	"golang.org/x/sync/errgroup"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// githubAPI is where GitHub's account and emails are read.
const githubAPI = "https://api.github.com"

// github is GitHub's sign-in: plain OAuth2, so there is no id_token and the access token is
// used to read the account (its numeric id is the subject) and its emails.
func github() Entry {
	return Entry{
		Name:        "github",
		Credentials: func(p config.SigninProviders) config.SigninCredentials { return p.GitHub },
		DisplayName: "GitHub",
		Scopes:      []string{"read:user", "user:email"},
		Endpoints: Endpoints{
			AuthURL:  "https://github.com/login/oauth/authorize",
			TokenURL: "https://github.com/login/oauth/access_token",
			APIURL:   githubAPI,
		},
		Profile: githubProfile,
		Trust:   githubTrust,
	}
}

// githubProfile reads the account and its primary email. The email is the address GitHub
// marks primary, and it counts as proven only when GitHub also marks it verified: the
// account's public profile email proves nothing.
func githubProfile(ctx context.Context, x Exchange) (Profile, error) {
	base := strings.TrimSuffix(x.APIURL, "/") + "/"
	client, err := gh.NewClient(gh.WithHTTPClient(x.HTTP), gh.WithURLs(&base, nil), gh.WithUserAgent("sphericon"))
	if err != nil {
		return Profile{}, fmt.Errorf("github client: %w", err)
	}
	var account *gh.User
	var primary *gh.UserEmail
	// The two reads are independent: one GitHub round trip instead of two.
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) {
		account, _, err = client.Users.Get(gctx, "")
		if err != nil {
			return fmt.Errorf("github user: %w", err)
		}
		return nil
	})
	g.Go(func() error {
		// GitHub pages the list and promises no order, so the primary address may be on any page.
		for e, err := range client.Users.ListEmailsIter(gctx, &gh.ListOptions{PerPage: 100}) {
			if err != nil {
				return fmt.Errorf("github emails: %w", err)
			}
			if e.GetPrimary() {
				primary = e
				return nil
			}
		}
		return nil
	})
	if err := g.Wait(); err != nil {
		return Profile{}, err
	}
	id := account.GetID()
	if id == 0 {
		return Profile{}, errors.New("github account: no id")
	}
	p := Profile{Subject: strconv.FormatInt(id, 10), Name: strings.TrimSpace(account.GetName())}
	if p.Name == "" {
		p.Name = account.GetLogin()
	}
	if primary != nil {
		p.Email = profileEmail(primary.GetEmail())
		p.EmailVerified = primary.GetVerified()
	}
	return p, nil
}

// githubTrust accepts the primary email when GitHub verified it, whatever its domain: GitHub
// verifies every address it lists by mail. That was once: GitHub runs no mailbox, so the entry
// does not set ProvesMailbox.
func githubTrust(p Profile) signinreason.Reason {
	if p.Email == "" || !p.EmailVerified {
		return signinreason.EmailUnverified
	}
	return ""
}
