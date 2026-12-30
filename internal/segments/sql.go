package segments

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const maxDepth = 10

type Scope int

const (
	Everyone Scope = iota
	Contact
	Run
	Pairs
	Pair
)

var comparisons = map[string]string{
	"eq":  "=",
	"gt":  ">",
	"gte": ">=",
	"lt":  "<",
	"lte": "<=",
}

var dateRanges = map[string]string{
	"in_last_days":       "BETWEEN now() - make_interval(days => %s::int) AND now()",
	"in_next_days":       "BETWEEN now() AND now() + make_interval(days => %s::int)",
	"more_than_days_ago": "< now() - make_interval(days => %s::int)",
	"before":             "< %s::timestamptz",
	"after":              ">= %s::timestamptz",
}

var messageStates = map[string]string{
	"sent":      "m.sent_at",
	"delivered": "m.delivered_at",
	"opened":    "m.opened_at",
	"clicked":   "m.clicked_at",
}

func Placeholder(n int) string { return fmt.Sprintf("$%d", n) }

type compiler struct {
	args     []any
	scope    Scope
	inObject bool
}

func (c *compiler) arg(v any) string {
	c.args = append(c.args, v)
	return Placeholder(len(c.args))
}

func (c *compiler) condition(in Condition, depth int) (string, error) {
	if err := c.check(in, depth); err != nil {
		return "", err
	}

	sql, err := c.expression(in, depth)
	if err != nil {
		return "", err
	}

	return "(" + sql + ")", nil
}

func (c *compiler) check(in Condition, depth int) error {
	if depth > maxDepth {
		return fmt.Errorf("conditions are nested more than %d levels", maxDepth)
	}

	if c.inObject && (in.Segment != "" || in.Message != nil || in.Device != nil || in.Object != nil) {
		return errors.New("segment, message, device and object cannot be used in the conditions of an object")
	}

	if !c.inObject && in.Related != nil {
		return errors.New("relationship can only be used in the conditions of an object")
	}

	if !ExactlyOne(
		len(in.And) > 0,
		len(in.Or) > 0,
		in.Not != nil,
		in.Attribute != nil,
		in.Event != nil,
		in.saved != nil,
		in.manual != nil,
		in.Message != nil,
		in.Device != nil,
		in.Object != nil,
		in.Related != nil,
	) {
		return errors.New("a condition needs exactly one of and, or, not, attribute, event, segment, message, device, object and relationship")
	}

	return nil
}

func (c *compiler) expression(in Condition, depth int) (string, error) {
	switch {
	case len(in.And) > 0:
		return c.group(in.And, " AND ", depth)
	case len(in.Or) > 0:
		return c.group(in.Or, " OR ", depth)
	case in.Not != nil:
		sql, err := c.condition(*in.Not, depth+1)
		return "NOT " + sql, err
	case in.Attribute != nil:
		return c.filter(*in.Attribute, c.attribute(in.Attribute.Name))
	case in.Event != nil:
		return c.event(*in.Event)
	case in.saved != nil:
		return c.condition(*in.saved, 1)
	case in.manual != nil:
		return "c.id IN (SELECT contact_id FROM segment_contacts WHERE segment_id = " + c.arg(*in.manual) + "::bigint)", nil
	case in.Message != nil:
		return c.message(*in.Message)
	case in.Device != nil:
		return c.device(*in.Device)
	case in.Object != nil:
		return c.object(*in.Object, depth)
	default:
		return c.filter(*in.Related, "(l.attributes -> "+c.arg(in.Related.Name)+"::text)")
	}
}

func (c *compiler) group(children []Condition, operator string, depth int) (string, error) {
	parts := make([]string, len(children))
	for i, child := range children {
		sql, err := c.condition(child, depth+1)
		if err != nil {
			return "", err
		}

		parts[i] = sql
	}

	return strings.Join(parts, operator), nil
}

func (c *compiler) attribute(name string) string {
	if c.inObject {
		if name == "created_at" {
			return "to_jsonb(o.created_at)"
		}

		return "(o.attributes -> " + c.arg(name) + "::text)"
	}

	switch name {
	case "email", "phone", "locale", "created_at":
		return "to_jsonb(c." + name + ")"
	}

	return "(c.attributes -> " + c.arg(name) + "::text)"
}

func (c *compiler) filter(f Filter, field string) (string, error) {
	if f.Name == "" {
		return "", errors.New("a condition has no name")
	}

	switch f.Operator {
	case "exists":
		return "coalesce(" + field + " <> 'null', false)", nil
	case "contains":
		return c.contains(f, field)
	case "in":
		return c.oneOf(f, field)
	case "in_last_days", "in_next_days", "more_than_days_ago":
		days, ok := f.Value.(float64)
		if !ok || days < 1 || days > 3650 {
			return "", fmt.Errorf("%s: %s needs a number from 1 to 3650", f.Name, f.Operator)
		}

		return c.date(f.Operator, field, int(days)), nil
	case "before", "after":
		at, err := parseTime(f.Value)
		if err != nil {
			return "", fmt.Errorf("%s: %s needs a date like 2026-01-31 or a time in ISO 8601", f.Name, f.Operator)
		}

		return c.date(f.Operator, field, at), nil
	}

	return c.compare(f, field)
}

func (c *compiler) contains(f Filter, field string) (string, error) {
	part, ok := f.Value.(string)
	if !ok || part == "" {
		return "", fmt.Errorf("%s: contains needs a text value", f.Name)
	}

	return "coalesce(strpos(lower(" + asText(field) + "), lower(" + c.arg(part) + "::text)) > 0, false)", nil
}

func (c *compiler) oneOf(f Filter, field string) (string, error) {
	list, ok := f.Value.([]any)
	if !ok || len(list) == 0 || len(list) > 1000 {
		return "", fmt.Errorf("%s: in needs a list of 1 to 1000 values", f.Name)
	}

	raw, err := json.Marshal(list)
	if err != nil {
		return "", err
	}

	return "coalesce(" + field + " IN (SELECT jsonb_array_elements(" + c.arg(string(raw)) + "::jsonb)), false)", nil
}

func (c *compiler) date(operator, field string, value any) string {
	text := asText(field)
	matches := fmt.Sprintf(dateRanges[operator], c.arg(value))
	return "CASE WHEN pg_input_is_valid(" + text + ", 'timestamptz') THEN " + text + "::timestamptz " + matches + " ELSE false END"
}

func (c *compiler) compare(f Filter, field string) (string, error) {
	operator, ok := comparisons[f.Operator]
	if !ok {
		return "", fmt.Errorf("%s: unknown operator %q", f.Name, f.Operator)
	}

	switch f.Value.(type) {
	case string, float64, bool:
	default:
		return "", fmt.Errorf("%s: %s needs a text, a number or a boolean", f.Name, f.Operator)
	}

	raw, err := json.Marshal(f.Value)
	if err != nil {
		return "", err
	}

	value := c.arg(string(raw)) + "::jsonb"
	sameType := "jsonb_typeof(" + field + ") = jsonb_typeof(" + value + ")"
	return "coalesce(" + sameType + " AND " + field + " " + operator + " " + value + ", false)", nil
}

func asText(field string) string { return "(" + field + " #>> '{}')" }

func parseTime(value any) (time.Time, error) {
	text, _ := value.(string)
	if at, err := time.Parse(time.DateOnly, text); err == nil {
		return at, nil
	}

	return time.Parse(time.RFC3339, text)
}

func (c *compiler) event(e EventFilter) (string, error) {
	if e.Name == "" {
		return "", errors.New("the event is missing")
	}

	if c.scope != Run && (e.SinceStart || len(e.Same) > 0) {
		return "", fmt.Errorf("%s: since_start and same are only for journeys", e.Name)
	}

	where := []string{"e.name = " + c.arg(e.Name) + "::text"}
	if e.InLastDays > 0 {
		where = append(where, "e.occurred_at > now() - make_interval(days => "+c.arg(e.InLastDays)+"::int)")
	}

	if e.Only != nil {
		where = append(where, "e.id = "+c.arg(*e.Only)+"::bigint")
	}

	if e.SinceStart {
		where = append(where, "e.id IS DISTINCT FROM r.event_id", "e.occurred_at >= coalesce(t.occurred_at, r.entered_at)")
	}

	if e.After != "" {
		at := messageStates[e.After]
		where = append(where, "EXISTS (SELECT 1 FROM messages m WHERE m.journey_run_id = r.id AND e.occurred_at >= "+at+
			" AND e.occurred_at < "+at+" + make_interval(days => "+c.arg(e.AfterDays)+"::int))")
	}

	for _, name := range e.Same {
		field := c.arg(name) + "::text"
		where = append(
			where,
			"jsonb_typeof(t.data -> "+field+") IN ('string', 'number', 'boolean')",
			"e.data -> "+field+" = t.data -> "+field,
		)
	}

	for _, f := range e.Where {
		sql, err := c.filter(f, "(e.data -> "+c.arg(f.Name)+"::text)")
		if err != nil {
			return "", err
		}

		where = append(where, sql)
	}

	rows := relatedRows{
		name:    e.Name,
		from:    "events e",
		key:     "e.contact_id",
		owner:   "c.id",
		where:   where,
		atLeast: e.AtLeast,
		atMost:  e.AtMost,
	}
	if c.inObject {
		rows.key = "e.object_id"
		rows.owner = "o.id"
	}

	return c.exists(rows)
}

func (c *compiler) message(m MessageFilter) (string, error) {
	at, ok := messageStates[m.Did]
	if !ok {
		return "", fmt.Errorf("unknown message state %q", m.Did)
	}

	if m.Step != "" && c.scope != Run {
		return "", errors.New("step is only for journeys")
	}

	where := []string{"m.contact_id = c.id", at + " IS NOT NULL"}
	if m.Type != "" {
		where = append(where, "m.type = "+c.arg(m.Type)+"::text")
	}

	if m.InLastDays > 0 {
		where = append(where, at+" > now() - make_interval(days => "+c.arg(m.InLastDays)+"::int)")
	}

	if m.SameRun {
		where = append(where, "m.journey_run_id = r.id")
	}

	if m.Step != "" {
		where = append(where, "m.journey_run_id = r.id", "m.journey_step = "+c.arg(m.Step)+"::text")
	}

	return "EXISTS (SELECT 1 FROM messages m WHERE " + strings.Join(where, " AND ") + ")", nil
}

func (c *compiler) device(d DeviceFilter) (string, error) {
	where := []string{"true"}
	if d.Platform != "" {
		where = append(where, "d.platform = "+c.arg(d.Platform)+"::text")
	}

	if d.InLastDays > 0 {
		where = append(where, "d.seen_at > now() - make_interval(days => "+c.arg(d.InLastDays)+"::int)")
	}

	return c.exists(relatedRows{
		name:  "device",
		from:  "devices d",
		key:   "d.contact_id",
		owner: "c.id",
		where: where,
	})
}

func (c *compiler) object(o ObjectFilter, depth int) (string, error) {
	if o.Type == "" {
		return "", errors.New("the object type is missing")
	}

	if o.Current {
		return c.currentObject(o, depth)
	}

	where := []string{"o.type = " + c.arg(o.Type) + "::text"}
	if o.Conditions != nil {
		sql, err := c.objectCondition(*o.Conditions, depth+1)
		if err != nil {
			return "", err
		}

		where = append(where, sql)
	}

	return c.exists(relatedRows{
		name:    o.Type,
		from:    "relationships l JOIN objects o ON o.id = l.object_id",
		key:     "l.contact_id",
		owner:   "c.id",
		where:   where,
		atLeast: o.AtLeast,
		atMost:  o.AtMost,
	})
}

func (c *compiler) currentObject(o ObjectFilter, depth int) (string, error) {
	if c.scope != Run && c.scope != Pairs && c.scope != Pair {
		return "", errors.New("current is only for journeys with an object")
	}

	if o.AtLeast > 1 || o.AtMost > 0 {
		return "", errors.New("current cannot be used with at_least and at_most")
	}

	related := "l.contact_id IS NOT NULL"
	if o.Conditions == nil {
		return related, nil
	}

	sql, err := c.objectCondition(*o.Conditions, depth+1)
	return related + " AND " + sql, err
}

func (c *compiler) objectCondition(in Condition, depth int) (string, error) {
	c.inObject = true
	defer func() { c.inObject = false }()
	return c.condition(in, depth)
}

type relatedRows struct {
	name    string
	from    string
	key     string
	owner   string
	where   []string
	atLeast int
	atMost  int
}

func (c *compiler) exists(rows relatedRows) (string, error) {
	atLeast := max(rows.atLeast, 1)
	if rows.atMost > 0 && rows.atMost < atLeast {
		return "", fmt.Errorf("%s: at_most is lower than at_least", rows.name)
	}

	having := ""
	if atLeast > 1 || rows.atMost > 0 {
		having = " GROUP BY " + rows.key + " HAVING count(*) >= " + c.arg(atLeast) + "::int"
	}

	if rows.atMost > 0 {
		having += " AND count(*) <= " + c.arg(rows.atMost) + "::int"
	}

	where := strings.Join(rows.where, " AND ")
	if c.scope == Everyone || c.scope == Pairs {
		return "EXISTS (SELECT 1 FROM (SELECT " + rows.key + " AS id FROM " + rows.from + " WHERE " + where + having + ") x WHERE x.id = " + rows.owner + ")", nil
	}

	return "EXISTS (SELECT 1 FROM " + rows.from + " WHERE " + rows.key + " = " + rows.owner + " AND " + where + having + ")", nil
}
