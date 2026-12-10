package preset_test

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/preset"
)

// Loading all Presets runs the cases each carries, including the custom Presets in testdata.
func TestPresetsPassTheirOwnTests(t *testing.T) {
	custom, err := preset.Load(os.DirFS("testdata/custom"))
	require.NoError(t, err)

	names := custom.Names()
	require.Contains(t, names, "generic")
	require.Contains(t, names, "hostile")
	require.Contains(t, names, "ses")
}

func TestLoadStopsOnABrokenFile(t *testing.T) {
	valid := `
version: 1
name: ok
params: {type: object}
verify: {kind: standard_webhooks, secret: secret}
transform: "[]"
tests:
  - {name: unsigned, request: {body: "{}"}, expect: {refused: unauthentic}}
reports: []
`
	cases := map[string]struct {
		files map[string]string
		want  []string
	}{
		"a declared kind needs a test producing it": {
			files: map[string]string{"missing.yaml": strings.Replace(valid, "reports: []", "reports: [delivery]", 1)},
			want:  []string{"missing.yaml", "delivery"},
		},
		"not yaml": {
			files: map[string]string{"bad.yaml": "version: 1\nname: [\n"},
			want:  []string{"bad.yaml:"},
		},
		"a syntax error names its line": {
			files: map[string]string{"bad.yaml": "version: 1\nname: ok\n params: {}\n"},
			want:  []string{"bad.yaml:3"},
		},
		"schema violation names the line": {
			files: map[string]string{"bad.yaml": "version: 1\nname: ok\nparams: {type: object}\nverify:\n  kind: token\n  secret: s\n  header: Not A Header\ntransform: '[]'\ntests:\n  - {name: t, request: {body: '{}'}, expect: {refused: unauthentic}}\nreports: []\n"},
			want:  []string{"bad.yaml:7"},
		},
		"unknown version": {
			files: map[string]string{"bad.yaml": "version: 2\nname: ok\n"},
			want:  []string{"bad.yaml:"},
		},
		"transform that does not compile": {
			files: map[string]string{"bad.yaml": "version: 1\nname: ok\nparams: {type: object}\nverify: {kind: standard_webhooks, secret: s}\ntransform: '[.body |'\ntests:\n  - {name: t, request: {body: '{}'}, expect: {refused: unauthentic}}\nreports: []\n"},
			want:  []string{"bad.yaml:5", "transform"},
		},
		"a program that reads input": {
			files: map[string]string{"bad.yaml": strings.Replace(valid, `transform: "[]"`, `transform: "[input]"`, 1)},
			want:  []string{"bad.yaml:", "input"},
		},
		"a program that calls debug": {
			files: map[string]string{"bad.yaml": strings.Replace(valid, `transform: "[]"`, `transform: "[.body | debug]"`, 1)},
			want:  []string{"bad.yaml:", "debug"},
		},
		"a program that calls stderr": {
			files: map[string]string{"bad.yaml": strings.Replace(valid, `transform: "[]"`, `transform: "[.body | stderr]"`, 1)},
			want:  []string{"bad.yaml:", "stderr"},
		},
		"a program that reads the clock": {
			files: map[string]string{"bad.yaml": strings.Replace(valid, `transform: "[]"`, `transform: "[now | floor | {id: tostring}]"`, 1)},
			want:  []string{"bad.yaml:", "now"},
		},
		"params that are not a schema": {
			files: map[string]string{"bad.yaml": "version: 1\nname: ok\nparams: {type: 7}\nverify: {kind: standard_webhooks, secret: s}\ntransform: '[]'\ntests:\n  - {name: t, request: {body: '{}'}, expect: {refused: unauthentic}}\nreports: []\n"},
			want:  []string{"bad.yaml:3"},
		},
		"name of a built-in": {
			files: map[string]string{"mine.yaml": strings.Replace(valid, "name: ok", "name: generic", 1)},
			want:  []string{"mine.yaml"},
		},
		"name taken by another custom file": {
			files: map[string]string{"a.yaml": valid, "b.yaml": valid},
			want:  []string{"b.yaml", `"ok"`},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			fsys := fstest.MapFS{}
			for f, body := range c.files {
				fsys[f] = &fstest.MapFile{Data: []byte(body)}
			}
			_, err := preset.Load(fsys)
			require.Error(t, err)
			for _, w := range c.want {
				require.ErrorContains(t, err, w)
			}
		})
	}
}

func TestLoadRequiresTheActualNoticesToMatchReports(t *testing.T) {
	const sample = `version: 1
name: sample
reports: []
params: {type: object}
verify: {kind: token, secret: token, header: X-Token}
transform: '[{id: "1", kind: "delay", destination: "a@example.com"}]'
tests:
  - name: delayed
    params: {token: key}
    request: {headers: {X-Token: key}, body: '{}'}
    expect: {notices: [{id: '1', destination: a@example.com, kind: delay}]}
`
	for name, source := range map[string]string{
		"a passing test produces an undeclared delay":   sample,
		"a test claims a delivery but produces a delay": strings.NewReplacer("reports: []", "reports: [delivery]", "kind: delay}", "kind: delivery}").Replace(sample),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := preset.Load(fstest.MapFS{"sample.yaml": {Data: []byte(source)}})
			require.ErrorContains(t, err, "delay")
		})
	}
}

func TestSMSDeliveryAndEmailBounceDoNotEstablishEmailDeliveryReporting(t *testing.T) {
	const sample = `version: 1
name: mixed
reports: [bounce, delivery]
params: {type: object}
verify: {kind: token, secret: token, header: X-Token}
transform: '.body.notices'
tests:
  - name: one bounced email and one delivered text
    params: {token: key}
    request:
      headers: {X-Token: key}
      body: '{"notices":[{"id":"b","destination":"a@example.com","kind":"bounce"},{"id":"s","channel":"sms","destination":"+12025550123","kind":"delivery"}]}'
    expect:
      notices:
        - {id: b, destination: a@example.com, kind: bounce}
        - {id: s, channel: sms, destination: '+12025550123', kind: delivery}
`
	registry, err := preset.Load(fstest.MapFS{"mixed.yaml": {Data: []byte(sample)}})
	require.NoError(t, err)
	p, ok := registry.Get("mixed")
	require.True(t, ok)
	require.True(t, p.Reports(preset.Delivery))
	mixed := p.Reporting(nil)
	require.False(t, mixed.Deliveries)
}

// declared is a Preset whose `reports` names a param, with its params schema and its tests filled
// by the cases of a test.
const declared = `version: 1
name: declared
reports: {param: sends}
params:
  type: object
  properties:
    sends: %s
verify: {kind: token, secret: token, header: X-Token}
transform: '.body.notices'
tests:
  - name: a bounce and a complaint
    params: {token: key}
    request:
      headers: {X-Token: key}
      body: '{"notices":[{"id":"b","destination":"a@example.com","kind":"bounce"},{"id":"c","destination":"a@example.com","kind":"complaint"}]}'
    expect:
      notices:
        - {id: b, destination: a@example.com, kind: bounce}
        - {id: c, destination: a@example.com, kind: complaint}
`

const complaintsAndDeliveries = `{type: array, uniqueItems: true, items: {enum: [complaint, delivery]}}`

func TestLoadReadsWhatASourceDeclaresFromAParamOfThePreset(t *testing.T) {
	source := fmt.Sprintf(declared, `{type: array, uniqueItems: true, items: {enum: [complaint]}}`)
	registry, err := preset.Load(fstest.MapFS{"declared.yaml": {Data: []byte(source)}})
	require.NoError(t, err)
	p, ok := registry.Get("declared")
	require.True(t, ok)

	complaintsOnly := p.Reporting(preset.Params{"sends": []any{"complaint"}})
	declaredNone := p.Reporting(preset.Params{"sends": []any{}})
	byDefault := p.Reporting(preset.Params{})
	require.Equal(t, preset.Reporting{Complaints: true}, complaintsOnly)
	require.Equal(t, preset.Reporting{}, declaredNone)
	require.Equal(t, preset.Reporting{}, byDefault, "nothing is declared by default")
}

func TestLoadRefusesAReportsParamThatIsNotAListOfComplaintsAndDeliveries(t *testing.T) {
	for name, tc := range map[string]struct {
		source string
		want   string
	}{
		"a param the Preset does not have": {strings.Replace(fmt.Sprintf(declared, complaintsAndDeliveries), "{param: sends}", "{param: sent}", 1), "sent"},
		"a param that is not a list":       {fmt.Sprintf(declared, `{type: string}`), "sends"},
		"a list of other things":           {fmt.Sprintf(declared, `{type: array, items: {enum: [complaint, bounce]}}`), "sends"},
		"a list of anything":               {fmt.Sprintf(declared, `{type: array}`), "sends"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := preset.Load(fstest.MapFS{"declared.yaml": {Data: []byte(tc.source)}})
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestLoadRequiresTestsForEveryKindAReportsParamMayDeclare(t *testing.T) {
	_, err := preset.Load(fstest.MapFS{"declared.yaml": {Data: []byte(fmt.Sprintf(declared, complaintsAndDeliveries))}})
	require.ErrorContains(t, err, `"delivery"`)
}
