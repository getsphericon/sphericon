// Package conditioncorpus is the one corpus of the Event and Order test cases of the Condition
// compiler (ADR 0432): a case is a Condition over a fixture Workspace and the Contacts it matches and
// leaves out for unknown engagement. Every implementation of the condition.EventSets port runs it,
// and the compiler runs it on its correlated subqueries, so the two compilers answer one set of
// cases and cannot drift.
package conditioncorpus

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Case is one Condition on a fixture Workspace. Among is the Contacts it is asked of, every Contact
// of the Workspace when nil; Matched and LeftOut are, ascending, those it matches and those it
// leaves out because an engagement count is unknown for them (ADR 0123).
type Case struct {
	Name      string
	Workspace int64
	Condition conditiontree.Segment
	Among     []int64
	Matched   []int64
	LeftOut   []int64
}

type leaf = map[string]any

// The keys of a stored leaf.
const (
	kind     = "kind"
	operator = "operator"
)

func segment(entries ...any) conditiontree.Segment {
	return conditiontree.Segment{Group: group(conditiontree.And, false, entries...)}
}

func group(c conditiontree.Combinator, not bool, entries ...any) conditiontree.Group {
	raw := make([]json.RawMessage, len(entries))
	for i, e := range entries {
		b, err := json.Marshal(e)
		if err != nil {
			panic(err)
		}
		raw[i] = b
	}
	return conditiontree.Group{Kind: conditiontree.KindGroup, Combinator: c, Not: not, Entries: raw}
}

// eventLeaf is an event count; withinDays 0 leaves the window out (all time).
func eventLeaf(action, op string, times, withinDays int) leaf {
	selection := leaf{kind: "customer", "action": action}
	if capability, ok := systemevent.ForAction(action); ok {
		selected := capability.ApplicableChannels()
		if selected == nil {
			selected = []channels.Channel{}
		}
		selection = leaf{kind: "system", "action": action, "channels": selected}
	}
	l := leaf{kind: "event", "selection": selection, operator: op, "times": times}
	if withinDays != 0 {
		l["withinDays"] = withinDays
	}
	return l
}

func clickLeaf(channel, op string, times, withinDays int) leaf {
	l := eventLeaf(systemevent.MessageClicked, op, times, withinDays)
	l["selection"] = leaf{kind: "system", "action": systemevent.MessageClicked, "channels": []string{channel}}
	return l
}

// testKey is the key of an order leaf's stored test.
const testKey = "test"

func orderTest(test leaf) leaf { return leaf{kind: "order", testKey: test} }

func orderCount(op string, times, withinDays int) leaf {
	t := leaf{"measure": "count", operator: op, "times": times}
	if withinDays != 0 {
		t["withinDays"] = withinDays
	}
	return orderTest(t)
}

func orderRevenue(op, amount, currency string) leaf {
	return orderTest(leaf{"measure": "revenue", operator: op, "amount": amount, "currency": currency})
}

func orderLast(when leaf) leaf { return orderTest(leaf{"measure": "last", "when": when}) }

// withLine narrows an order leaf to the Orders that have a line the filter holds on.
func withLine(l leaf, filter conditiontree.Group) leaf {
	if t, ok := l[testKey].(leaf); ok {
		t["line"] = filter
	}
	return l
}

func lineText(key, op, value string) leaf {
	return leaf{kind: "property", "key": key, testKey: leaf{kind: "text", operator: op, "value": value}}
}

func lineNumber(key, op string, value int) leaf {
	return leaf{kind: "property", "key": key, testKey: leaf{kind: "number", operator: op, "value": value}}
}

func linePresence(key, op string) leaf {
	return leaf{kind: "property", "key": key, testKey: leaf{kind: "presence", operator: op}}
}

func withinLast(days int) leaf { return leaf{kind: "withinLast", "days": days} }

func moment(op, day string) leaf { return leaf{kind: "moment", operator: op, "day": day} }

func attribute(name string, test leaf) leaf {
	return leaf{kind: "attribute", "attribute": name, "test": test}
}

func text(op, value string) leaf { return leaf{kind: "text", operator: op, "value": value} }

// filtered is the event leaf l that counts only the Events whose properties pass entries (ADR 0153).
func filtered(l leaf, entries ...any) leaf {
	l["filter"] = group(conditiontree.And, false, entries...)
	return l
}

// property tests the property key; a test with no key tests the element of a list.
func property(key string, test leaf) leaf {
	l := leaf{kind: "property", "test": test}
	if key != "" {
		l["key"] = key
	}
	return l
}

func number(op string, value float64) leaf { return leaf{kind: "number", operator: op, "value": value} }

func presence(op string) leaf { return leaf{kind: "presence", operator: op} }

func boolean(op string) leaf { return leaf{kind: "boolean", operator: op} }

// elements tests a list's elements, one of which must pass all of entries.
func elements(entries ...any) leaf {
	return leaf{kind: "list", "filter": group(conditiontree.And, false, entries...)}
}

func sentBy(sender string, id int) leaf {
	return leaf{kind: "sentBy", "sender": sender, "id": strconv.Itoa(id)}
}

func ids(v ...int) []int64 {
	out := make([]int64, len(v))
	for i, x := range v {
		out[i] = int64(x)
	}
	return out
}

// Cases is the corpus.
func Cases() []Case {
	const opened = systemevent.EmailOpened
	ann, bob, cara := fixtures.MassiveAnnID, fixtures.MassiveBobID, fixtures.MassiveCaraID
	massive := func(name string, l leaf, want ...int) Case {
		return Case{Name: name, Workspace: fixtures.MassiveID, Condition: segment(l), Matched: ids(want...)}
	}
	cases := []Case{
		massive("performed ever", eventLeaf("page_view", "atLeast", 1, 0), ann),
		massive("performed within 7 days", eventLeaf("page_view", "atLeast", 1, 7), ann),
		massive("performed long ago, not within the window", eventLeaf("purchase", "atLeast", 1, 7)),
		massive("performed once ever", eventLeaf("purchase", "atLeast", 1, 0), ann),
		massive("at least as many as there are", eventLeaf("page_view", "atLeast", 3, 0), ann),
		massive("at least more than there are", eventLeaf("page_view", "atLeast", 4, 0)),
		massive("at least two within a week", eventLeaf("page_view", "atLeast", 2, 7), ann),
		massive("the third is older than the week", eventLeaf("page_view", "atLeast", 3, 7)),
		massive("not performed", eventLeaf("page_view", "atMost", 0, 0), bob, cara),
		massive("at most fewer than Ann has", eventLeaf("page_view", "atMost", 2, 0), bob, cara),
		massive("at most as many as in a week", eventLeaf("page_view", "atMost", 2, 7), ann, bob, cara),
		massive("at most as many as Ann has", eventLeaf("page_view", "atMost", 3, 0), ann, bob, cara),
		massive("a window past any Event", eventLeaf("page_view", "atLeast", 3, math.MaxInt32), ann),
		massive("software opens are not counted", eventLeaf(opened, "atLeast", 2, 0), cara),
		massive("at least one human open", eventLeaf(opened, "atLeast", 1, 0), bob, cara),
		massive("at least three human opens", eventLeaf(opened, "atLeast", 3, 0)),
		massive("no human open", eventLeaf(opened, "atMost", 0, 0), ann),
		massive("at most one human open", eventLeaf(opened, "atMost", 1, 0), ann, bob),
		{
			Name: "exactly one open is a group of atLeast and atMost", Workspace: fixtures.MassiveID,
			Condition: segment(eventLeaf(opened, "atLeast", 1, 0), eventLeaf(opened, "atMost", 1, 0)),
			Matched:   ids(bob),
		},
		{
			Name: "an event count composes with an attribute", Workspace: fixtures.MassiveID,
			Condition: segment(eventLeaf("page_view", "atMost", 0, 0), attribute("first_name", text("eq", "Bob"))),
			Matched:   ids(bob),
		},

		// Orders. Acme's Alice has one Order in USD; SegOrdersLapsed's Alice, Bob and Cleo ordered 200,
		// 120 and 5 days ago and Dan never; Beirut's Evening and Morning were ordered either side of
		// the start of 29 March 2026 in its time zone.
		{Name: "an order count", Workspace: fixtures.AcmeID, Condition: segment(orderCount("atLeast", 1, 0)), Matched: ids(fixtures.ContactAliceID)},
		{Name: "an order revenue", Workspace: fixtures.AcmeID, Condition: segment(orderRevenue("atLeast", "0.01", "USD")), Matched: ids(fixtures.ContactAliceID)},
		{Name: "an order revenue in another currency", Workspace: fixtures.AcmeID, Condition: segment(orderRevenue("atLeast", "0.01", "EUR"))},
		{Name: "the last Order within a window", Workspace: fixtures.AcmeID, Condition: segment(orderLast(withinLast(100000))), Matched: ids(fixtures.ContactAliceID)},
		{
			Name: "every Contact has at least no Order", Workspace: fixtures.SegOrdersLapsedID, Condition: segment(orderCount("atLeast", 0, 0)),
			Matched: ids(fixtures.ContactSegOrdersLapsedAliceID, fixtures.ContactSegOrdersLapsedBobID, fixtures.ContactSegOrdersLapsedCleoID, fixtures.ContactSegOrdersLapsedDanID),
		},
		{
			Name: "no Order in ninety days", Workspace: fixtures.SegOrdersLapsedID, Condition: segment(orderCount("atMost", 0, 90)),
			Matched: ids(fixtures.ContactSegOrdersLapsedAliceID, fixtures.ContactSegOrdersLapsedBobID, fixtures.ContactSegOrdersLapsedDanID),
		},
		{
			Name: "the last Order in ninety days", Workspace: fixtures.SegOrdersLapsedID, Condition: segment(orderLast(withinLast(90))),
			Matched: ids(fixtures.ContactSegOrdersLapsedCleoID),
		},
		{Name: "ordered before the 29th", Workspace: fixtures.DomBeirutID, Condition: segment(orderLast(moment("before", "2026-03-29"))), Matched: ids(fixtures.BeirutEveningID)},
		{Name: "ordered after the 28th", Workspace: fixtures.DomBeirutID, Condition: segment(orderLast(moment("after", "2026-03-28"))), Matched: ids(fixtures.BeirutMorningID)},
	}
	return slices.Concat(cases, orderLines(), propertyFilters(), unknownEngagement())
}

// orderLines is the cases of an Order test narrowed by a line filter (ADR 0162, ADR 0180) over the
// SegLines Workspaces: the filter holds on one line, a cancelled Order is in no measure, an Order with
// no lines holds no filter, a revenue is the whole net of the matching Orders, and a test of a key a
// line lacks fails whatever its operator (so its negation by a group holds).
func orderLines() []Case {
	and := func(entries ...any) conditiontree.Group { return group(conditiontree.And, false, entries...) }
	or := func(entries ...any) conditiontree.Group { return group(conditiontree.Or, false, entries...) }
	count := func(f conditiontree.Group) leaf { return withLine(orderCount("atLeast", 1, 0), f) }
	revenue := func(op, amount string, f conditiontree.Group) leaf {
		return withLine(orderRevenue(op, amount, "USD"), f)
	}
	last := func(days int, f conditiontree.Group) leaf { return withLine(orderLast(withinLast(days)), f) }
	one := func(ws int64, name string, l leaf, want ...int) Case {
		return Case{Name: name, Workspace: ws, Condition: segment(l), Matched: ids(want...)}
	}
	sku, attrs, none := int64(fixtures.SegLinesSkuID), int64(fixtures.SegLinesAttrsID), int64(fixtures.SegLinesNoneID)
	rev, lst := int64(fixtures.SegLinesRevenueID), int64(fixtures.SegLinesLastID)
	alice, skuAlice := fixtures.ContactSegLinesAttrsAliceID, fixtures.ContactSegLinesSkuAliceID
	return []Case{
		one(sku, "a line filter matches a live Order's line", count(and(lineText("sku", "eq", "Y"))), skuAlice),
		one(sku, "a cancelled Order is in no line filter's count", count(and(lineText("sku", "eq", "Z")))),
		one(attrs, "a line filter on the brand", count(and(lineText("brand", "eq", "Acme"))), alice),
		one(attrs, "a line filter on a prefix", count(and(lineText("category", "beginsWith", "Ha"))), alice),
		one(attrs, "a prefix is case sensitive", count(and(lineText("category", "beginsWith", "ha")))),
		one(attrs, "a contains is case insensitive", count(and(lineText("brand", "contains", "ACM"))), alice),
		one(attrs, "a line filter on a quantity", count(and(lineNumber("quantity", "gte", 3))), alice),
		one(attrs, "a quantity above every line", count(and(lineNumber("quantity", "gt", 3)))),
		one(attrs, "a price below one line", count(and(lineNumber("price", "lt", 10))), alice),
		one(attrs, "both tests must hold on one line", count(and(lineText("brand", "eq", "Acme"), lineNumber("price", "lt", 10)))),
		one(attrs, "either test may hold on its own line", count(or(lineText("brand", "eq", "Nope"), lineNumber("price", "lt", 10))), alice),
		one(attrs, "a key a line sets", count(and(linePresence("variant", "set"))), alice),
		one(attrs, "no line has a null key", count(and(linePresence("variant", "notSet")))),
		one(attrs, "a neq fails on a line without the key", count(and(lineText("variant", "neq", "XL")))),
		one(attrs, "a negated group holds on a line without the key", count(group(conditiontree.And, true, lineText("variant", "eq", "XL"))), alice),
		one(attrs, "a neq on a key every line sets", count(and(lineText("brand", "neq", "Acme"))), alice),
		one(none, "an empty filter holds for no Order without lines", count(and())),
		one(none, "a neq holds for no Order without lines", count(and(lineText("sku", "neq", "Y")))),
		one(none, "no Order holds a line, so at most none", withLine(orderCount("atMost", 0, 0), and(lineText("sku", "eq", "Y"))), fixtures.ContactSegLinesNoneAliceID),
		one(rev, "a revenue sums the whole Orders that hold the line", revenue("atLeast", "150.00", and(lineText("sku", "eq", "Y"))), fixtures.ContactSegLinesRevenueAliceID),
		one(rev, "a revenue above the Orders that hold the line", revenue("atLeast", "150.01", and(lineText("sku", "eq", "Y")))),
		one(rev, "an at most revenue of the matching Orders", revenue("atMost", "150.00", and(lineText("sku", "eq", "Y"))), fixtures.ContactSegLinesRevenueAliceID),
		one(rev, "an at most revenue below them", revenue("atMost", "149.99", and(lineText("sku", "eq", "Y")))),
		one(rev, "at most no revenue of no matching Order", revenue("atMost", "0.00", and(lineText("sku", "eq", "Nope"))), fixtures.ContactSegLinesRevenueAliceID),
		one(rev, "at least no revenue of no matching Order", revenue("atLeast", "0.00", and(lineText("sku", "eq", "Nope"))), fixtures.ContactSegLinesRevenueAliceID),
		one(rev, "the whole net revenue of every Order", orderRevenue("atLeast", "599.99", "USD"), fixtures.ContactSegLinesRevenueAliceID),
		one(rev, "above the whole net revenue", orderRevenue("atLeast", "600.00", "USD")),
		one(rev, "two matching Orders within four days", withLine(orderCount("atLeast", 2, 4), and(lineText("sku", "eq", "Y"))), fixtures.ContactSegLinesRevenueAliceID),
		one(rev, "three matching Orders within four days", withLine(orderCount("atLeast", 3, 4), and(lineText("sku", "eq", "Y")))),
		one(lst, "the last Order of a line within ten days", last(10, and(lineText("sku", "eq", "Y"))), fixtures.ContactSegLinesLastAliceID),
		one(lst, "the Order of a line is older than three days", last(3, and(lineText("sku", "eq", "Y")))),
		one(lst, "the last Order of another line within three days", last(3, and(lineText("sku", "eq", "Z"))), fixtures.ContactSegLinesLastAliceID),
	}
}

// propertyFilters is the cases of an Event test that filters the Events it counts by their properties
// (ADR 0153, ADR 0180) over Dunder's Events (fixtures/events.yml): a property the Event lacks, holds
// as JSON null or holds with another type fails its test, so a negation over it holds.
func propertyFilters() []Case {
	const survey = "survey_answered"
	pricing, blog, promo, archived := fixtures.DunderPricingClickerID, fixtures.DunderBlogClickerID, fixtures.DunderPromoClickerID, fixtures.DunderArchivedClickerID
	paid, pending, statusless := fixtures.DunderPaidBuyerID, fixtures.DunderPendingBuyerID, fixtures.DunderStatuslessBuyerID
	among := ids(pricing, blog, promo, archived, paid, pending, statusless)
	dunder := func(name string, l leaf, want ...int) Case {
		return Case{Name: name, Workspace: fixtures.DunderID, Condition: segment(l), Among: among, Matched: ids(want...)}
	}
	score := func(op string, v float64) leaf { return property("score", number(op, v)) }
	asked := func(op string, times, days int, entries ...any) leaf {
		return filtered(eventLeaf(survey, op, times, days), entries...)
	}
	return []Case{
		dunder("a number above a bound, not the same number as text", asked("atLeast", 1, 0, score("gt", 5)), pricing, paid, pending),
		dunder("a number above a bound within a week", asked("atLeast", 1, 7, score("gt", 5)), pricing, pending),
		dunder("no number above a bound", asked("atMost", 0, 0, score("gt", 5)), blog, promo, archived, statusless),
		dunder("a number at most a bound", asked("atLeast", 1, 0, score("lte", 4)), archived, paid),
		dunder("not a number above a bound: missing, null, text and below", asked("atLeast", 1, 0, group(conditiontree.And, true, score("gt", 5))), blog, promo, archived, paid, pending, statusless),
		dunder("a text equal to a value, case-sensitive", asked("atLeast", 1, 0, property("comment", text("eq", "great"))), promo),
		dunder("a text different from a value, not a missing or null one", asked("atLeast", 1, 0, property("comment", text("neq", "great"))), pricing, archived),
		dunder("a text containing a value, case-insensitive", asked("atLeast", 1, 0, property("comment", text("contains", "GREAT"))), pricing, promo, archived),
		dunder("a text beginning with a value, case-sensitive", asked("atLeast", 1, 0, property("comment", text("beginsWith", "Great"))), pricing),
		dunder("a property that is JSON null, not a missing one", asked("atLeast", 1, 0, property("comment", presence("notSet"))), blog),
		dunder("a property that is a text", asked("atLeast", 1, 0, property("comment", presence("set"))), pricing, promo, archived),
		dunder("a boolean property that is true, not the text", asked("atLeast", 1, 0, property("vip", boolean("isTrue"))), pricing),
		dunder("a boolean property that is false", asked("atLeast", 1, 0, property("vip", boolean("isFalse"))), archived),
		dunder("a property with a quote in its key", asked("atLeast", 1, 0, property(`say "hi"`, boolean("isTrue"))), pending),
		dunder("a list with an element that passes", asked("atLeast", 1, 0, property("tags", elements(property("", text("contains", "vip"))))), paid, pending),
		dunder("a list with an element that passes within a week", asked("atLeast", 1, 7, property("tags", elements(property("", text("contains", "vip"))))), pending),
		dunder("a list with an element equal to a value, not a text where a list is", asked("atLeast", 1, 0, property("tags", elements(property("", text("eq", "VIP"))))), paid),
		dunder("a list with an element that has a key", asked("atLeast", 1, 0, property("tags", elements(property("x", number("gt", 0))))), pending),
		dunder("a whole number past 2^53 above the bound beside it, as Postgres compares", filtered(eventLeaf("ledger_entry", "atLeast", 1, 0), property("balance", number("gt", 9007199254740992))), statusless),
		dunder("a whole number past 2^53 not at most the bound beside it", filtered(eventLeaf("ledger_entry", "atLeast", 1, 0), property("balance", number("lte", 9007199254740992)))),
		dunder("an event that passes one of two tests",
			asked("atLeast", 1, 0, group(conditiontree.Or, false, score("gt", 8), property("comment", text("eq", "great")))), pricing, promo, paid),
		dunder("at most one event that passes", asked("atMost", 1, 0, score("gt", 5)), pricing, blog, promo, archived, paid, pending, statusless),
		dunder("a click sent by a Broadcast", filtered(clickLeaf("email", "atLeast", 1, 0), sentBy("broadcast", fixtures.BroadcastDunderNewsletterID)), pricing, blog),
		dunder("a click sent by a Broadcast, of a link", filtered(clickLeaf("email", "atLeast", 1, 0),
			sentBy("broadcast", fixtures.BroadcastDunderNewsletterID), property("url", text("contains", "/pricing"))), pricing),
		dunder("a click of a link beginning with an address", filtered(clickLeaf("email", "atLeast", 1, 7),
			property("url", text("beginsWith", "https://dunder.test/pricing"))), pricing, promo, archived),
		dunder("an Order of a status", filtered(eventLeaf("order.completed", "atLeast", 1, 0), property("status", text("eq", "paid"))), paid),
		dunder("an Order of another status, not one with none", filtered(eventLeaf("order.completed", "atLeast", 1, 0), property("status", text("neq", "paid"))), pending),
		dunder("an Order not of a status", filtered(eventLeaf("order.completed", "atLeast", 1, 0), group(conditiontree.And, true, property("status", text("eq", "paid")))), pending, statusless),
		dunder("an Order of a total", filtered(eventLeaf("order.completed", "atLeast", 1, 0), property("total", number("gte", 80))), paid, pending),
	}
}

// unknownEngagement is the cases of an opens or clicks count of a Destination that is not tracked
// (ADR 0123), which stays unknown whatever answers the count.
func unknownEngagement() []Case {
	const opened = systemevent.EmailOpened
	rAnn, rBob, rCara := fixtures.MassiveRefusedAnnID, fixtures.MassiveRefusedBobID, fixtures.MassiveRefusedCaraID
	refused := func(name string, g conditiontree.Segment, matched, leftOut []int64) Case {
		return Case{Name: name, Workspace: fixtures.MassiveRefusedID, Condition: g, Among: ids(rAnn, rBob, rCara), Matched: matched, LeftOut: leftOut}
	}
	notOf := func(l leaf) conditiontree.Segment {
		return conditiontree.Segment{Group: group(conditiontree.And, false, group(conditiontree.And, true, l))}
	}
	aAnn, aBob, aCara := fixtures.MassiveAnnRefusedAnnID, fixtures.MassiveAnnRefusedBobID, fixtures.MassiveAnnRefusedCaraID
	tara, otis := fixtures.ContactTgOneDeniedTaraID, fixtures.ContactTgOneDeniedOtisID
	kim, cora := fixtures.KrustyRefusedKimID, fixtures.KrustyRefusedCoraID
	return []Case{
		refused("at most two opens, of refused addresses", segment(eventLeaf(opened, "atMost", 2, 90)), ids(rCara), ids(rAnn, rBob)),
		refused("no open, of refused addresses", segment(eventLeaf(opened, "atMost", 0, 90)), nil, ids(rAnn, rBob)),
		refused("not no open", notOf(eventLeaf(opened, "atMost", 0, 90)), ids(rCara), ids(rAnn, rBob)),
		refused("an open, of refused addresses", segment(eventLeaf(opened, "atLeast", 1, 90)), ids(rCara), ids(rAnn, rBob)),
		refused("not an open", notOf(eventLeaf(opened, "atLeast", 1, 90)), nil, ids(rAnn, rBob)),
		refused("no click, of refused addresses", segment(clickLeaf("email", "atMost", 0, 0)), ids(rCara), ids(rAnn, rBob)),
		{
			Name: "an OR decided by a known test", Workspace: fixtures.MassiveAnnRefusedID, Among: ids(aAnn, aBob, aCara),
			Condition: conditiontree.Segment{Group: group(conditiontree.Or, false, attribute("first_name", text("eq", "Ann")), eventLeaf(opened, "atLeast", 1, 0))},
			Matched:   ids(aAnn, aBob, aCara),
		},
		{
			Name: "an AND decided by a known test", Workspace: fixtures.MassiveAnnRefusedID, Among: ids(aAnn, aBob, aCara),
			Condition: segment(attribute("first_name", text("eq", "Bob")), eventLeaf(opened, "atLeast", 1, 0)),
			Matched:   ids(aBob),
		},
		{
			Name: "no Telegram click", Workspace: fixtures.TgOneDeniedID, Among: ids(tara, otis),
			Condition: segment(clickLeaf("telegram", "atMost", 0, 0)), Matched: ids(otis), LeftOut: ids(tara),
		},
		{
			Name: "no SMS click", Workspace: fixtures.KrustyRefusedID, Among: ids(kim, cora),
			Condition: segment(clickLeaf("sms", "atMost", 0, 0)), Matched: ids(cora), LeftOut: ids(kim),
		},
		{
			Name: "no open of a phone's Contacts", Workspace: fixtures.KrustyRefusedID, Among: ids(kim, cora),
			Condition: segment(eventLeaf(opened, "atMost", 0, 0)), Matched: ids(kim, cora),
		},
		{
			Name: "no open of Contacts with no address", Workspace: fixtures.TrackOffID, Among: ids(fixtures.TrackOffNinaID, fixtures.TrackOffNoelID),
			Condition: segment(eventLeaf(opened, "atMost", 0, 90)), Matched: ids(fixtures.TrackOffNinaID, fixtures.TrackOffNoelID),
		},
	}
}
