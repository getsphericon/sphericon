package app

import (
	"github.com/getsphericon/sphericon/ee/domain/insights/auditentries"
	"github.com/getsphericon/sphericon/ee/domain/insights/eeports"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/infra/releasehost"
)

type Holder struct {
	Users  passkeys.Users
	Brands emailtemplates.Brands
}

type Pair struct {
	A passkeys.Users
	B int
}

func usersModule() *users.Module { return &users.Module{} }

func pair() (*users.Module, int) { return &users.Module{}, 1 }

func takeTwo(u passkeys.Users, n int) {}

func takeMany(us ...passkeys.Users) {}

// Every conversion site of a core type to a core port of another module.
func Build() {
	u := usersModule()
	_ = passkeys.New(u) // want `rule 5: users\.Module fills passkeys\.Users, a port of another module of the core; fix: .*move the code.*move a shared piece below both.*compose`
	takeTwo(pair())     // want `rule 5: users\.Module fills passkeys\.Users`
	takeMany(u, u)      // want `rule 5: users\.Module fills passkeys\.Users` `rule 5: users\.Module fills passkeys\.Users`
	takeMany([]passkeys.Users{}...)

	var p passkeys.Users
	p = u          // want `rule 5: users\.Module fills passkeys\.Users`
	p, n := pair() // want `rule 5: users\.Module fills passkeys\.Users`
	_, _ = p, n

	var q passkeys.Users = u // want `rule 5: users\.Module fills passkeys\.Users`
	_ = q

	_ = Holder{Users: u}                  // want `rule 5: users\.Module fills passkeys\.Users`
	_ = Pair{u, 1}                        // want `rule 5: users\.Module fills passkeys\.Users`
	_ = []passkeys.Users{u}               // want `rule 5: users\.Module fills passkeys\.Users`
	_ = map[string]passkeys.Users{"a": u} // want `rule 5: users\.Module fills passkeys\.Users`
	_ = passkeys.Users(u)                 // want `rule 5: users\.Module fills passkeys\.Users`

	_ = map[passkeys.Users]int{u: 1} // want `rule 5: users\.Module fills passkeys\.Users`
	ch := make(chan passkeys.Users, 1)
	ch <- u // want `rule 5: users\.Module fills passkeys\.Users`

	h := &Holder{}
	h.Users = u // want `rule 5: users\.Module fills passkeys\.Users`

	// An unlisted interface with two implementations still fails, each.
	_ = Holder{Brands: u}                   // want `rule 5: users\.Module fills emailtemplates\.Brands`
	_ = Holder{Brands: &brandkits.Module{}} // want `rule 5: brandkits\.Module fills emailtemplates\.Brands`

	// An Edition port filled by a core type fails.
	eeports.Use(u) // want `rule 5: users\.Module fills eeports\.Provers`

	// Allowed: an Edition type in a core port, an infrastructure filler, nil, an interface source,
	// a universe interface.
	_ = passkeys.New(&auditentries.Reader{})
	_ = instancestates.New(&releasehost.GitHub{})
	_ = passkeys.New(nil)
	_ = passkeys.New(p)
	var err error = users.Fail()
	_ = err
	var a any = u
	_ = a

	// A sealed interface is a sum type, not a port.
	passkeys.Record(secondfactors.Enrolled{})
}

func returned() passkeys.Users {
	return usersModule() // want `rule 5: users\.Module fills passkeys\.Users`
}

func returnedPair() (passkeys.Users, int) {
	return pair() // want `rule 5: users\.Module fills passkeys\.Users`
}

func literal() func() passkeys.Users {
	return func() passkeys.Users {
		return &users.Module{} // want `rule 5: users\.Module fills passkeys\.Users`
	}
}

var _ passkeys.Users = (*users.Module)(nil) // want `rule 5: users\.Module fills passkeys\.Users`
