package automations

import "github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"

type Automation struct{}

type versioned struct{}

func (versioned) Publish(a *Automation) int    { return 1 }
func (versioned) Activate(a *Automation) error { return nil }

// Life passes the Automation's part of a listed interface.
func Life() *versioneddefinition.Lifecycle[*Automation, int] {
	return versioneddefinition.NewActivating[*Automation, int](versioned{})
}
