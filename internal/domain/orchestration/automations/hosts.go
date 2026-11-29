package automations

import (
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/telegramrender"
)

// messageOf is a send Step's content as the host extraction of its Channel reads it, its merge tags
// unrendered: an email's body, an SMS's text, a Telegram message's text, image and buttons. false
// for a Step that sends no message. It decides by the Step's Channel, so a new Channel names its
// fields here.
func messageOf(st *automationstep.Step) (contenthosts.Message, bool) {
	channel, sends := st.Kind().Channel()
	if !sends {
		return contenthosts.Message{}, false
	}
	m := contenthosts.Message{Channel: channel}
	switch channel {
	case channels.Email:
		p, _ := st.Payload.(automationstep.Email)
		m.HTML = p.Body
	case channels.SMS:
		p, _ := st.Payload.(automationstep.SMS)
		m.Text = p.Text
	case channels.Telegram:
		p, _ := st.Payload.(automationstep.Telegram)
		m.Text, m.ImageURL = p.Text, p.ImageURL
		m.Buttons = lo.Map(p.Buttons, func(b telegramrender.Button, _ int) string { return b.URL })
	}
	return m, true
}

// hostsOf is what Publish of version approves of hosts (ADR 0132), as its review lists them: every
// host the messages of its send Steps reach, on every path, and the host of every HTTP step URL it
// calls that live, the live version (nil before the first Publish), does not. An HTTP step's URL is
// opened here and only its host leaves.
func (m *Module) hostsOf(live, version *ent.AutomationVersion) ([]contenthosts.Host, error) {
	if version == nil {
		return nil, nil
	}
	var refs []contenthosts.Ref
	for _, st := range automationstep.All(version.Steps) {
		if msg, ok := messageOf(st); ok {
			refs = append(refs, contenthosts.Of(msg)...)
		}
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
		opened, err := openHTTP(m.cipher, h)
		if err != nil {
			return nil, err
		}
		urls = append(urls, opened.URL)
	}
	return urls, nil
}
