package automations

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// hostsOf is what Publish of version approves of hosts (ADR 0132), as its review lists them: every
// host the messages of its send Steps reach, on every path, and the host of every HTTP step URL it
// calls that live, the live version (nil before the first Publish), does not. An HTTP step's URL is
// opened here and only its host leaves.
func (m *Module) hostsOf(live, version *ent.AutomationVersion) ([]contenthosts.Host, error) {
	if version == nil {
		return nil, nil
	}
	var refs []contenthosts.Ref
	for _, st := range sendSteps(version) {
		content, err := st.Content()
		if err != nil {
			return nil, err
		}
		refs = append(refs, contenthosts.Of(content.Hosts())...)
	}
	calls, err := m.callsOf(version)
	if err != nil {
		return nil, err
	}
	called, err := m.callsOf(live)
	if err != nil {
		return nil, err
	}
	refs = append(refs, contenthosts.Called(calls, called)...)
	return contenthosts.List(refs), nil
}

// callsOf is the URL of every HTTP step of version, opened; none for a nil version.
func (m *Module) callsOf(version *ent.AutomationVersion) ([]string, error) {
	if version == nil {
		return nil, nil
	}
	var urls []string
	for _, st := range automationstep.All(version.Steps) {
		h, ok := st.Payload.(automationstep.HTTP)
		if !ok {
			continue
		}
		opened, err := httpcall.Open(m.cipher, h.Call)
		if err != nil {
			return nil, err
		}
		urls = append(urls, opened.URL)
	}
	return urls, nil
}
