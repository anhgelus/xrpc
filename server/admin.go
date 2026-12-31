package server

import (
	"context"
	"net/http"

	"anhgelus.world/xrpc"
	"anhgelus.world/xrpc/atproto"
)

// AdminAuth is a basic [xrpc.Auth].
// It is used when an endpoint requires admin privileges.
// It must not be used with endpoint that requires to be linked with an account: [AdminAuth.DID] always panics.
//
// NOTE: [AdminAuth] could be moved into a future admin package.
type AdminAuth struct {
	password string
}

// NewAdminAuth creates a new [AdminAuth].
func NewAdminAuth(password string) *AdminAuth {
	return &AdminAuth{password}
}

func (a *AdminAuth) DID() *atproto.NSID {
	panic("cannot get DID from an admin auth")
}

func (a *AdminAuth) AuthRequest(req *http.Request) {
	req.SetBasicAuth("admin", a.password)
}

func (a *AdminAuth) IsInvalidAuth(err xrpc.ErrResponse) bool {
	return err.StatusCode == http.StatusUnauthorized
}

// CreateInviteCode with a number of use counts for an account.
// Requires [AdminAuth].
//
// forAccount can be nil if anyone can use it.
func CreateInviteCode(ctx context.Context, client xrpc.Client, useCount uint, forAccount *atproto.DID) (string, error) {
	req := client.NewRequest().Endpoint(collection.Name("createInviteCode").MustBuild())
	v := struct {
		UseCount   uint         `json:"useCount"`
		ForAccount *atproto.DID `json:"forAccount,omitempty"`
	}{useCount, forAccount}
	b, useCbor, err := client.Procedure(ctx, req, xrpc.AsEncodeBodyRequest(v))
	if err != nil {
		return "", err
	}
	var out struct {
		Code string `json:"code"`
	}
	return out.Code, xrpc.Unmarshal(b, useCbor, &out)
}
