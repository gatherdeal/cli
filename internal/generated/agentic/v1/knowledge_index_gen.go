// Code generated automatically. DO NOT EDIT.
// Contract: agentic v1, bundle digest sha256:c77ef93c75a022673f7703451051434e9d0f57ad2427c289699882b4b5afdae0.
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
