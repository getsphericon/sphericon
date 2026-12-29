package commands

// The names of the flags and arguments the commands read back, each declared and looked up by
// its constant so a misspelt lookup fails to compile instead of reading a zero value.
const (
	flagWorkspaceID    = "workspace-id"
	flagConnectionName = "connection-name"
	flagProvider       = "provider"
	flagChannel        = "channel"
	flagSenderSetting  = "sender-setting"
	flagDefault        = "default"
	flagAllowRotation  = "allow-rotation"
	flagAllowPause     = "allow-pause"
	flagAllowDelete    = "allow-delete"

	flagBefore       = "before"
	flagCheck        = "check"
	flagConsumer     = "consumer"
	flagDryRun       = "dry-run"
	flagEmail        = "email"
	flagEventID      = "event-id"
	flagFrom         = "from"
	flagID           = "id"
	flagInstance     = "instance"
	flagJSON         = "json"
	flagLimit        = "limit"
	flagName         = "name"
	flagOrganization = "organization"
	flagReason       = "reason"
	flagRequire      = "require"
	flagRestart      = "restart"
	flagService      = "service"
	flagSince        = "since"
	flagStatus       = "status"
	flagVersion      = "version"
	flagWorkspace    = "workspace"
	flagYes          = "yes"
)
