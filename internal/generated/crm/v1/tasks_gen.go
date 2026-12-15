// Code generated automatically. DO NOT EDIT.
// Contract: crm v1, bundle digest sha256:2c565ec17645bbfcabc4fd053077609f073dc6174c3abfb24f99d2e0da28c01b.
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
	"time"
)

// FetchTasks calls GET /v1/tasks (crm.tasks.list).
//
// FetchTasks lists follow-up tasks in the selected scope. Use it to find work
// by assignee, status, deadline, or linked record.
func (c *Client) FetchTasks(ctx context.Context, input *FetchTasksInput, opts ...RequestOption) (*FetchTasksOutput, error) {
	var out FetchTasksOutput
	if err := c.callFetchTasks(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callFetchTasks(ctx context.Context, input *FetchTasksInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/tasks"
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
		if input.SortBy != "" {
			q.Set("sort", input.SortBy)
		}
		if input.Status != "" {
			q.Set("status", string(input.Status))
		}
		if input.DueAtLT != nil && !input.DueAtLT.IsZero() {
			q.Set("due_at[lt]", input.DueAtLT.Format(time.RFC3339Nano))
		}
		if input.DueAtGT != nil && !input.DueAtGT.IsZero() {
			q.Set("due_at[gt]", input.DueAtGT.Format(time.RFC3339Nano))
		}
		if input.AssigneeUserID != nil {
			q.Set("assignee_user_id", *input.AssigneeUserID)
		}
		if input.ContactID != nil {
			q.Set("contact_id", *input.ContactID)
		}
		if input.DealID != nil {
			q.Set("deal_id", *input.DealID)
		}
	}
	return c.do(ctx, http.MethodGet, path, q, nil, out, raw, opts)
}

// FetchTasksAll walks forward through every page of FetchTasks with cursors
// (total=none, limit=100 when unset), starting at input.After when set
// (resume) and at the first row otherwise. It is a live traversal, not a
// snapshot: rows changed during the walk may be missed or seen out of order.
// opts apply to every page request. Stop early by breaking out of the loop. A non-empty input.Before is an
// error; the walk also stops with an error when a page reports more rows
// without a next cursor (a non-seekable sort) or a cursor repeats.
func (c *Client) FetchTasksAll(ctx context.Context, input *FetchTasksInput, opts ...RequestOption) iter.Seq2[Task, error] {
	return func(yield func(Task, error) bool) {
		var zero Task
		var in FetchTasksInput
		if input != nil {
			in = *input
		}
		if in.Before != "" {
			yield(zero, errors.New("FetchTasksAll: before is not supported; the iterator walks forward only"))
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
			out, err := c.FetchTasks(ctx, &in, opts...)
			if err != nil {
				yield(zero, err)
				return
			}
			page := out.Tasks
			if page == nil {
				yield(zero, errors.New("FetchTasksAll: response has no page"))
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
				yield(zero, errors.New("FetchTasksAll: more rows but no next cursor; the sort does not support cursors"))
				return
			}
			if _, dup := seen[page.NextCursor]; dup {
				yield(zero, errors.New("FetchTasksAll: the server repeated a cursor"))
				return
			}
			seen[page.NextCursor] = struct{}{}
			in.After = page.NextCursor
		}
	}
}

// CreateTask calls POST /v1/tasks (crm.tasks.create).
//
// Opens a follow-up task with optional assignment and reminder. Use it to
// schedule new work for a contact, deal, or outlet.
func (c *Client) CreateTask(ctx context.Context, input *CreateTaskInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCreateTask(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCreateTask(ctx context.Context, input *CreateTaskInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	path := "/v1/tasks"
	var body any
	if input != nil {
		body = input
	}
	return c.do(ctx, http.MethodPost, path, nil, body, out, raw, opts)
}

// TaskID calls GET /v1/tasks/:id (crm.tasks.get).
//
// TaskID returns one follow-up task and its provenance. Use it when you know
// the task ID and need its current state or linked records.
func (c *Client) TaskID(ctx context.Context, input *TaskIDInput, opts ...RequestOption) (*GetTaskOutput, error) {
	var out GetTaskOutput
	if err := c.callTaskID(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callTaskID(ctx context.Context, input *TaskIDInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	if input == nil {
		return fmt.Errorf("TaskID: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/tasks/%s", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}

// UpdateTask calls PATCH /v1/tasks/:id (crm.tasks.update).
//
// Changes the supplied fields of a follow-up task. Use it to revise details,
// reschedule the deadline, or change the assignee.
func (c *Client) UpdateTask(ctx context.Context, input *UpdateTaskInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callUpdateTask(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callUpdateTask(ctx context.Context, input *UpdateTaskInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("UpdateTask: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/tasks/%s", url.PathEscape(input.ID))
	var body any
	{
		body = input
	}
	return c.do(ctx, http.MethodPatch, path, nil, body, out, raw, opts)
}

// CancelTask calls POST /v1/tasks/:id/cancel (crm.tasks.cancel).
//
// Cancels an open follow-up task. Use it when the follow-up is no longer
// needed.
func (c *Client) CancelTask(ctx context.Context, input *CancelTaskInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCancelTask(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCancelTask(ctx context.Context, input *CancelTaskInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("CancelTask: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/tasks/%s/cancel", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}

// CompleteTask calls POST /v1/tasks/:id/complete (crm.tasks.complete).
//
// Completes an open task and records the completion actor and time. Use it when
// the follow-up work is finished.
func (c *Client) CompleteTask(ctx context.Context, input *CompleteTaskInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callCompleteTask(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callCompleteTask(ctx context.Context, input *CompleteTaskInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("CompleteTask: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/tasks/%s/complete", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}

// ReopenTask calls POST /v1/tasks/:id/reopen (crm.tasks.reopen).
//
// Reopens a completed task and clears its completion details. Use it when a
// completed follow-up needs more work.
func (c *Client) ReopenTask(ctx context.Context, input *ReopenTaskInput, opts ...RequestOption) (*KeyedAcknowledgment, error) {
	var out KeyedAcknowledgment
	if err := c.callReopenTask(ctx, input, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callReopenTask(ctx context.Context, input *ReopenTaskInput, out any, raw *jsontext.Value, opts []RequestOption) error {
	opts = append(append([]RequestOption(nil), opts...), withDefaultIdempotencyKey)
	if input == nil {
		return fmt.Errorf("ReopenTask: %w", ErrNilInput)
	}
	path := fmt.Sprintf("/v1/tasks/%s/reopen", url.PathEscape(input.ID))
	return c.do(ctx, http.MethodPost, path, nil, nil, out, raw, opts)
}
