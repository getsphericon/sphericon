package ent

// The vocabulary of the manifest of roles.
const (
	RoleRead  = "read"
	RoleStart = "start"
	RoleStep  = "step"
	RoleNone  = "none"
)

const (
	TypeEntity         = "entity"
	TypeClient         = "client"
	TypeQuery          = "query"
	TypeCreate         = "create"
	TypeUpdate         = "update"
	TypeDelete         = "delete"
	TypeUpsert         = "upsert"
	TypeWrapper        = "wrapper"
	TypeScopedCreate   = "scoped create"
	TypeScopedUpdate   = "scoped update"
	TypeScopedDelete   = "scoped delete"
	TypeScopedUpsert   = "scoped upsert"
	TypeVersionedStore = "versioned_store"
	TypeOther          = "other"
)

// The types ent generates and the reads and writes their methods start.
const (
	TypeOf_Client         = TypeOther
	EntityOf_Client       = ""
	TypeOf_Tx             = TypeOther
	EntityOf_Tx           = ""
	TypeOf_Unscoped       = TypeOther
	EntityOf_Unscoped     = ""
	TypeOf_Kind           = TypeOther
	EntityOf_Kind         = ""
	TypeOf_SchemaKind     = TypeOther
	EntityOf_SchemaKind   = ""
	TypeOf_PersonClient   = TypeOther
	EntityOf_PersonClient = ""
	TypeOf_WidgetClient   = TypeOther
	EntityOf_WidgetClient = ""

	TypeOf_Workspace   = TypeEntity
	EntityOf_Workspace = "Workspace"

	TypeOf_Tag                         = TypeEntity
	EntityOf_Tag                       = "Tag"
	RoleOf_Tag_QueryContacts           = RoleRead
	TypeOf_TagCreate                   = TypeCreate
	EntityOf_TagCreate                 = "Tag"
	RoleOf_TagCreate_OnConflict        = RoleStart
	RoleOf_TagCreate_OnConflictColumns = RoleStart
	TypeOf_TagUpdate                   = TypeUpdate
	EntityOf_TagUpdate                 = "Tag"
	TypeOf_TagDeleteOne                = TypeDelete
	EntityOf_TagDeleteOne              = "Tag"
	TypeOf_TagQuery                    = TypeQuery
	EntityOf_TagQuery                  = "Tag"
	TypeOf_TagClient                   = TypeClient
	EntityOf_TagClient                 = "Tag"
	RoleOf_TagClient_Create            = RoleStart
	RoleOf_TagClient_UpdateOneID       = RoleStart
	RoleOf_TagClient_DeleteOneID       = RoleStart
	RoleOf_TagClient_Query             = RoleRead

	TypeOf_Contact      = TypeEntity
	EntityOf_Contact    = "Contact"
	TypeOf_Segment      = TypeEntity
	EntityOf_Segment    = "Segment"
	TypeOf_Automation   = TypeEntity
	EntityOf_Automation = "Automation"

	TypeOf_Ghost              = TypeEntity
	EntityOf_Ghost            = "Ghost"
	TypeOf_GhostCreate        = TypeCreate
	EntityOf_GhostCreate      = "Ghost"
	TypeOf_GhostClient        = TypeClient
	EntityOf_GhostClient      = "Ghost"
	RoleOf_GhostClient_Create = RoleStart
)

const (
	TypeOf_AuditEntry                   = TypeEntity
	EntityOf_AuditEntry                 = "AuditEntry"
	TypeOf_AuditEntryScoped             = TypeWrapper
	EntityOf_AuditEntryScoped           = "AuditEntry"
	TypeOf_AuditEntryQuery              = TypeQuery
	EntityOf_AuditEntryQuery            = "AuditEntry"
	RoleOf_AuditEntryScopedDelete_Where = RoleStep
	TypeOf_AuditEntryScopedDelete       = TypeScopedDelete
	EntityOf_AuditEntryScopedDelete     = "AuditEntry"
	TypeOf_TagSelect                    = TypeQuery
	EntityOf_TagSelect                  = "Tag"
	TypeOf_TagGroupBy                   = TypeQuery
	EntityOf_TagGroupBy                 = "Tag"
	TypeOf_WorkspaceQuery               = TypeQuery
	EntityOf_WorkspaceQuery             = "Workspace"
	RoleOf_WorkspaceQuery_QueryTags     = RoleRead
	RoleOf_AuditEntryScoped_Query       = RoleRead
	RoleOf_AuditEntryScoped_Delete      = RoleStart
)
