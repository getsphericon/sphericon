package problem_test

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/go-faster/jx"
	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/stretchr/testify/assert"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	externalproblem "github.com/getsphericon/sphericon/internal/api/problem/external"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// A request body is the client's bytes, and the path of a property it fails at is read from the
// decoder's error, which carries the client's key names, with the item of each array on the way
// found by decoding the body again (ADR 0148). Whatever the body, a body that does not decode or
// holds a value the contract does not take is a 400, every field error names a path of whole
// segments that leads somewhere in the body and carries a reason, and nothing panics.
func FuzzUndecodedBodyNamesWholePaths(f *testing.F) {
	f.Add(`{"name":"x","segment_id":"a"}`)
	f.Add(`{"name":"x","content":{"channel":"email","subjct":"s"}}`)
	f.Add(`{"name":"x","content":{"channel":"email","subject":3}}`)
	f.Add(`{"name":"x","content":{"channel":"email","a.b\"c":1}}`)
	f.Add(`{"name":"x","content":{"channel":"sms","text":"hi","":1}}`)
	f.Add(`{"name":"x","condition":{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":1,"operator":"has"},{"kind":"tag","combinator":"or"}]}}`)
	f.Add(`{"name":"x","condition":{"kind":"group","combinator":"and","entries":[{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":3}]}]}}`)
	f.Add(`{"name":"x","condition":{"kind":"group","combinator":"and","entries":7}}`)
	f.Add(`{"name":"x","condition":{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"v","operator":"has"},{"kind":"customField","key":"k","test":{"kind":"number","operator":"contains","value":1}}]}}`)
	f.Add(`{"name":"x","condition":{"kind":"group","entries":[],"entries":[{"1":2}]}}`)
	f.Add(`{"name":`)
	f.Add(`3`)

	f.Fuzz(func(t *testing.T, body string) {
		for _, op := range []operation{emailBroadcastCreate, segmentCreate} {
			status, fields := answerTo(op, body)

			assert.Containsf(t, []int{0, http.StatusBadRequest}, status, "%q", body)
			for path, reasons := range fields {
				path = presentPart(path, reasons)
				assert.Truef(t, leadsInto(body, path), "%q: %q leads nowhere in the body", body, path)
				assert.NotEmptyf(t, reasons, "%q", body)
			}
		}
	})
}

// presentPart is the part of path the body holds: a property it leaves out is not in it, its
// object is.
func presentPart(path string, reasons []string) string {
	if slices.Equal(reasons, []string{response.FieldRequired}) {
		return path[:strings.LastIndex(path, "/")]
	}
	return path
}

// operation is an /api operation and its request body type.
type operation struct {
	name externalapi.OperationName
	in   func() decodable
}

// decodable is a request body type ogen decodes as JSON and then validates against the contract.
type decodable interface {
	Decode(d *jx.Decoder) error
	Validate() error
}

var (
	emailBroadcastCreate = operation{externalapi.EmailBroadcastsCreateOperation, func() decodable { return &externalapi.CreateEmailBroadcastInput{} }}
	segmentCreate        = operation{externalapi.SegmentsCreateOperation, func() decodable { return &externalapi.CreateSegmentInput{} }}
)

// answerTo is the status and the field errors the operation is answered with on /api when body
// does not decode or holds a value the contract does not take, handed to the error handler as
// ogen's server hands it, or 0 and none when body decodes and validates.
func answerTo(op operation, body string) (status int, fields map[string][]string) {
	refused := refusalOf(op, body)
	if refused == nil {
		return 0, nil
	}
	h := response.Middleware[externalapi.Handler](http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		answer := externalproblem.NewError(r.Context(), refused)
		status = answer.StatusCode
		fields = testhelper.FieldDetails(answer.Response.Errors)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/", http.NoBody))
	return status, fields
}

// refusalOf is the error ogen's server answers body with: its decoding error, else its validation
// error, else nil.
func refusalOf(op operation, body string) error {
	in := op.in()
	if err := in.Decode(jx.DecodeStr(body)); err != nil {
		return &ogenerrors.DecodeRequestError{
			Name: op.name,
			Err:  &ogenerrors.DecodeBodyError{ContentType: "application/json", Body: []byte(body), Err: err},
		}
	}
	if err := in.Validate(); err != nil {
		return &ogenerrors.DecodeRequestError{Name: op.name, Err: fmt.Errorf("validate: %w", err)}
	}
	return nil
}

// leadsInto reports whether pointer names a place in body: each key a member of the object it is
// in, each index an item of the array. An array a pointer crosses without an index (a failure the
// answer could not place in it) leads on through any of its items. A body that is no JSON
// document, which a decoder may stop in before its end, is not checked, nor one that is not UTF-8,
// whose keys encoding/json would read otherwise.
func leadsInto(body, pointer string) bool {
	var doc any
	if !utf8.ValidString(body) || json.Unmarshal([]byte(body), &doc) != nil {
		return true
	}
	if pointer == "" {
		return true
	}
	if !strings.HasPrefix(pointer, "/") {
		return false
	}
	return reaches(doc, slices.Collect(jsontext.Pointer(pointer).Tokens()))
}

func reaches(value any, segments []string) bool {
	if len(segments) == 0 {
		return true
	}
	switch v := value.(type) {
	case map[string]any:
		item, found := v[segments[0]]
		return found && reaches(item, segments[1:])
	case []any:
		if i, err := strconv.Atoi(segments[0]); err == nil {
			return i >= 0 && i < len(v) && reaches(v[i], segments[1:])
		}
		for _, item := range v {
			if reaches(item, segments) {
				return true
			}
		}
	}
	return false
}

// segmentBody is the body of a Segment create with condition, its name first as a client writes it.
func segmentBody(t *testing.T, name, condition string) string {
	t.Helper()
	return testhelper.Document(t, struct {
		Name      string          `json:"name"`
		Condition json.RawMessage `json:"condition"`
	}{name, json.RawMessage(condition)})
}

// A body nested deeper than the item search may decode it again for is still refused, and its
// field error names the keys alone: the work a refused request costs is bounded.
func TestAFailureNestedPastTheSearchNamesItsKeys(t *testing.T) {
	const depth = 80
	condition := `{"kind":"tag","bogus":true}`
	path := "bogus"
	for range depth {
		condition = testhelper.GroupOf(t, conditiontree.And, condition)
		path = "entries/" + path
	}
	body := segmentBody(t, "x", condition)

	status, fields := answerTo(segmentCreate, body)

	assert.Equal(t, http.StatusBadRequest, status)
	// A JSON Pointer, not an address.
	// ast-grep-ignore: no-url-joined-in-go-tests
	assert.Equal(t, map[string][]string{"/condition/" + path: {response.UnknownProperty}}, fields)
}

// A failure nested within the search names the item of every array on the way.
func TestAFailureNestedWithinTheSearchNamesEveryItem(t *testing.T) {
	const depth = 10
	condition := `{"kind":"tag","bogus":true}`
	path := "bogus"
	for range depth {
		condition = testhelper.GroupOf(t, conditiontree.And, `{"kind":"tag","name":"v","operator":"has"}`, condition)
		path = "entries/1/" + path
	}
	body := segmentBody(t, "x", condition)

	status, fields := answerTo(segmentCreate, body)

	assert.Equal(t, http.StatusBadRequest, status)
	// A JSON Pointer, not an address.
	// ast-grep-ignore: no-url-joined-in-go-tests
	assert.Equal(t, map[string][]string{"/condition/" + path: {response.UnknownProperty}}, fields)
}

// A body that decodes but holds a value outside the contract (an operator its test does not take,
// an attribute the Contact has not) names it by its path, the item of every array on the way
// included, as a body that does not decode does. The path passes through two arrays' items and two
// unions (a place's entry and a leaf's test), so it pins the names ogen's generated validators give
// an item (`[<index>]`) and a union's variant (`OneOf`), which the path is read from: an ogen that
// renames either fails here.
func TestAValueOutsideTheContractNamesItsPath(t *testing.T) {
	const body = `{"name":"x","condition":{"kind":"group","combinator":"and","entries":[
		{"kind":"tag","name":"v","operator":"has"},
		{"kind":"group","combinator":"or","entries":[
			{"kind":"customField","key":"k","test":{"kind":"number","operator":"contains","value":1}},
			{"kind":"attribute","attribute":"password","test":{"kind":"text","operator":"eq","value":"x"}}
		]}
	]}}`

	status, fields := answerTo(segmentCreate, body)

	assert.Equal(t, http.StatusBadRequest, status)
	assert.Equal(t, map[string][]string{
		"/condition/entries/1/entries/0/test/operator": {"invalid value: contains"},
		"/condition/entries/1/entries/1/attribute":     {"invalid value: password"},
	}, fields)
}

// An answer names the first refused properties of a body with many, so its size is bounded.
func TestABodyWithManyRefusedValuesNamesTheFirstOfThem(t *testing.T) {
	bad := slices.Repeat([]string{`{"kind":"tag","name":"v","operator":"nope"}`}, 80)

	status, fields := answerTo(segmentCreate, segmentBody(t, "x", testhelper.GroupOf(t, conditiontree.And, bad...)))

	assert.Equal(t, http.StatusBadRequest, status)
	want := map[string][]string{}
	for i := range 50 {
		// A JSON Pointer, not an address.
		// ast-grep-ignore: no-url-joined-in-go-tests
		want["/condition/entries/"+strconv.Itoa(i)+"/operator"] = []string{"invalid value: nope"}
	}
	assert.Equal(t, want, fields)
}

// The item search reads a bounded amount of a large body, however few decodes it takes: past it the
// failure is named by its keys alone.
func TestAFailureInALargeBodyNamesItsKeysOnceTheSearchHasReadEnough(t *testing.T) {
	condition := `{"kind":"tag","bogus":true}`
	path := "bogus"
	for range 10 {
		condition = testhelper.GroupOf(t, conditiontree.And, condition)
		path = "entries/" + path
	}
	body := segmentBody(t, strings.Repeat("x", 4<<20), condition)

	status, fields := answerTo(segmentCreate, body)

	assert.Equal(t, http.StatusBadRequest, status)
	// A JSON Pointer, not an address.
	// ast-grep-ignore: no-url-joined-in-go-tests
	assert.Equal(t, map[string][]string{"/condition/" + path: {response.UnknownProperty}}, fields)
}
