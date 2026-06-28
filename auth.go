package xrpc

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"anhgelus.world/xrpc/atproto"
)

// RoundTripperFunc is an adapter that allows using functions as [http.RoundTripper] working like [http.HandlerFunc].
type RoundTripperFunc func(*http.Request) (*http.Response, error)

func (fn RoundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

// Auth describes how to authentificate a request.
//
// Can be safely used concurrently.
//
// See [NewJWTAuth] to use [JWTAuth] to authentificate requests.
type Auth interface {
	DID() *atproto.DID
	// AuthRoundTripper returns an [http.RoundTripper] authentificating the request.
	AuthRoundTripper(next http.RoundTripper) http.RoundTripper
	// IsInvalidAuth returns true if the [ErrResponse] indicates an invalid auth.
	IsInvalidAuth(err ErrResponse) bool
}

// JWTAuth contains [Auth] data using JWT tokens.
type JWTAuth struct {
	mu      sync.RWMutex
	access  string
	refresh string
	did     *atproto.DID
}

// NewJWTAuth creates a new [JWTAuth].
//
// You must call [JWTAuth.Refresh] before using it.
func NewJWTAuth(did *atproto.DID) *JWTAuth {
	return &JWTAuth{did: did}
}

func (a *JWTAuth) AccessToken() string {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return a.access
}

func (a *JWTAuth) RefreshToken() string {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return a.refresh
}

func (a *JWTAuth) DID() *atproto.DID {
	return a.did
}

func (a *JWTAuth) AuthRoundTripper(next http.RoundTripper) http.RoundTripper {
	if next == nil {
		next = http.DefaultTransport
	}
	return RoundTripperFunc(func(r *http.Request) (*http.Response, error) {
		a.mu.RLock()
		defer a.mu.RUnlock()

		r.Header.Set("Authorization", "Bearer "+a.access)
		return next.RoundTrip(r)
	})
}

// Refresh the [JWTAuth] with provided tokens.
func (a *JWTAuth) Refresh(access, refresh string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.access = access
	a.refresh = refresh
}

// AuthRequestRefresh returns an [Auth] using refresh token instead of access token.
func (a *JWTAuth) AuthRequestRefresh() Auth {
	return &JWTAuth{access: a.refresh}
}

var InvalidJWTAuth = ErrStandard("ExpiredToken")

func (a *JWTAuth) IsInvalidAuth(err ErrResponse) bool {
	if err.StatusCode != http.StatusBadRequest {
		return false
	}
	if r, ok := errors.AsType[ErrStandardResponse](err); ok {
		return errors.Is(r, InvalidJWTAuth)
	}
	return false
}

// AuthClient is a [Client] used if an endpoint requires authentification.
type AuthClient struct {
	Client
	server string
	auth   Auth
}

// NewAuthClient creates a new [AuthClient].
//
// Prefer using [server.CreateSession].
//
// See [NewAuthClientFetchServer] if you don't have the server linked with the [Auth].
func NewAuthClient(base Client, auth Auth, server string) *AuthClient {
	base.SetTransport(auth.AuthRoundTripper)
	return &AuthClient{base, server, auth}
}

// NewAuthClientFetchServer creates a new [AuthClient] and fetch the server linked with the [Auth].
//
// Prefer using [server.CreateSession].
//
// See [NewAuthClient] if you already have a server.
func NewAuthClientFetchServer(ctx context.Context, base Client, auth Auth) (*AuthClient, error) {
	doc, err := base.Directory().ResolveDID(ctx, auth.DID())
	if err != nil {
		return nil, err
	}
	pds, ok := doc.PDS()
	if !ok {
		return nil, atproto.ErrCannotFindPDS
	}
	return NewAuthClient(base, auth, pds), err
}

func (c *AuthClient) NewRequest() RequestBuilder {
	return c.Client.NewRequest().Server(c.server).SetDID(c.auth.DID())
}

func (c *AuthClient) Auth() Auth {
	return c.auth
}

func (c *AuthClient) Query(ctx context.Context, rb RequestBuilder) ([]byte, bool, error) {
	b, cbor, err := c.Client.Query(ctx, rb)
	if e := c.onError(err); e != nil {
		return nil, cbor, e
	}
	return b, cbor, err
}

func (c *AuthClient) Procedure(ctx context.Context, rb RequestBuilder, body BodyRequestConverter) ([]byte, bool, error) {
	b, cbor, err := c.Client.Procedure(ctx, rb, body)
	if e := c.onError(err); e != nil {
		return nil, cbor, e
	}
	return b, cbor, err
}

func (c *AuthClient) onError(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := errors.AsType[ErrResponse](err); ok && c.auth.IsInvalidAuth(e) {
		return ErrInvalidAuth{e}
	}
	return nil
}
