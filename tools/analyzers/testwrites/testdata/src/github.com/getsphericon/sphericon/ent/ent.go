// Package ent stands in for the generated ent package, with the part of its manifest of roles
// (ent/template/roles.tmpl) that says which methods start a create or an update.
package ent

// The vocabulary of the manifest of roles.
const (
	RoleRead         = "read"
	RoleStart        = "start"
	RoleStep         = "step"
	TypeCreate       = "create"
	TypeScopedCreate = "scoped_create"
	TypeUpdate       = "update"
	TypeScopedUpdate = "scoped update"
	TypeDelete       = "delete"
	TypeScopedDelete = "scoped_delete"
	TypeEntity       = "entity"
	TypeQuery        = "query"
	TypeOther        = "other"
)

// What each type is and the role of each method.
const (
	TypeOf_TagCreate               = TypeCreate
	TypeOf_TagCreateBulk           = TypeCreate
	TypeOf_TagScopedCreate         = TypeScopedCreate
	TypeOf_TagQuery                = TypeQuery
	TypeOf_TagUpdate               = TypeUpdate
	TypeOf_TagUpdateOne            = TypeUpdate
	TypeOf_TagScopedUpdate         = TypeScopedUpdate
	TypeOf_TagDelete               = TypeDelete
	TypeOf_TagDeleteOne            = TypeDelete
	TypeOf_TagScopedDelete         = TypeScopedDelete
	TypeOf_Tag                     = TypeEntity
	RoleOf_TagUpdateOne_SetName    = RoleStep
	RoleOf_TagUpdateOne_ExecX      = RoleStep
	RoleOf_TagClient_Update        = RoleStart
	RoleOf_TagClient_UpdateOne     = RoleStart
	RoleOf_TagClient_UpdateOneID   = RoleStart
	RoleOf_TagClient_Delete        = RoleStart
	RoleOf_TagClient_DeleteOne     = RoleStart
	RoleOf_TagClient_DeleteOneID   = RoleStart
	RoleOf_TagScoped_Delete        = RoleStart
	RoleOf_TagScoped_Update        = RoleStart
	RoleOf_Tag_Update              = RoleStart
	RoleOf_TagCreate_SetName       = RoleStep
	RoleOf_TagCreate_SaveX         = RoleStep
	RoleOf_TagScopedCreate_SetName = RoleStep
	RoleOf_TagScopedCreate_SaveX   = RoleStep
	RoleOf_TagClient_Create        = RoleStart
	RoleOf_TagClient_CreateBulk    = RoleStart
	RoleOf_TagClient_MapCreateBulk = RoleStart
	RoleOf_TagClient_Query         = RoleRead
	RoleOf_TagScoped_Create        = RoleStart
	TypeOf_TagStore                = TypeOther
	RoleOf_TagStore_Swap           = RoleStep
	RoleOf_TagStore_Load           = RoleRead
)

// TagStore stands in for ent.VersionedStore: an interface whose Step carries on a write.
type TagStore interface {
	Swap() bool
	Load() int
}

type TagCreate struct{}

func (*TagCreate) SetName(string) *TagCreate { return nil }
func (*TagCreate) SaveX() int                { return 0 }

type TagCreateBulk struct{}

type TagScopedCreate struct{}

func (*TagScopedCreate) SetName(string) *TagScopedCreate { return nil }
func (*TagScopedCreate) SaveX() int                      { return 0 }

type TagQuery struct{}

type TagUpdate struct{}

type TagUpdateOne struct{}

func (*TagUpdateOne) SetName(string) *TagUpdateOne { return nil }
func (*TagUpdateOne) ExecX()                       {}

type TagScopedUpdate struct{}

type TagDelete struct{}

type TagDeleteOne struct{}

type TagScopedDelete struct{}

type Tag struct{}

func (*Tag) Update() *TagUpdateOne { return nil }

type TagClient struct{}

func (*TagClient) Update() *TagUpdate { return nil }

func (*TagClient) UpdateOne(*Tag) *TagUpdateOne { return nil }

func (*TagClient) UpdateOneID(int64) *TagUpdateOne { return nil }

func (*TagClient) Delete() *TagDelete { return nil }

func (*TagClient) DeleteOne(*Tag) *TagDeleteOne { return nil }

func (*TagClient) DeleteOneID(int64) *TagDeleteOne { return nil }

func (*TagClient) Create() *TagCreate { return nil }

func (*TagClient) CreateBulk(...*TagCreate) *TagCreateBulk { return nil }

func (*TagClient) MapCreateBulk(any, func(*TagCreate, int)) *TagCreateBulk { return nil }

func (*TagClient) Query() *TagQuery { return nil }

type TagScoped struct{}

func (*TagScoped) Create() *TagScopedCreate { return nil }

func (*TagScoped) Update() *TagScopedUpdate { return nil }

func (*TagScoped) Delete() *TagScopedDelete { return nil }

type Client struct{ Tag *TagClient }

type Scoped struct{}

func (*Scoped) Tag() *TagScoped { return nil }
