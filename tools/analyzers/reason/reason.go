// Package reason finds the comment that excuses a construct an analyzer otherwise reports: a
// `<marker> <why>` comment on the construct's line, or ending on the line above it or above the
// statement that holds it. rawsql (`raw sql:`) and testwrites (`test writes:`) read it.
package reason

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/ast/inspector"

	"github.com/getsphericon/sphericon/tools/analyzers/analysisx"
)

// Given reports whether a comment carrying marker and a reason after it stands on the line of the
// node at cur, or ends on the line above that node or above the innermost statement that holds it.
// A marker with nothing after it gives no reason.
func Given(fset *token.FileSet, cur inspector.Cursor, marker string) bool {
	file, inFile := analysisx.Enclosing[*ast.File](cur)
	if !inFile {
		return false
	}
	tf := fset.File(file.FileStart)
	line := tf.Line(cur.Node().Pos())
	stmtLine := line
	if stmt, ok := analysisx.Enclosing[ast.Stmt](cur); ok {
		stmtLine = tf.Line(stmt.Pos())
	}
	for _, cg := range file.Comments {
		start, end := tf.Line(cg.Pos()), tf.Line(cg.End())
		if start > line {
			break // the comments are in order, and the statement starts no later than the node
		}
		if !covers(start, end, line) && !covers(start, end, stmtLine) {
			continue
		}
		if _, why, found := strings.Cut(cg.Text(), marker); found && strings.TrimSpace(why) != "" {
			return true
		}
	}
	return false
}

// covers reports whether a comment from line start to line end stands on line l or ends on the line
// above it.
func covers(start, end, l int) bool {
	return end == l-1 || (start <= l && l <= end)
}
