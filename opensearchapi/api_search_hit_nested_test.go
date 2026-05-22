// SPDX-License-Identifier: Apache-2.0
//
// The OpenSearch Contributors require contributions made to
// this file be licensed under the Apache-2.0 license or a
// compatible open source license.

//go:build !integration

package opensearchapi

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Sample response fragment from nested query with inner_hits (see issue #780).
const searchRespWithInnerHitsNested = `{
	"hits": {
		"hits": [
			{
				"_id": "parent-1",
				"inner_hits": {
					"baz": {
						"hits": {
							"hits": [
								{
									"_id": "nested-1",
									"_nested": {
										"field": "baz",
										"offset": 2
									}
								}
							]
						}
					}
				}
			}
		]
	}
}`

func innerHitsNestedHit(t *testing.T) SearchHit {
	t.Helper()

	var resp SearchResp
	require.NoError(t, json.Unmarshal([]byte(searchRespWithInnerHitsNested), &resp))

	require.Len(t, resp.Hits.Hits, 1)
	require.Contains(t, resp.Hits.Hits[0].InnerHits, "baz")
	require.Len(t, resp.Hits.Hits[0].InnerHits["baz"].Hits.Hits, 1)

	return resp.Hits.Hits[0].InnerHits["baz"].Hits.Hits[0]
}

func TestSearchHit_UnmarshalInnerHitsNested_preservesNestedInJSON(t *testing.T) {
	t.Parallel()

	nestedHit := innerHitsNestedHit(t)

	out, err := json.Marshal(nestedHit)
	require.NoError(t, err)

	assert.Contains(t, string(out), `"_nested"`, "SearchHit should preserve _nested in inner_hits")
	assert.Contains(t, string(out), `"field":"baz"`)
	assert.Contains(t, string(out), `"offset":2`)
}

func TestSearchHit_UnmarshalInnerHitsNested(t *testing.T) {
	t.Parallel()

	nestedHit := innerHitsNestedHit(t)

	require.NotNil(t, nestedHit.Nested, "expected _nested metadata on inner_hits hit")
	assert.Equal(t, "baz", nestedHit.Nested.Field)
	assert.Equal(t, 2, nestedHit.Nested.Offset)
}
