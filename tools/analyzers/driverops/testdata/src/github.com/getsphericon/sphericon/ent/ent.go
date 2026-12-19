// Package ent is a stand-in of the generated ent package: the entity, its client and query, and the
// manifest of roles that says which methods start a read.
package ent

import "context"

type Predicate func()

type Broadcast struct{ WorkspaceID int64 }

func (*Broadcast) QueryRecipients() *BroadcastQuery { return nil }

type BroadcastQuery struct{}

func (*BroadcastQuery) Where(...Predicate) *BroadcastQuery        { return nil }
func (*BroadcastQuery) Select(...string) *BroadcastQuery          { return nil }
func (*BroadcastQuery) Only(context.Context) (*Broadcast, error)  { return nil, nil }
func (*BroadcastQuery) All(context.Context) ([]*Broadcast, error) { return nil, nil }

type BroadcastClient struct{}

func (*BroadcastClient) Query() *BroadcastQuery                         { return nil }
func (*BroadcastClient) Get(context.Context, int64) (*Broadcast, error) { return nil, nil }
func (*BroadcastClient) UpdateOneID(int64) *BroadcastUpdate             { return nil }

type BroadcastUpdate struct{}

type Client struct{ Broadcast *BroadcastClient }

const (
	RoleRead  = "read"
	RoleStart = "start"
	RoleStep  = "step"
	RoleNone  = "none"

	TypeEntity = "entity"
	TypeClient = "client"
	TypeQuery  = "query"
	TypeOther  = "other"

	TypeOf_Broadcast         = TypeEntity
	EntityOf_Broadcast       = "Broadcast"
	TypeOf_BroadcastQuery    = TypeQuery
	EntityOf_BroadcastQuery  = "Broadcast"
	TypeOf_BroadcastClient   = TypeClient
	EntityOf_BroadcastClient = "Broadcast"
	TypeOf_BroadcastUpdate   = TypeOther
	EntityOf_BroadcastUpdate = "Broadcast"
	TypeOf_Client            = TypeOther
	EntityOf_Client          = ""

	RoleOf_Broadcast_QueryRecipients   = RoleRead
	RoleOf_BroadcastQuery_Where        = RoleStep
	RoleOf_BroadcastQuery_Select       = RoleStep
	RoleOf_BroadcastQuery_Only         = RoleStep
	RoleOf_BroadcastQuery_All          = RoleStep
	RoleOf_BroadcastClient_Query       = RoleRead
	RoleOf_BroadcastClient_Get         = RoleRead
	RoleOf_BroadcastClient_UpdateOneID = RoleStart
)
