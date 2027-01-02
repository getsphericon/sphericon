package main

import (
	"encoding/json"

	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

type leaf = map[string]any

// testCase is one Condition, as the contract stores it.
type testCase struct {
	name, about string
	condition   conditiontree.Segment
}

func groupOf(not bool, entries ...any) conditiontree.Group {
	raw := make([]json.RawMessage, len(entries))
	for i, e := range entries {
		b, err := json.Marshal(e)
		if err != nil {
			panic(err)
		}
		raw[i] = b
	}
	return conditiontree.Group{Kind: conditiontree.KindGroup, Combinator: conditiontree.And, Not: not, Entries: raw}
}

// event is a test of an Event: days 0 is all time, and filter the tests of its properties.
func event(action, op string, times, days int, filter ...any) leaf {
	l := leaf{"kind": "event", "selection": leaf{"kind": "customer", "action": action}, "operator": op, "times": times}
	switch action {
	case "email.opened":
		l["selection"] = leaf{"kind": "system", "action": action, "channels": []string{"email"}}
	case "message.clicked":
		l["selection"] = leaf{"kind": "system", "action": action, "channels": []string{"email"}}
	}
	if days > 0 {
		l["withinDays"] = days
	}
	if len(filter) > 0 {
		l["filter"] = groupOf(false, filter...)
	}
	return l
}

func property(key string, test leaf) leaf {
	l := leaf{"kind": "property", "test": test}
	if key != "" {
		l["key"] = key
	}
	return l
}

func textIs(op, value string) leaf       { return leaf{"kind": "text", "operator": op, "value": value} }
func numberIs(op string, v float64) leaf { return leaf{"kind": "number", "operator": op, "value": v} }
func hasElement(entries ...any) leaf {
	return leaf{"kind": "list", "filter": groupOf(false, entries...)}
}
func attribute(name string, test leaf) leaf {
	return leaf{"kind": "attribute", "attribute": name, "test": test}
}

func order(test leaf, line ...any) leaf {
	if len(line) > 0 {
		test["line"] = groupOf(false, line...)
	}
	return leaf{"kind": "order", "test": test}
}

func orderCount(op string, times, days int) leaf {
	t := leaf{"measure": "count", "operator": op, "times": times}
	if days > 0 {
		t["withinDays"] = days
	}
	return t
}

func revenue(op, amount string, days int) leaf {
	t := leaf{"measure": "revenue", "operator": op, "amount": amount, "currency": "USD"}
	if days > 0 {
		t["withinDays"] = days
	}
	return t
}

func last(when leaf) leaf { return leaf{"measure": "last", "when": when} }

func cases() []testCase {
	var all []testCase
	add := func(name, about string, entries ...any) {
		all = append(all, testCase{name, about, conditiontree.Segment{Group: groupOf(false, entries...)}})
	}
	url := property("url", textIs("contains", "/pricing"))
	shoes := property("category", textIs("eq", "Shoes"))
	add("event.rare", "webinar_attended at least once", event("webinar_attended", "atLeast", 1, 0))
	add("event.some", "plan_upgraded at least once", event("plan_upgraded", "atLeast", 1, 0))
	add("event.common", "page_view at least once", event("page_view", "atLeast", 1, 0))
	add("event.common.30d", "page_view at least once in 30 days", event("page_view", "atLeast", 1, 30))
	add("event.5times", "page_view at least 5 times", event("page_view", "atLeast", 5, 0))
	add("event.3times.90d", "page_view at least 3 times in 90 days", event("page_view", "atLeast", 3, 90))
	add("event.not.common", "page_view never", event("page_view", "atMost", 0, 0))
	add("event.not.rare", "webinar_attended never", event("webinar_attended", "atMost", 0, 0))
	add("event.atmost.90d", "page_view at most twice in 90 days", event("page_view", "atMost", 2, 90))
	add("filter.text", "product_viewed of a category", event("product_viewed", "atLeast", 1, 0, shoes))
	add("filter.number", "product_viewed of a price of 400 or more", event("product_viewed", "atLeast", 1, 0, property("price", numberIs("gte", 400))))
	add("filter.contains", "page_view of an address with /pricing", event("page_view", "atLeast", 1, 0, url))
	add("filter.contains.30d", "the same in 30 days", event("page_view", "atLeast", 1, 30, url))
	add("filter.list", "added_to_cart with a label", event("added_to_cart", "atLeast", 1, 0, property("labels", hasElement(property("", textIs("eq", "vip"))))))
	add("filter.two.90d", "product_viewed of a category and a price, twice in 90 days", event("product_viewed", "atLeast", 2, 90, shoes, property("price", numberIs("gt", 50))))
	add("filter.not", "never page_view of an address with /pricing", event("page_view", "atMost", 0, 0, url))
	add("opened.90d", "email.opened at least once in 90 days", event("email.opened", "atLeast", 1, 90))
	add("opened.not.90d", "email.opened never in 90 days", event("email.opened", "atMost", 0, 90))
	add("clicked.filter", "message.clicked on email of an address with sale", event("message.clicked", "atLeast", 1, 0, property("url", textIs("contains", "sale"))))
	add("combined", "page_view in 30 days, no order.completed, in the US", event("page_view", "atLeast", 1, 30), event("order.completed", "atMost", 0, 0), attribute("country", textIs("eq", "US")))
	add("order.count", "at least one Order", order(orderCount("atLeast", 1, 0)))
	add("order.count.365d", "at least 2 Orders in 365 days", order(orderCount("atLeast", 2, 365)))
	add("order.not.90d", "no Order in 90 days", order(orderCount("atMost", 0, 90)))
	add("order.revenue", "a revenue of 500 USD or more", order(revenue("atLeast", "500.00", 0)))
	add("order.revenue.atmost", "a revenue of 100 USD or less in 365 days", order(revenue("atMost", "100.00", 365)))
	add("order.last.30d", "the last Order in 30 days", order(last(leaf{"kind": "withinLast", "days": 30})))
	add("order.last.before", "the last Order before 2026-06-01", order(last(leaf{"kind": "moment", "operator": "before", "day": "2026-06-01"})))
	brand := property("brand", textIs("eq", "Acme"))
	add("order.line", "an Order with a line of a brand", order(orderCount("atLeast", 1, 0), brand))
	add("order.line.two", "an Order with a line of a category and a price", order(orderCount("atLeast", 1, 0), property("category", textIs("eq", "Hats")), property("price", numberIs("gt", 150))))
	add("order.revenue.line", "a revenue of 200 USD of Orders with a line of a brand", order(revenue("atLeast", "200.00", 0), brand))
	return all
}
