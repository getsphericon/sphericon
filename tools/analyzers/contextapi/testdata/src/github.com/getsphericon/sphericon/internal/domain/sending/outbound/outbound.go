package outbound

import "github.com/getsphericon/sphericon/ent"

// Send takes a Broadcast row, which orchestration owns, above sending.
func Send(b *ent.Broadcast) error { return nil } // want `rule 5: outbound\.Send names ent\.Broadcast, an entity of orchestration, a context above sending`

// Result returns one.
func Result() (*ent.Broadcast, error) { return nil, nil } // want `rule 5: outbound\.Result names ent\.Broadcast`

type Module struct{}

// Method of an exported type.
func (*Module) Run(rows []*ent.Broadcast) {} // want `rule 5: outbound\.Module\.Run names ent\.Broadcast`

func (*Module) Query() *ent.BroadcastQuery { return nil } // want `rule 5: outbound\.Module\.Query names ent\.Broadcast`

// Request holds one in an exported field, a map and an embedded type.
type Request struct {
	Row            *ent.Broadcast            // want `rule 5: outbound\.Request\.Row names ent\.Broadcast`
	ByKey          map[string]*ent.Broadcast // want `rule 5: outbound\.Request\.ByKey names ent\.Broadcast`
	*ent.Broadcast                           // want `rule 5: outbound\.Request\.Broadcast names ent\.Broadcast`
	// Fine: a lower context's entity, the tenant root and a type of no entity.
	Tag       *ent.Tag
	Workspace *ent.Workspace
	Scope     *ent.Scoped
	Other     *ent.Unrelated
	hidden    *ent.Broadcast
}

// Reader is an interface of the API.
type Reader interface {
	Load() *ent.Broadcast // want `rule 5: outbound\.Reader\.Load names ent\.Broadcast`
}

// Alias names it.
type Alias = *ent.Broadcast // want `rule 5: outbound\.Alias names ent\.Broadcast`

// Rows is a defined slice of them.
type Rows []*ent.Broadcast // want `rule 5: outbound\.Rows names ent\.Broadcast`

// Hook is a function type taking one.
type Hook func(*ent.Broadcast) // want `rule 5: outbound\.Hook names ent\.Broadcast`

// Current is an exported variable of one.
var Current *ent.Broadcast // want `rule 5: outbound\.Current names ent\.Broadcast`

// Allowed: a lower context's entity, the tenant root and a scope.
func ForTag(t *ent.Tag, w *ent.Workspace, s *ent.Scoped) *ent.Tag { return t }

// unexported functions and types are no API.
func inside(b *ent.Broadcast) {}

type private struct{ Row *ent.Broadcast }

func (*private) Run(b *ent.Broadcast) {}

func (*Module) inner(b *ent.Broadcast) {}

var _ = hidden{}

type hidden struct{}
