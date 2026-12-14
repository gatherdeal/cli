// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:ca46ed959d6fcf8755c1b905bb725335b5becf2dd2a44cb04e346167748abd21.
package agenticv1

import (
	"context"
	"encoding/json/jsontext"
	"net/http"
)

// KnowledgeIndexSummary calls GET /v1/knowledge-index (agentic.knowledge_index.get).
//
// KnowledgeIndexSummary get the organization’s embedding profile and visible
// publication counts.
func (c *Client) KnowledgeIndexSummary(ctx context.Context, opts ...RequestOption) (*KnowledgeIndexSummaryOutput, error) {
	var out KnowledgeIndexSummaryOutput
	if err := c.callKnowledgeIndexSummary(ctx, &out, nil, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) callKnowledgeIndexSummary(ctx context.Context, out any, raw *jsontext.Value, opts []RequestOption) error {
	path := "/v1/knowledge-index"
	return c.do(ctx, http.MethodGet, path, nil, nil, out, raw, opts)
}
