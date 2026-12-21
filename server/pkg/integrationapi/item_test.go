package integrationapi

import (
	"testing"

	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/stretchr/testify/assert"
)

func TestToItemStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   item.Status
		want *ItemStatus
	}{
		{name: "draft", in: item.StatusDraft, want: new(ItemStatusDraft)},
		{name: "public", in: item.StatusPublic, want: new(ItemStatusPublic)},
		{name: "review", in: item.StatusReview, want: new(ItemStatusReview)},
		{name: "public draft", in: item.StatusPublicDraft, want: new(ItemStatusPublicDraft)},
		{name: "public review", in: item.StatusPublicReview, want: new(ItemStatusPublicReview)},
		// StatusChanged only exists as an input to Status.Wrap and is never returned
		{name: "changed", in: item.StatusChanged, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, ToItemStatus(tt.in))
		})
	}
}
