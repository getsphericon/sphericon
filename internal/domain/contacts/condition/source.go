package condition

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contactsource"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourcekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourceposition"
)

// sourceLeaf tests the Contact's first or last Source (ADR 0425): whether it has a row of the
// position that passes where, or, negated, has none. A `source` and a `sourceDetail` leaf both read
// into it. An unknown Source is no row, so it passes no comparison, neq included, and only a notSet
// test holds for it: a missing value, as ADR 0247 has it.
type sourceLeaf struct {
	position sourceposition.Position
	where    []predicate.ContactSource
	negated  bool
}

// decodeSource reads a `source` leaf: the position, and a text test that compares the Source's kind
// by one of the contract's StateOperators, or a presence test of whether it is known.
func decodeSource(e entry) (node, error) {
	position, t, err := decodePositioned(e, conditiontree.SourceKindTests)
	if err != nil {
		return nil, err
	}
	switch t := t.(type) {
	case presenceTest:
		return sourceLeaf{position: position, negated: !t.set}, nil
	case textTest:
		op, err := parseMember(string(t.op), conditiontree.StateOperators, "source kind operator")
		if err != nil {
			return nil, err
		}
		kind, err := parseMember(t.value, sourcekind.Kinds.Members(), "source kind")
		if err != nil {
			return nil, err
		}
		var test predicate.ContactSource
		switch op {
		case conditiontree.StateEq:
			test = contactsource.KindEQ(kind)
		case conditiontree.StateNeq:
			test = contactsource.KindNEQ(kind)
		}
		return sourceLeaf{position: position, where: []predicate.ContactSource{test}}, nil
	}
	return nil, fmt.Errorf("unsupported test %T for a source's kind", t)
}

// decodeSourceDetail reads a `sourceDetail` leaf: the position, the detail and a text or presence
// test of it. A detail the Source does not give is stored empty and is a missing value.
func decodeSourceDetail(e entry) (node, error) {
	position, t, err := decodePositioned(e, conditiontree.AttributeTests)
	if err != nil {
		return nil, err
	}
	column, err := sourceColumnOf(e.Detail)
	if err != nil {
		return nil, err
	}
	given := predicate.ContactSource(sql.FieldNEQ(column, ""))
	switch t := t.(type) {
	case presenceTest:
		return sourceLeaf{position: position, where: []predicate.ContactSource{given}, negated: !t.set}, nil
	case textTest:
		test, err := sourceTextTest(column, t)
		if err != nil {
			return nil, err
		}
		return sourceLeaf{position: position, where: []predicate.ContactSource{given, test}}, nil
	}
	return nil, fmt.Errorf("unsupported test %T for a source's detail", t)
}

// decodePositioned reads what both Source leaves have: the position and a test of one of kinds.
func decodePositioned(e entry, kinds []conditiontree.TestKind) (sourceposition.Position, test, error) {
	position, err := parseMember(e.Position, sourceposition.Positions.Members(), "source position")
	if err != nil {
		return "", nil, err
	}
	t, err := decodeTest(e.Test, kinds)
	return position, t, err
}

// sourceColumnOf is the column that keeps the detail d, or a refusal of one outside the contract.
func sourceColumnOf(d conditiontree.SourceDetail) (string, error) {
	switch d {
	case conditiontree.DetailCampaignID:
		return contactsource.FieldCampaignID, nil
	case conditiontree.DetailCampaignName:
		return contactsource.FieldCampaignName, nil
	case conditiontree.DetailUtmSource:
		return contactsource.FieldUtmSource, nil
	case conditiontree.DetailUtmMedium:
		return contactsource.FieldUtmMedium, nil
	case conditiontree.DetailUtmTerm:
		return contactsource.FieldUtmTerm, nil
	case conditiontree.DetailUtmContent:
		return contactsource.FieldUtmContent, nil
	case conditiontree.DetailReferrer:
		return contactsource.FieldReferrer, nil
	}
	return "", fmt.Errorf("unknown source detail %q", d)
}

// sourceTextTest is t on column, with the letter case of the same operator on a Contact attribute:
// contains ignores it, the others do not.
func sourceTextTest(column string, t textTest) (predicate.ContactSource, error) {
	switch t.op {
	case conditiontree.TextEq:
		return predicate.ContactSource(sql.FieldEQ(column, t.value)), nil
	case conditiontree.TextNeq:
		return predicate.ContactSource(sql.FieldNEQ(column, t.value)), nil
	case conditiontree.TextContains:
		return predicate.ContactSource(sql.FieldContainsFold(column, t.value)), nil
	case conditiontree.TextBeginsWith:
		return predicate.ContactSource(sql.FieldHasPrefix(column, t.value)), nil
	}
	return nil, fmt.Errorf("unknown text operator %q", t.op)
}

// compile reads the Contact's row of the position, which the index of one row per Contact and
// position finds, by the scope's Workspace, which leads it.
func (l sourceLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	of := make([]predicate.ContactSource, 0, 2+len(l.where))
	of = append(of, contactsource.WorkspaceID(c.s.WorkspaceID()), contactsource.PositionEQ(l.position))
	of = append(of, l.where...)
	return present(contact.HasSourcesWith(of...), presenceTest{set: !l.negated}), nil
}
