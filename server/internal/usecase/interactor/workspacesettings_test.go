package interactor

import (
	"context"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/workspacesettings"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkspaceSettings_Fetch(t *testing.T) {
	wid := id.NewWorkspaceID()
	otherWid := id.NewWorkspaceID()

	reader := &usecase.Operator{AcOperator: &usecase.AccountOperator{
		ReadableWorkspaces: id.WorkspaceIDList{wid},
	}}

	tests := []struct {
		name     string
		ids      id.WorkspaceIDList
		operator *usecase.Operator
		wantIDs  id.WorkspaceIDList
		wantErr  error
	}{
		{
			name:     "readable workspace",
			ids:      id.WorkspaceIDList{wid},
			operator: reader,
			wantIDs:  id.WorkspaceIDList{wid},
		},
		{
			name:     "unreadable workspace",
			ids:      id.WorkspaceIDList{otherWid},
			operator: reader,
			wantErr:  interfaces.ErrOperationDenied,
		},
		{
			name:     "readable and unreadable workspaces",
			ids:      id.WorkspaceIDList{wid, otherWid},
			operator: reader,
			wantErr:  interfaces.ErrOperationDenied,
		},
		{
			name:    "nil operator",
			ids:     id.WorkspaceIDList{wid},
			wantErr: interfaces.ErrOperationDenied,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			for _, id := range (id.WorkspaceIDList{wid, otherWid}) {
				require.NoError(t, db.WorkspaceSettings.Save(ctx, workspacesettings.New().ID(id).MustBuild()))
			}

			got, err := NewWorkspaceSettings(db, withAccounts(nil)).Fetch(ctx, tc.ids, tc.operator)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantIDs, id.WorkspaceIDList(lo.Map(got, func(s *workspacesettings.WorkspaceSettings, _ int) id.WorkspaceID {
				return s.ID()
			})))
		})
	}
}
