package publicapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearthx/usecasex"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSubRoute(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		wantName string
		wantExt  string
	}{
		// compound extensions
		{name: "metadata_schema.json", input: "myModel.metadata_schema.json", wantName: "myModel", wantExt: ".metadata_schema.json"},
		{name: "schema.json", input: "myModel.schema.json", wantName: "myModel", wantExt: ".schema.json"},
		{name: "geojson", input: "myModel.geojson", wantName: "myModel", wantExt: ".geojson"},
		// simple extensions
		{name: "json", input: "myModel.json", wantName: "myModel", wantExt: ".json"},
		{name: "csv", input: "myModel.csv", wantName: "myModel", wantExt: ".csv"},
		// no extension
		{name: "no extension", input: "myModel", wantName: "myModel", wantExt: ""},
		{name: "assets no extension", input: "assets", wantName: "assets", wantExt: ""},
		// case insensitive extension matching, original case preserved in name
		{name: "uppercase JSON extension", input: "MyModel.JSON", wantName: "MyModel", wantExt: ".json"},
		{name: "mixed case schema.json", input: "MyModel.Schema.JSON", wantName: "MyModel", wantExt: ".schema.json"},
		{name: "mixed case GeoJSON", input: "MyModel.GeoJSON", wantName: "MyModel", wantExt: ".geojson"},
		// unknown extension
		{name: "unknown extension", input: "myModel.zip", wantName: "myModel", wantExt: ".zip"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			name, ext := parseSubRoute(tt.input)
			assert.Equal(t, tt.wantName, name)
			assert.Equal(t, tt.wantExt, ext)
		})
	}
}

func TestPaginationFrom(t *testing.T) {
	e := echo.New()
	cursor := id.NewItemID().String()

	tests := []struct {
		name    string
		query   string
		want    *usecasex.Pagination
		wantErr error
	}{
		{
			name:  "cursor params",
			query: "?start_cursor=" + cursor + "&page_size=100",
			want: &usecasex.Pagination{
				Cursor: &usecasex.CursorPagination{
					First: new(int64(100)),
					After: usecasex.Cursor(cursor).Ref(),
				},
			},
		},
		{
			name:  "cursor wins over offset and page",
			query: "?start_cursor=" + cursor + "&offset=10&page=3&limit=5",
			want: &usecasex.Pagination{
				Cursor: &usecasex.CursorPagination{
					First: new(int64(5)),
					After: usecasex.Cursor(cursor).Ref(),
				},
			},
		},
		{
			name:    "malformed cursor",
			query:   "?start_cursor=xxx&offset=10",
			wantErr: errInvalidStartCursor,
		},
		{
			name:  "offset params",
			query: "?offset=101&limit=101",
			want: &usecasex.Pagination{
				Offset: &usecasex.OffsetPagination{
					Limit:  100,
					Offset: 101,
				},
			},
		},
		{
			name:  "page params",
			query: "?page=3&perPage=100",
			want: &usecasex.Pagination{
				Offset: &usecasex.OffsetPagination{
					Limit:  100,
					Offset: 200,
				},
			},
		},
		{
			name:  "no params",
			query: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := paginationFrom[id.Item](e.NewContext(httptest.NewRequest("GET", "/"+tt.query, nil), nil))
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, p)
		})
	}
}

func TestItems_InvalidStartCursor(t *testing.T) {
	t.Parallel()
	f := setupExportTest(t, 3)

	tests := []struct {
		name  string
		query string
	}{
		{name: "malformed cursor", query: "?start_cursor=string"},
		{name: "malformed cursor with offset and page", query: "?page=1&limit=50&offset=9635&start_cursor=string"},
		{name: "unknown cursor", query: "?start_cursor=" + id.NewItemID().String()},
	}

	for _, tt := range tests {
		for _, ext := range []string{"json", "csv", "geojson"} {
			t.Run(tt.name+"/"+ext, func(t *testing.T) {
				t.Parallel()
				rec, err := serve(f.ctx, "/"+tt.query, func(c *echo.Context) error {
					return Items(c, f.wAlias, f.pAlias, f.mKey, ext)
				})

				require.NoError(t, err)
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				assert.JSONEq(t, `{"error":"invalid start_cursor"}`, rec.Body.String())
			})
		}
	}
}
