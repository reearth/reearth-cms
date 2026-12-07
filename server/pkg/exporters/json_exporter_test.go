package exporters

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteProps(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		props map[string]any
		want  string
	}{
		{
			name:  "no props",
			props: nil,
			want:  ``,
		},
		{
			name:  "unpaginated",
			props: map[string]any{"totalCount": 1200},
			want:  `"totalCount":1200`,
		},
		{
			name: "offset pagination",
			props: map[string]any{
				"limit": 100, "offset": 100, "page": 2, "hasMore": true, "totalCount": 1200,
			},
			want: `"totalCount":1200,"hasMore":true,"page":2,"offset":100,"limit":100`,
		},
		{
			name: "cursor pagination",
			props: map[string]any{
				"nextCursor": "abc", "hasMore": false, "totalCount": 3,
			},
			want: `"totalCount":3,"hasMore":false,"nextCursor":"abc"`,
		},
		{
			name: "unknown keys follow, sorted by name",
			props: map[string]any{
				"zeta": 1, "alpha": 2, "totalCount": 3,
			},
			want: `"totalCount":3,"alpha":2,"zeta":1`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// map iteration order is random: the output must not depend on it
			for range 50 {
				var buf bytes.Buffer
				require.NoError(t, WriteProps(&buf, tt.props))
				assert.Equal(t, tt.want, buf.String())
			}
		})
	}
}

func TestJSONExporter_EndExport_PropsOrder(t *testing.T) {
	t.Parallel()

	props := map[string]any{
		"limit": 100, "offset": 100, "page": 2, "hasMore": true, "totalCount": 1200,
	}

	for range 50 {
		var buf bytes.Buffer
		e := NewJSONExporter(&buf).(*JSONExporter)
		require.NoError(t, e.StartExport(t.Context(), &ExportRequest{}))
		require.NoError(t, e.EndExport(t.Context(), props))
		assert.Equal(t, `{"results":[],"totalCount":1200,"hasMore":true,"page":2,"offset":100,"limit":100}`, buf.String())
	}
}
