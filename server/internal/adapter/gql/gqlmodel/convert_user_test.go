package gqlmodel

import (
	"testing"

	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/stretchr/testify/assert"
)

func TestToWorkspace(t *testing.T) {
	wid := id.NewWorkspaceID()
	uid := id.NewUserID()
	iid := id.NewIntegrationID()
	w := workspace.New().ID(wid).
		Name("workspace").
		Users(map[workspace.UserID]workspace.UserMember{
			uid: {Role: workspace.RoleOwner},
		}).
		Integrations(map[workspace.IntegrationID]workspace.IntegrationMember{
			iid: {Role: workspace.RoleOwner, Active: true, InvitedBy: uid},
		}).
		MustBuild()
	tests := []struct {
		name string
		arg  *workspace.Workspace
		want *Workspace
	}{
		{
			name: "ok",
			arg:  w,
			want: &Workspace{
				ID:    IDFrom(w.ID()),
				Name:  "workspace",
				Alias: new(""),
				Members: []WorkspaceMember{
					&WorkspaceUserMember{
						UserID: IDFrom(uid),
						Role:   RoleOwner,
					},
					&WorkspaceIntegrationMember{
						IntegrationID: IDFrom(iid),
						Role:          RoleOwner,
						Active:        true,
						InvitedByID:   IDFrom(uid),
						InvitedBy:     nil,
						Integration:   nil,
					},
				},
			},
		},
		{
			name: "nil",
			arg:  nil,
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, ToWorkspace(tt.arg))
		})
	}
}

func TestToRole(t *testing.T) {
	tests := []struct {
		name string
		arg  workspace.Role
		want Role
	}{
		{
			name: "RoleOwner",
			arg:  workspace.RoleOwner,
			want: RoleOwner,
		},
		{
			name: "RoleMaintainer",
			arg:  workspace.RoleMaintainer,
			want: RoleMaintainer,
		},
		{
			name: "RoleWriter",
			arg:  workspace.RoleWriter,
			want: RoleWriter,
		},
		{
			name: "RoleReader",
			arg:  workspace.RoleReader,
			want: RoleReader,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()

			assert.Equal(t, tt.want, ToRole(tt.arg))
		})
	}
}

func TestFromRole(t *testing.T) {
	tests := []struct {
		name string
		arg  Role
		want workspace.Role
	}{
		{
			name: "RoleOwner",
			arg:  RoleOwner,
			want: workspace.RoleOwner,
		},
		{
			name: "RoleMaintainer",
			arg:  RoleMaintainer,
			want: workspace.RoleMaintainer,
		},
		{
			name: "RoleWriter",
			arg:  RoleWriter,
			want: workspace.RoleWriter,
		},
		{
			name: "RoleReader",
			arg:  RoleReader,
			want: workspace.RoleReader,
		},
		{
			name: "Blank",
			arg:  Role(""),
			want: workspace.Role(""),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()

			assert.Equal(t, tt.want, FromRole(tt.arg))
		})
	}
}

func TestFromRoles(t *testing.T) {
	assert.Nil(t, FromRoles(nil))
	assert.Equal(t, []workspace.Role{}, FromRoles([]Role{}))
	assert.Equal(t, []workspace.Role{workspace.RoleOwner, workspace.RoleWriter}, FromRoles([]Role{RoleOwner, RoleWriter}))
}
