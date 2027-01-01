package oauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"

	"golang.org/x/oauth2"
)

type Auth struct{}

const (
	SourceTag = "pinecone_cli"
	// AgentSourceTag marks logins started in JSON mode (--json or non-TTY stdout).
	AgentSourceTag = "pinecone_cli_agent"
)

func (a *Auth) GetAuthURL(ctx context.Context, csrfState, codeChallenge, sourceTag string, orgId, ssoConnection *string) (string, error) {
	conf, err := newOauth2Config()
	if err != nil {
		return "", err
	}

	audience, err := getAudience()
	if err != nil {
		return "", err
	}

	opts := []oauth2.AuthCodeOption{}
	opts = append(opts,
		oauth2.SetAuthURLParam("audience", audience),
		oauth2.SetAuthURLParam("code_challenge", codeChallenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("sourceTag", sourceTag),
	)
	if orgId != nil && *orgId != "" {
		opts = append(opts, oauth2.SetAuthURLParam("orgId", *orgId))
	}
	if ssoConnection != nil && *ssoConnection != "" {
		opts = append(opts, oauth2.SetAuthURLParam("connection", *ssoConnection))
	}

	return conf.AuthCodeURL(csrfState, opts...), nil
}

func (a *Auth) ExchangeAuthCode(ctx context.Context, codeVerifier, authCode string) (*oauth2.Token, error) {
	conf, err := newOauth2Config()
	if err != nil {
		return nil, err
	}

	opts := []oauth2.AuthCodeOption{}
	opts = append(opts, oauth2.SetAuthURLParam("code_verifier", codeVerifier))

	token, err := conf.Exchange(ctx, authCode, opts...)
	if err != nil {
		return nil, err
	}
	LogTokenClaims(token, "Obtained access token with auth code")
	return token, nil
}

func (a *Auth) CreateNewVerifierAndChallenge() (verifier, challenge string, err error) {
	bytes := make([]byte, 32)
	if _, err = rand.Read(bytes); err != nil {
		return "", "", err
	}
	verifier = base64.RawURLEncoding.EncodeToString(bytes)
	hash := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(hash[:])
	return verifier, challenge, nil
}
