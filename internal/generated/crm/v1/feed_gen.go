// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:2c565ec17645bbfcabc4fd053077609f073dc6174c3abfb24f99d2e0da28c01b.
package crmv1

import (
	"bufio"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// CRMEvent is one data frame's typed event.
type CRMEvent interface{ isCRMEvent() }

func (ContactCreated) isCRMEvent() {}

func (ContactDeleted) isCRMEvent() {}

func (ContactMergedEvent) isCRMEvent() {}

func (ContactUpdated) isCRMEvent() {}

func (DealCreated) isCRMEvent() {}

func (DealDeleted) isCRMEvent() {}

func (DealUpdated) isCRMEvent() {}

func (SegmentMembershipCreated) isCRMEvent() {}

func (SegmentMembershipDeleted) isCRMEvent() {}

func (SegmentMembershipUpdated) isCRMEvent() {}

// Feed handlers run in frame order. A handler error ends the subscription.
// Cursor is the last fully handled frame ID. An empty cursor bootstraps a
// subscription. Take its opening checkpoint before loading the REST snapshot.
type Feed[E any] struct {
	Cursor       string
	OnEvent      func(context.Context, E, string) error
	OnCheckpoint func(context.Context, string) error
}

// decodeFeedEvent returns nil for a well-formed event of a future type.
func decodeFeedEvent(data []byte) (CRMEvent, error) {
	var tag struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &tag); err != nil {
		return nil, err
	}
	if tag.Type == "" {
		return nil, errors.New("feed data is missing its type")
	}
	var event CRMEvent
	var shape *feedShape
	switch tag.Type {
	case "crm.contact.created":
		event = new(ContactCreated)
		shape = feedShapes["ContactCreated"]
	case "crm.contact.deleted":
		event = new(ContactDeleted)
		shape = feedShapes["ContactDeleted"]
	case "crm.contact.merged":
		event = new(ContactMergedEvent)
		shape = feedShapes["ContactMergedEvent"]
	case "crm.contact.updated":
		event = new(ContactUpdated)
		shape = feedShapes["ContactUpdated"]
	case "crm.deal.created":
		event = new(DealCreated)
		shape = feedShapes["DealCreated"]
	case "crm.deal.deleted":
		event = new(DealDeleted)
		shape = feedShapes["DealDeleted"]
	case "crm.deal.updated":
		event = new(DealUpdated)
		shape = feedShapes["DealUpdated"]
	case "crm.segment_membership.created":
		event = new(SegmentMembershipCreated)
		shape = feedShapes["SegmentMembershipCreated"]
	case "crm.segment_membership.deleted":
		event = new(SegmentMembershipDeleted)
		shape = feedShapes["SegmentMembershipDeleted"]
	case "crm.segment_membership.updated":
		event = new(SegmentMembershipUpdated)
		shape = feedShapes["SegmentMembershipUpdated"]
	default:
		return nil, nil
	}
	if !shape.accepts(data) {
		return nil, errors.New("invalid event envelope or payload")
	}
	if err := json.Unmarshal(data, event); err != nil {
		return nil, err
	}
	return event, nil
}

// The generated shapes enforce wire presence and nullability before Go's
// decoder assigns zero values. Unknown object members remain forward compatible.
type feedShape struct {
	Ref        string                `json:"ref"`
	Types      []string              `json:"types"`
	Format     string                `json:"format"`
	Const      any                   `json:"const"`
	Required   []string              `json:"required"`
	Properties map[string]*feedShape `json:"properties"`
	Items      *feedShape            `json:"items"`
	Values     *feedShape            `json:"values"`
	Closed     bool                  `json:"closed"`
	OneOf      []*feedShape          `json:"one_of"`
	AnyOf      []*feedShape          `json:"any_of"`
	AllOf      []*feedShape          `json:"all_of"`
	Not        *feedShape            `json:"not"`
}

var (
	feedShapes  = feedShapeTable("{\"ContactCreated\":{\"types\":[\"object\"],\"required\":[\"id\",\"type\",\"timestamp\",\"organization_id\",\"data\"],\"properties\":{\"data\":{\"ref\":\"ContactSnapshot\"},\"id\":{\"types\":[\"string\"]},\"organization_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"timestamp\":{\"types\":[\"string\"],\"format\":\"date-time\"},\"type\":{\"types\":[\"string\"],\"const\":\"crm.contact.created\"}}},\"ContactDeleted\":{\"types\":[\"object\"],\"required\":[\"id\",\"type\",\"timestamp\",\"organization_id\",\"data\"],\"properties\":{\"data\":{\"ref\":\"FeedDeleted\"},\"id\":{\"types\":[\"string\"]},\"organization_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"timestamp\":{\"types\":[\"string\"],\"format\":\"date-time\"},\"type\":{\"types\":[\"string\"],\"const\":\"crm.contact.deleted\"}}},\"ContactKind\":{\"types\":[\"string\"]},\"ContactMergedEvent\":{\"types\":[\"object\"],\"required\":[\"id\",\"type\",\"timestamp\",\"organization_id\",\"data\"],\"properties\":{\"data\":{\"ref\":\"FeedMerged\"},\"id\":{\"types\":[\"string\"]},\"organization_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"timestamp\":{\"types\":[\"string\"],\"format\":\"date-time\"},\"type\":{\"types\":[\"string\"],\"const\":\"crm.contact.merged\"}}},\"ContactSnapshot\":{\"types\":[\"object\"],\"required\":[\"id\",\"revision\",\"kind\",\"is_archived\"],\"properties\":{\"id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"is_archived\":{\"types\":[\"boolean\"]},\"kind\":{\"ref\":\"ContactKind\"},\"merge_count\":{\"types\":[\"integer\"]},\"revision\":{\"types\":[\"integer\"]}}},\"ContactUpdated\":{\"types\":[\"object\"],\"required\":[\"id\",\"type\",\"timestamp\",\"organization_id\",\"data\"],\"properties\":{\"data\":{\"ref\":\"UpdatedContactSnapshot\"},\"id\":{\"types\":[\"string\"]},\"organization_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"timestamp\":{\"types\":[\"string\"],\"format\":\"date-time\"},\"type\":{\"types\":[\"string\"],\"const\":\"crm.contact.updated\"}}},\"DealCreated\":{\"types\":[\"object\"],\"required\":[\"id\",\"type\",\"timestamp\",\"organization_id\",\"data\"],\"properties\":{\"data\":{\"ref\":\"DealSnapshot\"},\"id\":{\"types\":[\"string\"]},\"organization_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"timestamp\":{\"types\":[\"string\"],\"format\":\"date-time\"},\"type\":{\"types\":[\"string\"],\"const\":\"crm.deal.created\"}}},\"DealDeleted\":{\"types\":[\"object\"],\"required\":[\"id\",\"type\",\"timestamp\",\"organization_id\",\"data\"],\"properties\":{\"data\":{\"ref\":\"FeedDeleted\"},\"id\":{\"types\":[\"string\"]},\"organization_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"timestamp\":{\"types\":[\"string\"],\"format\":\"date-time\"},\"type\":{\"types\":[\"string\"],\"const\":\"crm.deal.deleted\"}}},\"DealSnapshot\":{\"types\":[\"object\"],\"required\":[\"id\",\"revision\",\"pipeline_id\",\"stage_id\"],\"properties\":{\"id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"pipeline_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"revision\":{\"types\":[\"integer\"]},\"stage_id\":{\"types\":[\"string\"],\"format\":\"uuid\"}}},\"DealUpdated\":{\"types\":[\"object\"],\"required\":[\"id\",\"type\",\"timestamp\",\"organization_id\",\"data\"],\"properties\":{\"data\":{\"ref\":\"UpdatedDealSnapshot\"},\"id\":{\"types\":[\"string\"]},\"organization_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"timestamp\":{\"types\":[\"string\"],\"format\":\"date-time\"},\"type\":{\"types\":[\"string\"],\"const\":\"crm.deal.updated\"}}},\"FeedDeleted\":{\"types\":[\"object\"],\"required\":[\"id\",\"revision\"],\"properties\":{\"id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"revision\":{\"types\":[\"integer\"]}}},\"FeedMerged\":{\"types\":[\"object\"],\"required\":[\"id\",\"revision\"],\"properties\":{\"id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"merged_into_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"revision\":{\"types\":[\"integer\"]}}},\"PatchOp\":{\"one_of\":[{\"ref\":\"PatchOpAdd\"},{\"ref\":\"PatchOpRemove\"},{\"ref\":\"PatchOpReplace\"}]},\"PatchOpAdd\":{\"types\":[\"object\"],\"required\":[\"op\",\"path\",\"value\"],\"properties\":{\"op\":{\"types\":[\"string\"],\"const\":\"add\"},\"path\":{\"types\":[\"string\"],\"format\":\"json-pointer\"},\"value\":{}},\"closed\":true},\"PatchOpRemove\":{\"types\":[\"object\"],\"required\":[\"op\",\"path\"],\"properties\":{\"op\":{\"types\":[\"string\"],\"const\":\"remove\"},\"path\":{\"types\":[\"string\"],\"format\":\"json-pointer\"}},\"closed\":true},\"PatchOpReplace\":{\"types\":[\"object\"],\"required\":[\"op\",\"path\",\"value\"],\"properties\":{\"op\":{\"types\":[\"string\"],\"const\":\"replace\"},\"path\":{\"types\":[\"string\"],\"format\":\"json-pointer\"},\"value\":{}},\"closed\":true},\"SegmentMembershipCause\":{\"types\":[\"string\"]},\"SegmentMembershipCreated\":{\"types\":[\"object\"],\"required\":[\"id\",\"type\",\"timestamp\",\"organization_id\",\"data\"],\"properties\":{\"data\":{\"ref\":\"SegmentMembershipSnapshot\"},\"id\":{\"types\":[\"string\"]},\"organization_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"timestamp\":{\"types\":[\"string\"],\"format\":\"date-time\"},\"type\":{\"types\":[\"string\"],\"const\":\"crm.segment_membership.created\"}}},\"SegmentMembershipDeleted\":{\"types\":[\"object\"],\"required\":[\"id\",\"type\",\"timestamp\",\"organization_id\",\"data\"],\"properties\":{\"data\":{\"ref\":\"FeedDeleted\"},\"id\":{\"types\":[\"string\"]},\"organization_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"timestamp\":{\"types\":[\"string\"],\"format\":\"date-time\"},\"type\":{\"types\":[\"string\"],\"const\":\"crm.segment_membership.deleted\"}}},\"SegmentMembershipSnapshot\":{\"types\":[\"object\"],\"required\":[\"id\",\"segment_id\",\"contact_id\",\"source\",\"cause\",\"criteria_revision\",\"entered_at\",\"revision\"],\"properties\":{\"cause\":{\"ref\":\"SegmentMembershipCause\"},\"contact_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"criteria_revision\":{\"types\":[\"integer\"]},\"entered_at\":{\"types\":[\"string\"],\"format\":\"date-time\"},\"id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"revision\":{\"types\":[\"integer\"]},\"segment_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"source\":{\"ref\":\"SegmentMembershipSource\"}}},\"SegmentMembershipSource\":{\"types\":[\"string\"]},\"SegmentMembershipUpdated\":{\"types\":[\"object\"],\"required\":[\"id\",\"type\",\"timestamp\",\"organization_id\",\"data\"],\"properties\":{\"data\":{\"ref\":\"UpdatedSegmentMembershipSnapshot\"},\"id\":{\"types\":[\"string\"]},\"organization_id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"timestamp\":{\"types\":[\"string\"],\"format\":\"date-time\"},\"type\":{\"types\":[\"string\"],\"const\":\"crm.segment_membership.updated\"}}},\"UpdatedContactSnapshot\":{\"types\":[\"object\"],\"required\":[\"id\",\"base_revision\",\"revision\",\"patch\"],\"properties\":{\"base_revision\":{\"types\":[\"integer\"]},\"id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"object\":{\"ref\":\"ContactSnapshot\"},\"patch\":{\"types\":[\"array\"],\"items\":{\"ref\":\"PatchOp\"}},\"revision\":{\"types\":[\"integer\"]}}},\"UpdatedDealSnapshot\":{\"types\":[\"object\"],\"required\":[\"id\",\"base_revision\",\"revision\",\"patch\"],\"properties\":{\"base_revision\":{\"types\":[\"integer\"]},\"id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"object\":{\"ref\":\"DealSnapshot\"},\"patch\":{\"types\":[\"array\"],\"items\":{\"ref\":\"PatchOp\"}},\"revision\":{\"types\":[\"integer\"]}}},\"UpdatedSegmentMembershipSnapshot\":{\"types\":[\"object\"],\"required\":[\"id\",\"base_revision\",\"revision\",\"patch\"],\"properties\":{\"base_revision\":{\"types\":[\"integer\"]},\"id\":{\"types\":[\"string\"],\"format\":\"uuid\"},\"object\":{\"ref\":\"SegmentMembershipSnapshot\"},\"patch\":{\"types\":[\"array\"],\"items\":{\"ref\":\"PatchOp\"}},\"revision\":{\"types\":[\"integer\"]}}}}")
	feedUUID    = regexp.MustCompile(`(?i)^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	feedPointer = regexp.MustCompile(`^(?:/([^~/]|~[01])*)*$`)
)

func feedShapeTable(data string) map[string]*feedShape {
	var table map[string]*feedShape
	if err := json.Unmarshal([]byte(data), &table); err != nil {
		panic(err) // The generator serialized this table.
	}
	return table
}

func (s *feedShape) accepts(raw jsontext.Value) bool {
	if s == nil {
		return false
	}
	if s.Ref != "" && !feedShapes[s.Ref].accepts(raw) {
		return false
	}
	if len(s.Types) > 0 && !slices.ContainsFunc(s.Types, func(name string) bool {
		return feedTypeMatches(name, raw)
	}) {
		return false
	}
	if s.Const != nil {
		var value any
		if json.Unmarshal(raw, &value) != nil || !reflect.DeepEqual(s.Const, value) {
			return false
		}
	}
	if s.Format != "" && !feedFormatMatches(s.Format, raw) {
		return false
	}
	matches := func(branch *feedShape) bool { return branch.accepts(raw) }
	if (len(s.AnyOf) > 0 && !slices.ContainsFunc(s.AnyOf, matches)) ||
		slices.ContainsFunc(s.AllOf, func(branch *feedShape) bool { return !matches(branch) }) ||
		s.Not != nil && matches(s.Not) {
		return false
	}
	if len(s.OneOf) > 0 {
		count := 0
		for _, branch := range s.OneOf {
			if matches(branch) {
				count++
			}
		}
		if count != 1 {
			return false
		}
	}
	switch raw.Kind() {
	case '{':
		return s.acceptsObject(raw)
	case '[':
		if s.Items != nil {
			var items []jsontext.Value
			return json.Unmarshal(raw, &items) == nil &&
				!slices.ContainsFunc(items, func(item jsontext.Value) bool { return !s.Items.accepts(item) })
		}
	}
	return true
}

func (s *feedShape) acceptsObject(raw jsontext.Value) bool {
	if len(s.Properties) == 0 && len(s.Required) == 0 && !s.Closed && s.Values == nil {
		return true
	}
	var object map[string]jsontext.Value
	if json.Unmarshal(raw, &object) != nil {
		return false
	}
	for _, name := range s.Required {
		if _, ok := object[name]; !ok {
			return false
		}
	}
	for name, value := range object {
		if field, ok := s.Properties[name]; ok {
			if !field.accepts(value) {
				return false
			}
		} else if s.Closed || s.Values != nil && !s.Values.accepts(value) {
			return false
		}
	}
	return true
}

func feedTypeMatches(name string, raw jsontext.Value) bool {
	kind := raw.Kind()
	switch name {
	case "object":
		return kind == '{'
	case "array":
		return kind == '['
	case "string":
		return kind == '"'
	case "boolean":
		return kind == 't' || kind == 'f'
	case "null":
		return kind == 'n'
	case "number":
		return kind == '0'
	case "integer":
		var number float64
		return kind == '0' && json.Unmarshal(raw, &number) == nil && math.Trunc(number) == number
	default:
		return false
	}
}

func feedFormatMatches(format string, raw jsontext.Value) bool {
	if raw.Kind() != '"' {
		return true
	}
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return false
	}
	switch format {
	case "uuid":
		return feedUUID.MatchString(value)
	case "json-pointer":
		return feedPointer.MatchString(value)
	case "date-time":
		_, err := time.Parse(time.RFC3339, value)
		return err == nil
	default:
		return true
	}
}

func subscribeFeed(ctx context.Context, c *Client, method, path string, query url.Values, feed Feed[CRMEvent], opts []RequestOption) error {
	if feed.OnEvent == nil {
		return errors.New("feed subscription requires OnEvent")
	}
	target := c.baseURL + path + "?" + query.Encode()
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		result := c.readFeed(ctx, method, target, &feed, opts)
		if err := ctx.Err(); err != nil {
			return err
		}
		if !result.retry {
			return result.err
		}
		if result.handled {
			attempt = 0
		}
		window := min(time.Second<<min(attempt, 5), 30*time.Second)
		delay := max(result.retryAfter, window/2+rand.N(window/2))
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

type feedResult struct {
	err            error
	retry, handled bool
	retryAfter     time.Duration
}

func feedProblem(err error, status int, inStream bool) feedResult {
	var protocol *ProtocolError
	if errors.As(err, &protocol) {
		return feedResult{err: err}
	}
	result := feedResult{err: err, retry: status == http.StatusTooManyRequests || status >= http.StatusInternalServerError || inStream && status == http.StatusUnauthorized}
	var problem *Problem
	if errors.As(err, &problem) {
		if status == http.StatusTooManyRequests {
			result.retry = problem.Retryable
		}
		result.retryAfter = time.Duration(problem.RetryAfterMS) * time.Millisecond
		result.retry = (result.retry || inStream && problem.Retryable) && problem.Code != "FEED_RESYNC_REQUIRED"
	}
	return result
}

const feedIdleTimeout = time.Minute

// The watchdog covers waiting for headers and each socket read. Time spent
// in a handler does not count. Keep-alive comments count as received bytes.
type feedReader struct {
	reader io.Reader
	cancel context.CancelFunc
}

func (r feedReader) Read(p []byte) (int, error) {
	timer := time.AfterFunc(feedIdleTimeout, r.cancel)
	defer timer.Stop()
	return r.reader.Read(p)
}

func (c *Client) readFeed(ctx context.Context, method, target string, feed *Feed[CRMEvent], opts []RequestOption) feedResult {
	conn, cancel := context.WithCancel(ctx)
	defer cancel()
	req, err := http.NewRequestWithContext(conn, method, target, nil)
	if err != nil {
		return feedResult{err: err}
	}
	for _, opt := range opts {
		if opt != nil {
			opt(req)
		}
	}
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Del("Last-Event-ID")
	if feed.Cursor != "" {
		req.Header.Set("Last-Event-ID", feed.Cursor)
	}
	timer := time.AfterFunc(feedIdleTimeout, cancel)
	resp, err := c.doer.Do(req)
	if !timer.Stop() {
		cancel()
		if resp != nil {
			resp.Body.Close()
		}
		return feedResult{err: context.DeadlineExceeded, retry: true}
	}
	if err != nil {
		return feedResult{err: err, retry: true}
	}
	defer resp.Body.Close()
	reader := feedReader{resp.Body, cancel}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, err := io.ReadAll(io.LimitReader(reader, MaxResponseBytes+1))
		if err != nil {
			return feedResult{err: err, retry: true}
		}
		result := feedProblem(decodeResponse(resp.StatusCode, resp.Header, data, nil), resp.StatusCode, false)
		hint := resp.Header.Get("Retry-After")
		if seconds, err := strconv.ParseInt(hint, 10, 32); err == nil {
			result.retryAfter = max(result.retryAfter, time.Duration(seconds)*time.Second)
		} else if at, err := http.ParseTime(hint); err == nil {
			result.retryAfter = max(result.retryAfter, time.Until(at))
		}
		return result
	}
	if resp.StatusCode != http.StatusOK || mediaType(resp.Header.Get("Content-Type")) != "text/event-stream" {
		return feedResult{err: &ProtocolError{HTTPStatus: resp.StatusCode, Reason: "expected a 200 text/event-stream response"}}
	}
	return consumeFeed(ctx, reader, feed)
}

func consumeFeed(ctx context.Context, reader io.Reader, feed *Feed[CRMEvent]) feedResult {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), MaxResponseBytes)
	var kind, cursor string
	var data []byte
	handled := false
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return feedResult{err: err}
		}
		line := scanner.Text()
		if line != "" {
			field, value, _ := strings.Cut(line, ":")
			value = strings.TrimPrefix(value, " ")
			switch field {
			case "id":
				cursor = value
			case "event":
				kind = value
			case "data":
				if len(data)+len(value)+1 > MaxResponseBytes {
					return feedResult{err: errors.New("feed frame exceeds MaxResponseBytes")}
				}
				data = append(data, value...)
				data = append(data, '\n')
			}
			continue
		}
		if kind == "error" {
			var frame struct {
				Problem
				Retryable *bool `json:"retryable"`
			}
			problem := &frame.Problem
			if err := json.Unmarshal(data, &frame); err != nil || problem.Status < 400 || problem.Status > 599 ||
				problem.Code == "" || problem.Type == "" || problem.Title == "" || frame.Retryable == nil {
				return feedResult{err: &ProtocolError{Reason: "invalid feed problem", Err: err}}
			}
			problem.Retryable = *frame.Retryable
			result := feedProblem(problem, problem.Status, true)
			result.handled = handled
			return result
		}
		if cursor != "" && (kind == "checkpoint" || kind == "data") {
			var event CRMEvent
			var err error
			if kind == "data" {
				event, err = decodeFeedEvent(data)
				if err != nil {
					return feedResult{err: &ProtocolError{Reason: "invalid feed event", Err: err}}
				}
			}
			if event != nil {
				err = feed.OnEvent(ctx, event, cursor)
			} else if feed.OnCheckpoint != nil {
				err = feed.OnCheckpoint(ctx, cursor)
			}
			if err != nil {
				return feedResult{err: err}
			}
			feed.Cursor = cursor
			handled = true
		}
		kind, cursor, data = "", "", data[:0]
	}
	err := scanner.Err()
	return feedResult{err: err, retry: !errors.Is(err, bufio.ErrTooLong), handled: handled}
}
