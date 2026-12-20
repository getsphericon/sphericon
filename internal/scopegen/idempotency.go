package scopegen

import (
	"fmt"
	"net/http"
	"strings"
)

// idempotencyHeader is the parameter the contract gives an operation that takes an Idempotency-Key:
// the shared `IdempotencyKeyHeader` of typespec/external/crud.tsp.
const idempotencyHeader = "IdempotencyKeyHeader"

// ExternalIdempotent is the external API's operations that take an Idempotency-Key, which the
// server keeps the first answer of (ADR 0222). An operation that creates or acts (by its declared
// effect, ADR 0182) must take one, and one that only reads must not: a client that retries a send
// without a key could send twice, and a key on a read means nothing. An operation with no token
// (the first token's bootstrap token) has no key to scope it to, so it takes none.
var ExternalIdempotent = Table{
	Spec:    externalSpec,
	Out:     "internal/api/external/idempotent_gen.go",
	Package: "external",
	Imports: []string{`externalapi "github.com/getsphericon/sphericon/gen/external"`},
	Doc: []string{
		"idempotent are the operations of the external API that take an Idempotency-Key (ADR 0222): every",
		"POST that creates or acts, by its declared effect.",
	},
	Var:  "idempotent",
	Type: "map[externalapi.OperationName]struct{}",
	Rows: idempotentRows,
}

func idempotentRows(doc Document) ([]string, error) {
	var rows []string
	for _, op := range doc.Operations {
		takes := false
		for _, p := range op.Parameters {
			takes = takes || p == idempotencyHeader || strings.EqualFold(p, "Idempotency-Key")
		}
		effect, err := op.Text("x-effect")
		if err != nil {
			return nil, err
		}
		switch post := strings.EqualFold(op.Method, http.MethodPost); {
		case takes && !post:
			return nil, fmt.Errorf("%s takes an Idempotency-Key and is not a POST: only a POST that creates or acts does", op)
		case takes && effect == "read":
			return nil, fmt.Errorf("%s only reads and takes an Idempotency-Key: a key means nothing on a read", op)
		case takes && op.Tokenless:
			return nil, fmt.Errorf("%s takes no token and takes an Idempotency-Key: a key is the token's own", op)
		case post && !takes && effect != "read" && !op.Tokenless:
			return nil, fmt.Errorf("%s creates or acts (effect %q) and takes no Idempotency-Key: spread ...IdempotencyKeyHeader into its parameters", op, effect)
		case !takes:
			continue
		}
		rows = append(rows, fmt.Sprintf("externalapi.%sOperation: {}", op.Name()))
	}
	return rows, nil
}
