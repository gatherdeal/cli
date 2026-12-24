// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:069dfaca5f98e586ac3d7c9c5938d708010783796f01dc1d766f7dd1cd61189d.
package crmv1

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// FetchSegmentSnapshots calls GET /v1/segment-snapshots (crm.segment_snapshots.list).
//
// FetchSegmentSnapshots lists the snapshots of the organization's segments.
func (c *Client) FetchSegmentSnapshots(ctx context.Context, input *FetchSegmentSnapshotsInput, opts ...RequestOption) (*FetchSegmentSnapshotsOutput, error) {
	var out FetchSegmentSnapshotsOutput
	if err := c.callFetchSegmentSnapshots(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchSegmentSnapshots(ctx context.Context, input *FetchSegmentSnapshotsInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/segment-snapshots"
	q := url.Values{}
	if input != nil {
		if input.Page != 0 {
			q.Set("page", strconv.FormatInt(int64(input.Page), 10))
		}
		if input.PageSize != 0 {
			q.Set("limit", strconv.FormatInt(int64(input.PageSize), 10))
		}
		if input.After != "" {
			q.Set("after", input.After)
		}
		if input.Before != "" {
			q.Set("before", input.Before)
		}
		if input.Total != "" {
			q.Set("total", string(input.Total))
		}
		if input.SegmentID != "" {
			q.Set("segment_id", input.SegmentID)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchSegmentSnapshotsAll walks forward through every page of FetchSegmentSnapshots with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchSegmentSnapshotsAll(ctx context.Context, input *FetchSegmentSnapshotsInput, opts ...RequestOption) iter.Seq2[SegmentSnapshot, error] {
	return func(yield func(SegmentSnapshot, error) bool) {
		var zero SegmentSnapshot
		var in FetchSegmentSnapshotsInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchSegmentSnapshotsAll: before is not supported; the iterator walks forward only"))
			return
		}
		in.Page = 0
		in.Total = "none"
		if in.PageSize == 0 {
			in.PageSize = 100
		}
		seen := map[string]struct{}{}
		for {
			if err := ctx.Err(); err != nil {
				yield(zero, err)
				return
			}
			out, err := c.FetchSegmentSnapshots(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Snapshots
			if page == nil {
				yield(zero, errors.New("FetchSegmentSnapshotsAll: response has no page"))
				return
			}
			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}
			if !page.HasNextPage {
				return
			}
			if page.NextCursor == "" {
				yield(zero, errors.New("FetchSegmentSnapshotsAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchSegmentSnapshotsAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateSegmentSnapshot calls POST /v1/segment-snapshots (crm.segment_snapshots.create).
//
// Freezes the current members of a segment and returns the snapshot ID.
// A dynamic segment is frozen from its criteria and consent as they match now,
// and one whose criteria no longer apply answers CRM_SEGMENT_INVALID. The
// snapshot builds in the background; read its members once its state is ready.
func (c *Client) CreateSegmentSnapshot(ctx context.Context, input *CreateSegmentSnapshotInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateSegmentSnapshot(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateSegmentSnapshot(ctx context.Context, input *CreateSegmentSnapshotInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/segment-snapshots"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// GetSegmentSnapshot calls GET /v1/segment-snapshots/:snapshot_id (crm.segment_snapshots.get).
//
// GetSegmentSnapshot retrieves one snapshot, its build state and evaluation
// time.
func (c *Client) GetSegmentSnapshot(ctx context.Context, input *GetSegmentSnapshotInput, opts ...RequestOption) (*GetSegmentSnapshotOutput, error) {
	var out GetSegmentSnapshotOutput
	if err := c.callGetSegmentSnapshot(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callGetSegmentSnapshot(ctx context.Context, input *GetSegmentSnapshotInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("GetSegmentSnapshot: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/segment-snapshots/%s", url.PathEscape(input.SnapshotID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// FetchSegmentSnapshotMembers calls GET /v1/segment-snapshots/:snapshot_id/members (crm.segment_snapshot_members.list).
//
// FetchSegmentSnapshotMembers lists the live members of a ready snapshot that
// the caller may read as contacts.
func (c *Client) FetchSegmentSnapshotMembers(ctx context.Context, input *FetchSegmentSnapshotMembersInput, opts ...RequestOption) (*FetchSegmentSnapshotMembersOutput, error) {
	var out FetchSegmentSnapshotMembersOutput
	if err := c.callFetchSegmentSnapshotMembers(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchSegmentSnapshotMembers(ctx context.Context, input *FetchSegmentSnapshotMembersInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("FetchSegmentSnapshotMembers: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/segment-snapshots/%s/members", url.PathEscape(input.SnapshotID))
	q := url.Values{}
	{
		if input.Page != 0 {
			q.Set("page", strconv.FormatInt(int64(input.Page), 10))
		}
		if input.PageSize != 0 {
			q.Set("limit", strconv.FormatInt(int64(input.PageSize), 10))
		}
		if input.After != "" {
			q.Set("after", input.After)
		}
		if input.Before != "" {
			q.Set("before", input.Before)
		}
		if input.Total != "" {
			q.Set("total", string(input.Total))
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchSegmentSnapshotMembersAll walks forward through every page of FetchSegmentSnapshotMembers with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchSegmentSnapshotMembersAll(ctx context.Context, input *FetchSegmentSnapshotMembersInput, opts ...RequestOption) iter.Seq2[SegmentSnapshotMember, error] {
	return func(yield func(SegmentSnapshotMember, error) bool) {
		var zero SegmentSnapshotMember
		var in FetchSegmentSnapshotMembersInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchSegmentSnapshotMembersAll: before is not supported; the iterator walks forward only"))
			return
		}
		in.Page = 0
		in.Total = "none"
		if in.PageSize == 0 {
			in.PageSize = 100
		}
		seen := map[string]struct{}{}
		for {
			if err := ctx.Err(); err != nil {
				yield(zero, err)
				return
			}
			out, err := c.FetchSegmentSnapshotMembers(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Members
			if page == nil {
				yield(zero, errors.New("FetchSegmentSnapshotMembersAll: response has no page"))
				return
			}
			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}
			if !page.HasNextPage {
				return
			}
			if page.NextCursor == "" {
				yield(zero, errors.New("FetchSegmentSnapshotMembersAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchSegmentSnapshotMembersAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}
