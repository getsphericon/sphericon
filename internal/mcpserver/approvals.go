package mcpserver

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/getsphericon/sphericon/ent/scoped"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/kernel/approval"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditcredential"
)

// A person's Approval over MCP (ADR 0365). A call that sends answers `input_required` with a question
// the client shows its person; the client repeats the call with the answer and the state it was given.
// The state is sealed and names what was asked about, so an answer holds for that call alone.

const (
	// approvalTTL is how long a question may wait for its answer.
	approvalTTL = time.Hour
	// approvalPurpose keeps the sealed state apart from every other token of the Cipher.
	approvalPurpose = "mcp approval"
	// approvalRequest is the id of the one input request a call makes.
	approvalRequest = "approval"
	// idempotencyArgument is the Idempotency-Key header as a tool takes it.
	idempotencyArgument = "idempotencyKey"
)

const (
	declinedText = "not sent: the person did not approve it. Do not repeat the call or do it another way unless they ask you to."
	staleText    = "this call sent nothing: this approval does not hold for this call (it expired, or what it was asked about changed). Call the tool again without it to ask the person again."
	// A change of an Organization sends nothing by name, so it is refused in words of its own.
	declinedChangeText = "not done: the person did not approve it. Do not repeat the call or do it another way unless they ask you to."
	staleChangeText    = "this call did nothing: this approval does not hold for this call (it expired, or what it was asked about changed). Call the tool again without it to ask the person again."
)

// Sealer seals a question's state so that only this Instance can write one (secrets.Cipher).
type Sealer interface {
	SealToken(plaintext []byte, purpose string) (string, error)
	OpenToken(token, purpose string) ([]byte, error)
}

// HostReviewer marks the hosts a Workspace never sent to (knownhosts.Module).
type HostReviewer interface {
	Review(ctx context.Context, s *scoped.Scoped, hosts []contenthosts.Host) ([]knownhosts.Reviewed, error)
}

// Approvals is what asking a person for an Approval needs.
type Approvals struct {
	// Organization words the questions about an Organization and refuses what its domain would.
	Organization Organization
	Sealer       Sealer
	Hosts        HostReviewer
	// AppURL is the origin of the frontend, whose pages a question names.
	AppURL origin.Origin
	Now    func() time.Time
}

// approvalState is what a question was asked about, sealed in the `requestState` of its answer.
type approvalState struct {
	// Credential and TokenID name who asked: tokens of different kinds share their ids.
	Credential auditcredential.Kind `json:"credential"`
	TokenID    int64                `json:"tokenId"`
	Tool       string               `json:"tool"`
	Arguments  string               `json:"arguments"` // their digest
	Shown      string               `json:"shown"`     // question.shown
	ExpiresAt  time.Time            `json:"expiresAt"`
	// Key makes the approved call single-use: it is its Idempotency-Key when the agent named none.
	Key string `json:"key"`
}

// call is one call of an operation's tool.
type call struct {
	op        *operation
	api       http.Handler
	approvals Approvals
	req       *mcp.CallToolRequest
	args      map[string]any
}

// run dispatches the call to /api when it needs no Approval or has one, and asks for it otherwise.
func (c *call) run(ctx context.Context) *mcp.CallToolResult {
	asks := c.op.approval
	if asks == nil || c.refusedAnyway(ctx) || asks.inAdvance(ctx, c.args) || asks.free != nil && asks.free(ctx, c.args) {
		return c.dispatch(ctx)
	}
	if !c.answered() {
		if asks.whenHeld {
			held, hold := approval.Held(ctx)
			if res := c.dispatch(held); !hold.Needed() {
				return res
			}
		}
		return c.ask(ctx)
	}
	return c.settle(ctx)
}

// inAdvance reports a call the token's Persistent approval covers.
func (r *approvalRule) inAdvance(ctx context.Context, args map[string]any) bool {
	return hasPersistentApproval(ctx) && r.coverable(args)
}

// coverable reports a call a Persistent approval covers when the token has one: it goes to one address.
func (r *approvalRule) coverable(args map[string]any) bool {
	return r.oneAddress && (r.beyondOneAddress == nil || !r.beyondOneAddress(args))
}

// refusedAnyway reports a call /api refuses whatever a person says, and tells what is missing: the
// token may not call the operation, or it is an Agent connection without mcp:send, which sends to no
// one but its User.
func (c *call) refusedAnyway(ctx context.Context) bool {
	return !c.op.openTo(ctx) || apiauth.SendLocked(apiauth.GetTokenAuth(ctx))
}

// dispatch makes the call's /api request in the process, as the caller.
func (c *call) dispatch(ctx context.Context) *mcp.CallToolResult {
	httpReq, err := c.op.request(ctx, maps.Clone(c.args), c.req.Extra)
	if err != nil {
		return toolError(err.Error())
	}
	rec := httptest.NewRecorder()
	c.api.ServeHTTP(rec, httpReq)
	return c.op.result(rec.Code, rec.Body.Bytes())
}

// answered reports whether the call brings the client's answer to a question.
func (c *call) answered() bool {
	return c.req.Params.RequestState != "" || len(c.req.Params.InputResponses) > 0
}

// ask answers the call with the question for the person, or refuses it when the client can show none.
func (c *call) ask(ctx context.Context) *mcp.CallToolResult {
	q, err := c.op.approval.question(ctx, c)
	if err != nil {
		return toolError(c.words("not sent: ", "not done: ") + err.Error())
	}
	if !c.canAsk() {
		return toolError(c.cannotAsk(q))
	}
	arguments, err := digest(c.args)
	if err != nil {
		return toolError(err.Error())
	}
	kind, id := credential(ctx)
	state, err := json.Marshal(approvalState{
		Credential: kind, TokenID: id, Tool: c.op.tool.Name, Arguments: arguments, Shown: q.shown,
		ExpiresAt: c.approvals.Now().Add(approvalTTL), Key: rand.Text(),
	})
	if err != nil {
		return toolError(err.Error())
	}
	sealed, err := c.approvals.Sealer.SealToken(state, approvalPurpose)
	if err != nil {
		return toolError("the approval could not be prepared; try again")
	}
	return &mcp.CallToolResult{
		RequestState: sealed,
		InputRequests: mcp.InputRequestMap{approvalRequest: &mcp.ElicitParams{
			Mode: "form", Message: q.text(),
			// The person accepts or declines: there is nothing to fill in.
			RequestedSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		}},
	}
}

// settle does what the person answered: the call as they saw it, or nothing.
func (c *call) settle(ctx context.Context) *mcp.CallToolResult {
	state, err := c.openState(ctx)
	if err != nil {
		return toolError(c.words(staleText, staleChangeText))
	}
	answer, ok := c.req.Params.InputResponses[approvalRequest].(*mcp.ElicitResult)
	if !ok {
		return toolError(c.words(staleText, staleChangeText))
	}
	if answer.Action != "accept" {
		return toolError(c.words(declinedText, declinedChangeText))
	}
	// A repeat of an approved call that has moved the revision ends here too, so the answer speaks of
	// this call alone.
	q, err := c.op.approval.question(ctx, c)
	if err != nil {
		return toolError(c.words("this call sent nothing: ", "this call did nothing: ") + err.Error())
	}
	if q.shown != state.Shown {
		return toolError(c.words(staleText, staleChangeText))
	}
	// Only a key that /api would keep counts as the agent's own: null or a blank would leave the call
	// without one, and the Approval good for a second send.
	if key, _ := c.args[idempotencyArgument].(string); strings.TrimSpace(key) == "" && c.op.takes(idempotencyArgument) {
		c.args[idempotencyArgument] = state.Key
	}
	return c.dispatch(ctx)
}

// openState reads the state the client gave back and holds it to this token, tool and arguments.
func (c *call) openState(ctx context.Context) (approvalState, error) {
	var state approvalState
	raw, err := c.approvals.Sealer.OpenToken(c.req.Params.RequestState, approvalPurpose)
	if err != nil {
		return state, err
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		return state, err
	}
	arguments, err := digest(c.args)
	if err != nil {
		return state, err
	}
	kind, id := credential(ctx)
	if state.Credential != kind || state.TokenID != id || state.Tool != c.op.tool.Name || state.Arguments != arguments {
		return state, errors.New("the state is of another call")
	}
	if !c.approvals.Now().Before(state.ExpiresAt) {
		return state, errors.New("the state has expired")
	}
	return state, nil
}

// canAsk reports whether the client can show a question. A question is part of the tool's answer since
// protocol 2026-07-28, whose requests carry what the client supports; an older client sends none, and
// what it said when it connected is not asked, since it would not repeat the call.
func (c *call) canAsk() bool {
	if _, ok := c.req.Params.Meta[mcp.MetaKeyClientCapabilities]; !ok {
		return false
	}
	supported := c.req.ClientCapabilities()
	if supported == nil || supported.Elicitation == nil {
		return false
	}
	// A client that names no mode shows forms.
	return supported.Elicitation.Form != nil || supported.Elicitation.URL == nil
}

// cannotAsk tells the agent how the person does it themselves.
func (c *call) cannotAsk(q question) string {
	text := c.words("not sent: ", "not done: ") + "a person has to approve this, and this client cannot show them the question."
	if q.page != "" {
		text += " Ask them to do it in Sphericon: " + q.page
	}
	if c.op.approval.coverable(c.args) {
		text += " To send to single addresses without asking each time, they can connect this app again and allow it on the consent screen, or use an API token with the " +
			string(apitokens.ScopeMcpPersistentApproval) + " scope."
	}
	return text
}

// takes reports whether the operation has the argument among its parameters.
func (op *operation) takes(argument string) bool {
	for _, p := range op.params {
		if p.argument == argument {
			return true
		}
	}
	return false
}

// hasPersistentApproval reports whether the connecting token approves messages to one address in advance.
func hasPersistentApproval(ctx context.Context) bool {
	return apiauth.HasScope(apiauth.GetTokenAuth(ctx), apitokens.ScopeMcpPersistentApproval)
}

// words is how a refusal of this call reads: sent is for a call that sends, done for a change of an
// Organization.
func (c *call) words(sent, done string) string {
	if c.op.organization {
		return done
	}
	return sent
}

// credential is who makes the call: the kind of its credential and its id among those of the kind.
func credential(ctx context.Context) (kind auditcredential.Kind, id int64) {
	if auth := apiauth.GetOrganizationTokenAuth(ctx); auth != nil {
		return auditcredential.OrganizationToken, auth.TokenID
	}
	if auth := apiauth.GetTokenAuth(ctx); auth != nil {
		return auditcredential.APIToken, auth.TokenID
	}
	return "", 0
}

// digest names the arguments of a call: equal for equal arguments, in whatever order they came.
func digest(args map[string]any) (string, error) {
	raw, err := json.Marshal(args)
	if err != nil {
		return "", fmt.Errorf("read the arguments: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
