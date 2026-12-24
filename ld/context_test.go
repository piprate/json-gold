package ld

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"
)

func TestContext_Parse(t *testing.T) {
	expectedError := errors.New("failed")
	opts := NewJsonLdOptions("")
	opts.DocumentLoader = errorDocumentLoader{err: expectedError}

	t.Run("DocumentLoader can't resolve @context URL", func(t *testing.T) {
		ctx := NewContext(nil, opts)
		_, err := ctx.Parse("http://example.org/foo.ldjson")
		jsonLDError := new(JsonLdError)
		require.ErrorAs(t, err, &jsonLDError)
		assert.Equal(t, LoadingRemoteContextFailed, jsonLDError.Code)
		assert.ErrorIs(t, err, expectedError, "DocumentLoader error is not wrapped")
	})
	t.Run("DocumentLoader can't resolve @import", func(t *testing.T) {
		ctx := NewContext(nil, opts)
		_, err := ctx.Parse(map[string]interface{}{
			"@import": "http://example.org/foo.ldjson",
		})
		jsonLDError := new(JsonLdError)
		require.ErrorAs(t, err, &jsonLDError)
		assert.Equal(t, LoadingRemoteContextFailed, jsonLDError.Code)
		assert.ErrorIs(t, err, expectedError, "DocumentLoader error is not wrapped")
	})
}

func TestContext_ParseRemoteContexts(t *testing.T) {
	const (
		ctxA = "https://example.com/a"
		ctxB = "https://example.com/b"
	)
	terms := map[string]interface{}{"name": "https://example.com/name"}

	tests := []struct {
		name      string
		remote    contextDocumentLoader
		context   interface{}
		recursive bool
	}{
		{
			name:      "context includes itself",
			remote:    contextDocumentLoader{ctxA: ctxA},
			context:   ctxA,
			recursive: true,
		},
		{
			name:      "contexts include each other",
			remote:    contextDocumentLoader{ctxA: ctxB, ctxB: []interface{}{terms, ctxA}},
			context:   ctxA,
			recursive: true,
		},
		{
			name:    "context includes its preceding sibling",
			remote:  contextDocumentLoader{ctxA: terms, ctxB: []interface{}{ctxA}},
			context: []interface{}{ctxA, ctxB},
		},
		{
			name:    "context is listed twice",
			remote:  contextDocumentLoader{ctxA: terms},
			context: []interface{}{ctxA, ctxA},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := NewJsonLdOptions("")
			opts.DocumentLoader = tt.remote

			ctx, err := NewContext(nil, opts).Parse(tt.context)
			if tt.recursive {
				jsonLDError := new(JsonLdError)
				require.ErrorAs(t, err, &jsonLDError)
				assert.Equal(t, RecursiveContextInclusion, jsonLDError.Code)
				return
			}
			require.NoError(t, err)
			assert.Contains(t, ctx.TermDefinitions, "name")
		})
	}
}

// contextDocumentLoader maps URLs to the @context values they serve.
type contextDocumentLoader map[string]interface{}

func (l contextDocumentLoader) LoadDocument(u string) (*RemoteDocument, error) {
	return &RemoteDocument{DocumentURL: u, Document: map[string]interface{}{"@context": l[u]}}, nil
}

type errorDocumentLoader struct {
	err error
}

func (l errorDocumentLoader) LoadDocument(u string) (*RemoteDocument, error) {
	return nil, l.err
}
