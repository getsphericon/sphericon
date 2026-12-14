package rules

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// hostsOf is what Publish of version approves of hosts (ADR 0132), as its review lists them: the
// host of every http Action URL it calls that live, the live version (nil before the first
// Publish), does not. A Rule sends no message. An Action's URL is opened here and only its host
// leaves.
func (m *Module) hostsOf(live, version *ent.RuleVersion) ([]contenthosts.Host, error) {
	if version == nil {
		return nil, nil
	}
	calls, err := m.callsOf(version)
	if err != nil {
		return nil, err
	}
	called, err := m.callsOf(live)
	if err != nil {
		return nil, err
	}
	return contenthosts.List(contenthosts.Called(calls, called)), nil
}

// callsOf is the URL of every http Action of version, opened; none for a nil version.
func (m *Module) callsOf(version *ent.RuleVersion) ([]string, error) {
	if version == nil {
		return nil, nil
	}
	var urls []string
	for i := range version.Actions {
		if version.Actions[i].Type != ruleaction.HTTP {
			continue
		}
		opened, err := m.OpenHTTP(version.Actions[i])
		if err != nil {
			return nil, err
		}
		urls = append(urls, opened.URL)
	}
	return urls, nil
}
