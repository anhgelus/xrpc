package atproto

import (
	"fmt"
	"net/url"
	"strings"

	"anhgelus.world/xrpc/internal"
)

// Permission represents a specific ATProto permission used in OAuth.
type Permission interface {
	Name() string
	Permission() string
}

// StringOfPermission creates a valid string representing the [Permission].
// Prefer using [Permission.Permission].
func StringOfPermission(name string, pos string, others map[string][]string) string {
	var sb strings.Builder
	sb.Grow(len(pos) + len(others) + len(name))
	sb.WriteString(name)
	if len(pos) != 0 {
		sb.WriteRune(':')
		sb.WriteString(pos)
	}
	if len(others) != 0 {
		sb.WriteString("?")
	}
	for k, vs := range others {
		for _, v := range vs {
			sb.WriteString(url.QueryEscape(k))
			sb.WriteRune('=')
			sb.WriteString(v)
		}
	}
	return sb.String()
}

// RepoAction is used in [RepoPermission].
type RepoAction string

// Known [RepoAction].
const (
	CreateRepoAction RepoAction = "create"
	UpdateRepoAction RepoAction = "update"
	DeleteRepoAction RepoAction = "delete"
)

// RepoPermission gives write access to records in the account's public repository.
type RepoPermission struct {
	// Collections are the specific record types.
	Collections []*NSID
	// Actions are the [RepoAction] available.
	Actions []RepoAction
}

func (RepoPermission) Name() string {
	return "repo"
}

func (p RepoPermission) Permission() string {
	others := map[string][]string{}
	if len(p.Actions) != 0 {
		others["actions"] = internal.MapAsString(p.Actions)
	}
	pos := p.Collections[0].String()
	if len(p.Collections) > 1 {
		others["collection"] = internal.MapToString(p.Collections)
		pos = ""
	}
	return StringOfPermission(p.Name(), pos, others)
}

// RpcPermission gives the ability to make authenticated API requests to remote services.
type RpcPermission struct {
	// Lxm (Lexicon Method) is the method endpoints available.
	Lxm []*NSID
	// Aud is the identity of the remote service.
	// Must be a [DID] followed by a type fragment.
	Aud string
	// If InheritAud, [RpcPermission.Aud] will be inherited from the include.
	InheritAud *bool
}

func (RpcPermission) Name() string { return "rpc" }

func (p RpcPermission) Permission() string {
	if p.InheritAud != nil && *p.InheritAud && len(p.Aud) != 0 {
		panic("invalid permission: cannot have inheritAud and aud")
	}
	if (p.InheritAud == nil || !*p.InheritAud) && len(p.Aud) == 0 {
		panic("invalid permission: must have set aud when inheritAud is not or unset")
	}
	others := make(map[string][]string, 2)
	if len(p.Aud) != 0 {
		others["aud"] = []string{p.Aud}
	}
	if p.InheritAud != nil {
		others["inheritAud"] = []string{fmt.Sprint(*p.InheritAud)}
	}
	pos := p.Lxm[0].String()
	if len(p.Lxm) > 1 {
		pos = ""
		others["lxm"] = internal.MapToString(p.Lxm)
	}
	return StringOfPermission(p.Name(), pos, others)
}

// BlobPermission gives the ability to upload media files (blobs) to PDS.
//
// Permissions of this type cannot be included in permission sets, and must be requested directly by client apps.
type BlobPermission struct {
	// Accept is the list of MIME types given.
	Accept []string
}

func (BlobPermission) Name() string {
	return "blob"
}

func (p BlobPermission) Permission() string {
	if len(p.Accept) == 1 {
		return StringOfPermission(p.Name(), p.Accept[0], map[string][]string{})
	}
	return StringOfPermission(p.Name(), "", map[string][]string{
		"accept": p.Accept,
	})
}

// AccountAttribute is used in [AccountPermission].
type AccountAttribute string

// Known [AccountAttribute].
const (
	EmailAccountAttribute AccountAttribute = "email"
	RepoAccountAttribute  AccountAttribute = "repo"
)

// AccountAction is used in [AccountPermission].
type AccountAction string

// Known [AccountAction].
const (
	ReadAccountAction   AccountAction = "read"
	ManageAccountAction AccountAction = "manage"
)

// AccountPermission gives the ability to control hosting details.
type AccountPermission struct {
	Attribute AccountAttribute
	Action    *AccountAction
}

func (AccountPermission) Name() string {
	return "account"
}

func (p AccountPermission) Permission() string {
	others := make(map[string][]string, 1)
	if p.Action != nil {
		others["action"] = []string{string(*p.Action)}
	}
	return StringOfPermission(p.Name(), string(p.Attribute), others)
}

// IdentityAttribute is used in [IdentityPermission]
type IdentityAttribute string

// Known [IdentityAttribute].
const (
	HandleIdentityAttribute   IdentityAttribute = "handle"
	WildcardIdentityAttribute IdentityAttribute = "*"
)

// IdentityPermission gives the ability to control the ATProto identity.
//
// Permissions of this type cannot be included in permission sets, and must be requested directly by client apps.
type IdentityPermission struct {
	Attribute IdentityAttribute
}

func (IdentityPermission) Name() string {
	return "identity"
}

func (p IdentityPermission) Permission() string {
	return StringOfPermission(p.Name(), string(p.Attribute), map[string][]string{})
}

// IncludePermission from a permission set.
type IncludePermission struct {
	// PermissionSet to include.
	PermissionSet *NSID
	// See [RpcPermission.Aud] for more information.
	Aud *string
}

func (IncludePermission) Name() string {
	return "include"
}

func (p IncludePermission) Permission() string {
	others := make(map[string][]string, 1)
	if p.Aud != nil {
		others["aud"] = []string{*p.Aud}
	}
	return StringOfPermission(p.Name(), p.PermissionSet.String(), others)
}
