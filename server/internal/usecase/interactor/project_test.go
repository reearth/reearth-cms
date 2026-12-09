package interactor

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway/gatewaymock"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/group"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/model"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/rbac"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/reearth/reearthx/account/accountdomain/user"
	"github.com/reearth/reearthx/account/accountdomain/workspace"
	"github.com/reearth/reearthx/account/accountusecase"
	"github.com/reearth/reearthx/rerror"
	"github.com/reearth/reearthx/util"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// sequentialPolicyChecker for testing multiple policy calls
type sequentialPolicyChecker struct {
	responses     []gateway.PolicyCheckResponse
	responseIndex int
}

func (s *sequentialPolicyChecker) CheckPolicy(ctx context.Context, req gateway.PolicyCheckRequest) (*gateway.PolicyCheckResponse, error) {
	if s.responseIndex >= len(s.responses) {
		return &gateway.PolicyCheckResponse{
			Allowed:      false,
			CheckType:    req.CheckType,
			CurrentLimit: "unexpected call",
			Message:      "unexpected policy check call",
			Value:        req.Value,
		}, nil
	}

	response := s.responses[s.responseIndex]
	response.CheckType = req.CheckType
	response.Value = req.Value
	s.responseIndex++

	return &response, nil
}

// mockPolicyChecker for simple allow/deny testing
type mockPolicyChecker struct {
	allowed bool
	message string
}

func (m *mockPolicyChecker) CheckPolicy(ctx context.Context, req gateway.PolicyCheckRequest) (*gateway.PolicyCheckResponse, error) {
	return &gateway.PolicyCheckResponse{
		Allowed:      m.allowed,
		CheckType:    req.CheckType,
		CurrentLimit: "test limit",
		Message:      m.message,
		Value:        req.Value,
	}, nil
}

func TestProject_Fetch(t *testing.T) {
	wid1 := accountdomain.NewWorkspaceID()
	wid2 := accountdomain.NewWorkspaceID()

	pid1 := id.NewProjectID()
	p1 := project.New().ID(pid1).Workspace(wid1).MustBuild()

	pid2 := id.NewProjectID()
	p2 := project.New().ID(pid2).Workspace(wid2).UpdatedAt(time.Now().Add(-time.Hour)).MustBuild()

	u := user.New().Name("aaa").NewID().Email("aaa@bbb.com").Workspace(wid1).MustBuild()
	op := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               new(u.ID()),
			ReadableWorkspaces: []accountdomain.WorkspaceID{wid1, wid2},
		},
	}

	type args struct {
		ids      []id.ProjectID
		operator *usecase.Operator
	}
	tests := []struct {
		name           string
		seeds          project.List
		filter         project.IDList
		args           args
		want           project.List
		mockProjectErr bool
		wantErr        error
		setupAuth      func(mock *gatewaymock.MockAuthorization)
	}{
		{
			name:  "Fetch 1 of 2",
			seeds: project.List{p1, p2},
			args: args{
				ids:      []id.ProjectID{pid1},
				operator: op,
			},
			want:    project.List{p1},
			wantErr: nil,
		},
		{
			name:  "Fetch 2 of 2",
			seeds: project.List{p1, p2},
			args: args{
				ids:      []id.ProjectID{pid1, pid2},
				operator: op,
			},
			want:    project.List{p1, p2},
			wantErr: nil,
		},
		{
			name:  "Fetch 1 of 0",
			seeds: project.List{},
			args: args{
				ids:      []id.ProjectID{pid1},
				operator: op,
			},
			want:    project.List{},
			wantErr: nil,
		},
		{
			name:  "Fetch 2 of 0",
			seeds: project.List{},
			args: args{
				ids:      []id.ProjectID{pid1, pid2},
				operator: op,
			},
			want:    project.List{},
			wantErr: nil,
		},
		{
			name:   "Fetch 1 without operator",
			seeds:  project.List{p1, p2},
			filter: project.IDList{},
			args: args{
				ids: []id.ProjectID{pid1},
				operator: &usecase.Operator{
					AcOperator: &accountusecase.Operator{
						User: new(u.ID()),
					},
				},
			},
			want:    project.List{p1},
			wantErr: nil,
		},
		{
			name:           "mock error",
			wantErr:        errors.New("test"),
			mockProjectErr: true,
		},
		{
			name:  "permission allowed",
			seeds: project.List{p1, p2},
			args: args{
				ids:      []id.ProjectID{pid1},
				operator: op,
			},
			want: project.List{p1},
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, wid1).Return(true, nil)
			},
		},
		{
			name:  "permission denied",
			seeds: project.List{p1, p2},
			args: args{
				ids:      []id.ProjectID{pid1},
				operator: op,
			},
			wantErr: interfaces.ErrOperationDenied,
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, wid1).Return(false, nil)
			},
		},
		{
			name:  "permission check error",
			seeds: project.List{p1, p2},
			args: args{
				ids:      []id.ProjectID{pid1},
				operator: op,
			},
			wantErr: errors.New("cerbos unavailable"),
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, wid1).Return(false, errors.New("cerbos unavailable"))
			},
		},
		{
			name:  "multi-workspace all allowed",
			seeds: project.List{p1, p2},
			args: args{
				ids:      []id.ProjectID{pid1, pid2},
				operator: op,
			},
			want: project.List{p1, p2},
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, accountdomain.WorkspaceIDList{wid1, wid2}).Return(true, nil)
			},
		},
		{
			name:  "multi-workspace one denied",
			seeds: project.List{p1, p2},
			args: args{
				ids:      []id.ProjectID{pid1, pid2},
				operator: op,
			},
			wantErr: interfaces.ErrOperationDenied,
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, accountdomain.WorkspaceIDList{wid1, wid2}).Return(false, nil)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			if tc.mockProjectErr {
				memory.SetProjectError(db.Project, tc.wantErr)
			}
			for _, p := range tc.seeds {
				err := db.Project.Save(ctx, p.Clone())
				assert.NoError(t, err)
			}

			var gw *gateway.Container
			if tc.setupAuth != nil {
				ctrl := gomock.NewController(t)
				mockAuth := gatewaymock.NewMockAuthorization(ctrl)
				tc.setupAuth(mockAuth)
				gw = &gateway.Container{Authorization: mockAuth}
			}
			projectUC := NewProject(db, gw)

			got, err := projectUC.Fetch(ctx, tc.args.ids, tc.args.operator)
			if tc.wantErr != nil {
				assert.EqualError(t, err, tc.wantErr.Error())
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProject_FindByWorkspace(t *testing.T) {
	wid1 := accountdomain.NewWorkspaceID()
	wid2 := accountdomain.NewWorkspaceID()

	pid1 := id.NewProjectID()
	p1 := project.New().ID(pid1).Workspace(wid1).MustBuild()

	pid2 := id.NewProjectID()
	p2 := project.New().ID(pid2).Workspace(wid2).UpdatedAt(time.Now().Add(-time.Hour)).MustBuild()

	// projects in wid1 with explicit visibility, used to exercise the filter param
	pPub := project.New().NewID().Workspace(wid1).Accessibility(project.NewPublicAccessibility()).MustBuild()
	pPrv := project.New().NewID().Workspace(wid1).Accessibility(project.NewPrivateAccessibility(project.PublicationSettings{}, nil)).MustBuild()

	u := user.New().Name("aaa").NewID().Email("aaa@bbb.com").Workspace(wid1).MustBuild()
	op := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               new(u.ID()),
			ReadableWorkspaces: []accountdomain.WorkspaceID{wid1, wid2},
		},
	}

	type args struct {
		workspace accountdomain.WorkspaceID
		filter    *interfaces.ProjectFilter
		operator  *usecase.Operator
	}
	tests := []struct {
		name           string
		seeds          project.List
		args           args
		want           project.List
		mockProjectErr bool
		wantErr        error
		setupAuth      func(mock *gatewaymock.MockAuthorization)
	}{
		{
			name:  "permission allowed returns workspace projects",
			seeds: project.List{p1, p2},
			args: args{
				workspace: wid1,
				operator:  op,
			},
			want: project.List{p1},
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, wid1).Return(true, nil)
			},
		},
		{
			name:  "permission denied",
			seeds: project.List{p1, p2},
			args: args{
				workspace: wid1,
				operator:  op,
			},
			wantErr: interfaces.ErrOperationDenied,
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, wid1).Return(false, nil)
			},
		},
		{
			name:  "permission check error",
			seeds: project.List{p1, p2},
			args: args{
				workspace: wid1,
				operator:  op,
			},
			wantErr: errors.New("cerbos unavailable"),
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, wid1).Return(false, errors.New("cerbos unavailable"))
			},
		},
		{
			name:  "no authorization gateway skips permission check",
			seeds: project.List{p1, p2},
			args: args{
				workspace: wid1,
				operator:  op,
			},
			want: project.List{p1},
		},
		{
			name:  "filter with additional workspace widens results",
			seeds: project.List{p1, p2},
			args: args{
				workspace: wid1,
				filter:    &interfaces.ProjectFilter{WorkspaceIds: new(accountdomain.WorkspaceIDList{wid2})},
				operator:  op,
			},
			want: project.List{p1, p2},
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, wid1).Return(true, nil)
			},
		},
		{
			name:  "filter by public visibility returns only public projects",
			seeds: project.List{pPub, pPrv},
			args: args{
				workspace: wid1,
				filter:    &interfaces.ProjectFilter{Visibility: lo.ToPtr(project.VisibilityPublic)},
				operator:  op,
			},
			want: project.List{pPub},
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, wid1).Return(true, nil)
			},
		},
		{
			name:           "repo error",
			args:           args{workspace: wid1, operator: op},
			wantErr:        errors.New("test"),
			mockProjectErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			if tc.mockProjectErr {
				memory.SetProjectError(db.Project, tc.wantErr)
			}
			for _, p := range tc.seeds {
				err := db.Project.Save(ctx, p.Clone())
				assert.NoError(t, err)
			}

			var gw *gateway.Container
			if tc.setupAuth != nil {
				ctrl := gomock.NewController(t)
				mockAuth := gatewaymock.NewMockAuthorization(ctrl)
				tc.setupAuth(mockAuth)
				gw = &gateway.Container{Authorization: mockAuth}
			}
			projectUC := NewProject(db, gw)

			got, _, err := projectUC.FindByWorkspace(ctx, tc.args.workspace, tc.args.filter, tc.args.operator)
			if tc.wantErr != nil {
				assert.EqualError(t, err, tc.wantErr.Error())
				return
			}
			assert.NoError(t, err)
			assert.ElementsMatch(t, tc.want, got)
		})
	}
}

func TestProject_Search(t *testing.T) {
	t.Parallel()

	wid1 := accountdomain.NewWorkspaceID()
	wid2 := accountdomain.NewWorkspaceID()

	p1 := project.New().NewID().Workspace(wid1).
		Accessibility(project.NewAccessibility(project.VisibilityPrivate, nil, nil, nil)).
		MustBuild()
	p2 := project.New().NewID().Workspace(wid2).
		Accessibility(project.NewAccessibility(project.VisibilityPrivate, nil, nil, nil)).
		MustBuild()
	p3 := project.New().NewID().Workspace(wid1).
		Accessibility(project.NewAccessibility(project.VisibilityPublic, nil, nil, nil)).
		MustBuild()

	u := user.New().Name("aaa").NewID().Email("aaa@bbb.com").Workspace(wid1).MustBuild()
	op := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               new(u.ID()),
			ReadableWorkspaces: []accountdomain.WorkspaceID{wid1, wid2},
		},
	}

	tests := []struct {
		name      string
		seeds     project.List
		filter    interfaces.ProjectFilter
		operator  *usecase.Operator
		wantLen   int
		wantErr   error
		setupAuth func(mock *gatewaymock.MockAuthorization)
	}{
		{
			name:     "empty workspace IDs returns only public projects, no permission check",
			seeds:    project.List{p1, p2, p3},
			filter:   interfaces.ProjectFilter{WorkspaceIds: new(accountdomain.WorkspaceIDList{})},
			operator: op,
			wantLen:  1, // only p3 is public
		},
		{
			name:     "nil workspace IDs returns only public projects, no permission check",
			seeds:    project.List{p1, p2, p3},
			filter:   interfaces.ProjectFilter{},
			operator: op,
			wantLen:  1, // only p3 is public
		},
		{
			name:     "workspace IDs with permission allowed checks all result workspaces",
			seeds:    project.List{p1, p2},
			filter:   interfaces.ProjectFilter{WorkspaceIds: new(accountdomain.WorkspaceIDList{wid1, wid2})},
			operator: op,
			wantLen:  2,
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, accountdomain.WorkspaceIDList{wid1, wid2}).Return(true, nil)
			},
		},
		{
			name:     "permission denied for one result workspace returns error",
			seeds:    project.List{p1, p2},
			filter:   interfaces.ProjectFilter{WorkspaceIds: new(accountdomain.WorkspaceIDList{wid1, wid2})},
			operator: op,
			wantErr:  interfaces.ErrOperationDenied,
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, accountdomain.WorkspaceIDList{wid1, wid2}).Return(false, nil)
			},
		},
		{
			name:     "no results skips permission check entirely",
			seeds:    project.List{},
			filter:   interfaces.ProjectFilter{WorkspaceIds: new(accountdomain.WorkspaceIDList{wid1})},
			operator: op,
			wantLen:  0,
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionList, accountdomain.WorkspaceIDList{}).Return(true, nil)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			for _, p := range tc.seeds {
				assert.NoError(t, db.Project.Save(ctx, p.Clone()))
			}

			var gw *gateway.Container
			if tc.setupAuth != nil {
				ctrl := gomock.NewController(t)
				mockAuth := gatewaymock.NewMockAuthorization(ctrl)
				tc.setupAuth(mockAuth)
				gw = &gateway.Container{Authorization: mockAuth}
			}
			projectUC := NewProject(db, gw).(*Project)

			got, _, err := projectUC.Search(ctx, tc.filter, tc.operator)
			if tc.wantErr != nil {
				assert.EqualError(t, err, tc.wantErr.Error())
				return
			}
			assert.NoError(t, err)
			assert.Len(t, got, tc.wantLen)
		})
	}
}

func TestProject_Create(t *testing.T) {
	wid := accountdomain.NewWorkspaceID()
	r := []workspace.Role{workspace.RoleOwner, workspace.RoleMaintainer}
	u := user.New().Name("aaa").NewID().Email("aaa@bbb.com").Workspace(wid).MustBuild()
	op := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               new(u.ID()),
			ReadableWorkspaces: nil,
			WritableWorkspaces: nil,
			OwningWorkspaces:   []accountdomain.WorkspaceID{wid},
		},
	}

	type args struct {
		cpp      interfaces.CreateProjectParam
		operator *usecase.Operator
	}
	tests := []struct {
		name          string
		seeds         project.List
		args          args
		want          *project.Project
		policyChecker gateway.PolicyChecker
		wantErr       error
		setupAuth     func(mock *gatewaymock.MockAuthorization)
	}{
		{
			name:  "Create",
			seeds: nil,
			args: args{
				cpp: interfaces.CreateProjectParam{
					WorkspaceID:  wid,
					Name:         new("P001"),
					Description:  new("D001"),
					Alias:        new("Test001"),
					RequestRoles: r,
				},
				operator: op,
			},
			want: project.New().
				NewID().
				Name("P001").
				Alias("Test001").
				Description("D001").
				Workspace(wid).
				RequestRoles(r).
				MustBuild(),
			wantErr: nil,
		},
		{
			name:  "Create Operation Denied",
			seeds: nil,
			args: args{
				cpp: interfaces.CreateProjectParam{
					WorkspaceID:  wid,
					Name:         new("P002"),
					Description:  new("D002"),
					Alias:        new("Test002"),
					RequestRoles: r,
				},
				operator: &usecase.Operator{
					AcOperator: &accountusecase.Operator{
						User: new(u.ID()),
					},
				},
			},
			want:    nil,
			wantErr: interfaces.ErrOperationDenied,
		},
		{
			name:  "Create denied by general operation policy",
			seeds: nil,
			args: args{
				cpp: interfaces.CreateProjectParam{
					WorkspaceID:  wid,
					Name:         new("P003"),
					Description:  new("D003"),
					Alias:        new("Test003"),
					RequestRoles: r,
				},
				operator: op,
			},
			policyChecker: &sequentialPolicyChecker{
				responses: []gateway.PolicyCheckResponse{
					{Allowed: false, CurrentLimit: "test limit", Message: "general operation denied"},
				},
			},
			want:    nil,
			wantErr: interfaces.ErrOperationDenied,
		},
		{
			name:  "Create denied by project creation policy",
			seeds: nil,
			args: args{
				cpp: interfaces.CreateProjectParam{
					WorkspaceID:  wid,
					Name:         new("P004"),
					Description:  new("D004"),
					Alias:        new("Test004"),
					RequestRoles: r,
				},
				operator: op,
			},
			policyChecker: &sequentialPolicyChecker{
				responses: []gateway.PolicyCheckResponse{
					{Allowed: true, CurrentLimit: "test limit", Message: "general operation allowed"},
					{Allowed: false, CurrentLimit: "test limit", Message: "project creation denied"},
				},
			},
			want:    nil,
			wantErr: interfaces.ErrProjectCreationLimitExceeded,
		},
		{
			name:  "Create with both policies allowed",
			seeds: nil,
			args: args{
				cpp: interfaces.CreateProjectParam{
					WorkspaceID:  wid,
					Name:         new("P005"),
					Description:  new("D005"),
					Alias:        new("Test005"),
					RequestRoles: r,
				},
				operator: op,
			},
			policyChecker: &sequentialPolicyChecker{
				responses: []gateway.PolicyCheckResponse{
					{Allowed: true, CurrentLimit: "test limit", Message: "general operation allowed"},
					{Allowed: true, CurrentLimit: "test limit", Message: "project creation allowed"},
				},
			},
			want: project.New().
				NewID().
				Name("P005").
				Alias("Test005").
				Description("D005").
				Workspace(wid).
				RequestRoles(r).
				MustBuild(),
			wantErr: nil,
		},
		{
			name:  "Cerbos permission denied",
			seeds: nil,
			args: args{
				cpp: interfaces.CreateProjectParam{
					WorkspaceID:  wid,
					Name:         new("P006"),
					Description:  new("D006"),
					Alias:        new("Test006"),
					RequestRoles: r,
				},
				operator: op,
			},
			wantErr: interfaces.ErrOperationDenied,
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionCreate, wid).Return(false, nil)
			},
		},
		{
			name:  "Cerbos permission check error",
			seeds: nil,
			args: args{
				cpp: interfaces.CreateProjectParam{
					WorkspaceID:  wid,
					Name:         new("P007"),
					Description:  new("D007"),
					Alias:        new("Test007"),
					RequestRoles: r,
				},
				operator: op,
			},
			wantErr: errors.New("cerbos unavailable"),
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionCreate, wid).Return(false, errors.New("cerbos unavailable"))
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			for _, p := range tc.seeds {
				err := db.Project.Save(ctx, p.Clone())
				assert.NoError(t, err)
			}

			var gateways *gateway.Container
			if tc.policyChecker != nil || tc.setupAuth != nil {
				gateways = &gateway.Container{}
			}
			if tc.policyChecker != nil {
				gateways.PolicyChecker = tc.policyChecker
			}
			if tc.setupAuth != nil {
				ctrl := gomock.NewController(t)
				mockAuth := gatewaymock.NewMockAuthorization(ctrl)
				tc.setupAuth(mockAuth)
				gateways.Authorization = mockAuth
			}
			projectUC := NewProject(db, gateways)

			got, err := projectUC.Create(ctx, tc.args.cpp, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want.Name(), got.Name())
			assert.Equal(t, tc.want.Alias(), got.Alias())
			assert.Equal(t, tc.want.Description(), got.Description())
			assert.Equal(t, tc.want.Workspace(), got.Workspace())
			assert.Equal(t, tc.want.RequestRoles(), got.RequestRoles())

			dbGot, err := db.Project.FindByID(ctx, got.ID())
			assert.NoError(t, err)
			assert.Equal(t, tc.want.Name(), dbGot.Name())
			assert.Equal(t, tc.want.Alias(), dbGot.Alias())
			assert.Equal(t, tc.want.Description(), dbGot.Description())
			assert.Equal(t, tc.want.Workspace(), dbGot.Workspace())
			assert.Equal(t, tc.want.RequestRoles(), dbGot.RequestRoles())
		})
	}
}

func TestProject_Create_GeneratedAlias(t *testing.T) {
	wid := accountdomain.NewWorkspaceID()
	u := user.New().Name("aaa").NewID().Email("aaa@bbb.com").Workspace(wid).MustBuild()
	op := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:             new(u.ID()),
			OwningWorkspaces: []accountdomain.WorkspaceID{wid},
		},
	}

	tests := []struct {
		name  string
		alias *string
	}{
		{name: "omitted alias", alias: nil},
		{name: "empty alias", alias: new("")},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			projectUC := NewProject(db, nil)

			got, err := projectUC.Create(ctx, interfaces.CreateProjectParam{
				WorkspaceID: wid,
				Name:        new("P001"),
				Alias:       tc.alias,
			}, op)
			require.NoError(t, err)
			assert.Equal(t, "p-"+got.ID().String(), got.Alias())
			assert.True(t, project.CheckAliasPattern(got.Alias()))

			dbGot, err := db.Project.FindByID(ctx, got.ID())
			require.NoError(t, err)
			assert.Equal(t, got.Alias(), dbGot.Alias())
		})
	}

	t.Run("two projects without alias in the same workspace", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		db := memory.New()
		projectUC := NewProject(db, nil)

		p1, err := projectUC.Create(ctx, interfaces.CreateProjectParam{WorkspaceID: wid, Name: new("P001")}, op)
		require.NoError(t, err)
		p2, err := projectUC.Create(ctx, interfaces.CreateProjectParam{WorkspaceID: wid, Name: new("P002")}, op)
		require.NoError(t, err)

		assert.Equal(t, "p-"+p1.ID().String(), p1.Alias())
		assert.Equal(t, "p-"+p2.ID().String(), p2.Alias())
	})
}

func TestProject_Update(t *testing.T) {
	now := util.Now()
	defer util.MockNow(now)()

	wid1 := accountdomain.NewWorkspaceID()
	wid2 := accountdomain.NewWorkspaceID()
	wid3 := accountdomain.NewWorkspaceID()
	r1 := []workspace.Role{workspace.RoleOwner}
	r2 := []workspace.Role{workspace.RoleOwner, workspace.RoleMaintainer}

	pid1 := id.NewProjectID()
	p1 := project.New().ID(pid1).Workspace(wid1).RequestRoles(r1).UpdatedAt(now.Add(-time.Hour)).MustBuild()

	pid2 := id.NewProjectID()
	p2 := project.New().ID(pid2).Workspace(wid1).RequestRoles(r2).Alias("testAlias").UpdatedAt(now.Add(-time.Minute)).MustBuild()

	// Project with explicit private visibility for policy test
	pid3 := id.NewProjectID()
	p3 := project.New().ID(pid3).Workspace(wid2).RequestRoles(r1).
		Accessibility(project.NewPrivateAccessibility(project.PublicationSettings{}, nil)).
		UpdatedAt(now.Add(-time.Second)).MustBuild()

	pid4 := id.NewProjectID()
	p4 := project.New().ID(pid4).Workspace(wid3).RequestRoles(r2).Alias("testAlias-2").UpdatedAt(now.Add(-time.Minute)).MustBuild()

	u := user.New().Name("aaa").NewID().Email("aaa@bbb.com").Workspace(wid1).MustBuild()
	op := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               new(u.ID()),
			ReadableWorkspaces: []accountdomain.WorkspaceID{wid1, wid2, wid3},
			OwningWorkspaces:   []accountdomain.WorkspaceID{wid1, wid2},
		},
	}

	type args struct {
		upp      interfaces.UpdateProjectParam
		operator *usecase.Operator
	}
	tests := []struct {
		name           string
		seeds          project.List
		args           args
		want           *project.Project
		mockProjectErr bool
		policyChecker  gateway.PolicyChecker
		wantErr        error
		setupAuth      func(mock *gatewaymock.MockAuthorization)
	}{
		{
			name:  "update",
			seeds: project.List{p1, p2},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID:           p1.ID(),
					Name:         new("test123"),
					Description:  new("desc321"),
					Alias:        new("alias"),
					RequestRoles: r1,
				},
				operator: op,
			},
			want: project.New().
				ID(pid1).
				Workspace(wid1).
				Name("test123").
				Description("desc321").
				Alias("alias").
				RequestRoles(r1).
				UpdatedAt(now).
				MustBuild(),
			wantErr: nil,
		},
		{
			name:  "update a project that op does not owen its workspace should return operation denied",
			seeds: project.List{p1, p2, p3, p4},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID:          p4.ID(),
					Name:        new("test123"),
					Description: new("desc321"),
					Alias:       new("alias"),
				},
				operator: op,
			},
			want:    nil,
			wantErr: interfaces.ErrOperationDenied,
		},
		{
			name:  "update duplicated alias on different workspaces",
			seeds: project.List{p1, p2, p3, p4},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID:    p3.ID(),
					Alias: new("testAlias"),
				},
				operator: op,
			},
			want: project.New().ID(pid3).Workspace(wid2).RequestRoles(r1).Alias("testAlias").
				Accessibility(project.NewPrivateAccessibility(project.PublicationSettings{}, nil)).
				UpdatedAt(now).MustBuild(),
			wantErr: nil,
		},
		{
			name:  "update duplicated alias on same workspace",
			seeds: project.List{p1, p2, p3},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID:    p1.ID(),
					Alias: new("testAlias"),
					Accessibility: &interfaces.AccessibilityParam{
						Visibility: lo.ToPtr(project.VisibilityPublic),
					},
				},
				operator: op,
			},
			want:    nil,
			wantErr: interfaces.ErrProjectAliasAlreadyUsed,
		},
		{
			name:  "update publication",
			seeds: project.List{p1, p2},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID: p1.ID(),
					Accessibility: &interfaces.AccessibilityParam{
						Visibility: lo.ToPtr(project.VisibilityPublic),
					},
				},
				operator: op,
			},
			want: project.New().
				ID(pid1).
				Workspace(wid1).
				UpdatedAt(now).
				Accessibility(project.NewPublicAccessibility()).
				RequestRoles(r1).
				MustBuild(),
		},
		{
			name:  "update skip roles",
			seeds: project.List{p1, p2},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID:           p1.ID(),
					RequestRoles: r2,
				},
				operator: op,
			},
			want: project.New().
				ID(pid1).
				Workspace(wid1).
				RequestRoles(r2).
				UpdatedAt(now).
				MustBuild(),
			wantErr: nil,
		},
		{
			name:  "update visibility change",
			seeds: project.List{p1, p2},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID: p1.ID(),
					Accessibility: &interfaces.AccessibilityParam{
						Visibility: lo.ToPtr(project.VisibilityPublic),
					},
				},
				operator: op,
			},
			want: project.New().
				ID(pid1).
				Workspace(wid1).
				RequestRoles(r1).
				UpdatedAt(now).
				Accessibility(project.NewPublicAccessibility()).
				MustBuild(),
			wantErr: nil,
		},
		{
			name:  "update visibility change exceeds limit",
			seeds: project.List{p3},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID: p3.ID(),
					Accessibility: &interfaces.AccessibilityParam{
						Visibility: lo.ToPtr(project.VisibilityPublic),
					},
				},
				operator: op,
			},
			policyChecker: &conditionalPolicyChecker{
				generalOpAllowed: true,  // Allow general operation
				publicAllowed:    false, // But deny public project creation
				privateAllowed:   true,
			},
			want:    nil,
			wantErr: interfaces.ErrProjectCreationLimitExceeded,
		},
		{
			name: "mock error",
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID:           p1.ID(),
					RequestRoles: r2,
				},
				operator: op,
			},
			wantErr:        errors.New("test"),
			mockProjectErr: true,
		},
		{
			name:  "update readme",
			seeds: project.List{p1, p2},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID:     p1.ID(),
					Readme: new("new readme"),
				},
				operator: op,
			},
			wantErr: nil,
			want: project.New().
				ID(pid1).
				Workspace(wid1).
				RequestRoles(r1).
				Readme("new readme").
				UpdatedAt(now).
				MustBuild(),
		},
		{
			name:  "update readme on limited plan",
			seeds: project.List{p1, p2},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID:     p1.ID(),
					Readme: new("new readme"),
				},
				operator: op,
			},
			policyChecker: &conditionalPolicyChecker{
				generalOpAllowed: true,  // Allow general operation
				publicAllowed:    false, // Other limits don't matter for readme updates
				privateAllowed:   false,
			},
			wantErr: nil,
			want: project.New().
				ID(pid1).
				Workspace(wid1).
				RequestRoles(r1).
				Readme("new readme").
				UpdatedAt(now).
				MustBuild(),
		},
		{
			name:  "update denied by general operation policy",
			seeds: project.List{p1},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID:   p1.ID(),
					Name: new("Updated Name"),
				},
				operator: op,
			},
			policyChecker: &sequentialPolicyChecker{
				responses: []gateway.PolicyCheckResponse{
					{Allowed: false, CurrentLimit: "test limit", Message: "general operation denied"},
				},
			},
			want:    nil,
			wantErr: interfaces.ErrOperationDenied,
		},
		{
			name:  "Cerbos permission denied",
			seeds: project.List{p1},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID:   p1.ID(),
					Name: new("Updated Name"),
				},
				operator: op,
			},
			wantErr: interfaces.ErrOperationDenied,
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionUpdate, wid1).Return(false, nil)
			},
		},
		{
			name:  "Cerbos permission check error",
			seeds: project.List{p1},
			args: args{
				upp: interfaces.UpdateProjectParam{
					ID:   p1.ID(),
					Name: new("Updated Name"),
				},
				operator: op,
			},
			wantErr: errors.New("cerbos unavailable"),
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionUpdate, wid1).Return(false, errors.New("cerbos unavailable"))
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// t.Parallel()

			ctx := context.Background()
			db := memory.New()
			if tc.mockProjectErr {
				memory.SetProjectError(db.Project, tc.wantErr)
			}
			for _, p := range tc.seeds {
				require.NoError(t, db.Project.Save(ctx, p.Clone()))
			}

			var gateways *gateway.Container
			if tc.policyChecker != nil || tc.setupAuth != nil {
				gateways = &gateway.Container{}
			}
			if tc.policyChecker != nil {
				gateways.PolicyChecker = tc.policyChecker
			}
			if tc.setupAuth != nil {
				ctrl := gomock.NewController(t)
				mockAuth := gatewaymock.NewMockAuthorization(ctrl)
				tc.setupAuth(mockAuth)
				gateways.Authorization = mockAuth
			}
			projectUC := NewProject(db, gateways)

			got, err := projectUC.Update(ctx, tc.args.upp, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProject_UpdatePostingSettings_RoleEnforcement(t *testing.T) {
	t.Parallel()

	wid := accountdomain.NewWorkspaceID()
	pid := id.NewProjectID()
	p := project.New().ID(pid).Workspace(wid).MustBuild()
	uid := accountdomain.NewUserID()

	postingParam := &interfaces.AccessibilityParam{
		Posting: &interfaces.PostingSettingsParam{
			AllowedOrigins: []string{"https://example.com"},
		},
	}

	makeOp := func(readable, writable, maintainable, owning []accountdomain.WorkspaceID) *usecase.Operator {
		return &usecase.Operator{
			AcOperator: &accountusecase.Operator{
				User:                   new(uid),
				ReadableWorkspaces:     readable,
				WritableWorkspaces:     writable,
				MaintainableWorkspaces: maintainable,
				OwningWorkspaces:       owning,
			},
		}
	}

	tests := []struct {
		name    string
		op      *usecase.Operator
		wantErr error
	}{
		{
			name:    "Owner can update posting settings",
			op:      makeOp(nil, nil, nil, []accountdomain.WorkspaceID{wid}),
			wantErr: nil,
		},
		{
			name:    "Maintainer can update posting settings",
			op:      makeOp(nil, nil, []accountdomain.WorkspaceID{wid}, nil),
			wantErr: nil,
		},
		{
			// Writer corresponds to the Editor role in the UI — can write items but cannot change accessibility
			name:    "Editor (Writer) is rejected",
			op:      makeOp([]accountdomain.WorkspaceID{wid}, []accountdomain.WorkspaceID{wid}, nil, nil),
			wantErr: interfaces.ErrOperationDenied,
		},
		{
			// Reader has no write access at all; rejected by the outer WithWritableWorkspaces guard
			name:    "Reader is rejected",
			op:      makeOp([]accountdomain.WorkspaceID{wid}, nil, nil, nil),
			wantErr: interfaces.ErrOperationDenied,
		},
		{
			// No workspace membership at all — rejected by the outer WithWritableWorkspaces guard
			name:    "Unauthenticated caller is rejected",
			op:      makeOp(nil, nil, nil, nil),
			wantErr: interfaces.ErrOperationDenied,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			assert.NoError(t, db.Project.Save(ctx, p.Clone()))

			projectUC := NewProject(db, nil)
			_, err := projectUC.Update(ctx, interfaces.UpdateProjectParam{
				ID:            pid,
				Accessibility: postingParam,
			}, tc.op)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestProject_CheckAlias(t *testing.T) {
	wid1 := accountdomain.NewWorkspaceID()
	wid2 := accountdomain.NewWorkspaceID()

	pid1 := id.NewProjectID()
	p1 := project.New().ID(pid1).Workspace(wid1).Alias("test123").MustBuild()

	pid2 := id.NewProjectID()
	p2 := project.New().ID(pid2).Workspace(wid2).MustBuild()

	u := user.New().Name("aaa").NewID().Email("aaa@bbb.com").Workspace(wid1).MustBuild()
	op := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               new(u.ID()),
			ReadableWorkspaces: []accountdomain.WorkspaceID{wid1, wid2},
		},
	}

	type args struct {
		workspace workspace.ID
		alias     string
		operator  *usecase.Operator
	}
	tests := []struct {
		name    string
		seeds   project.List
		args    args
		want    bool
		wantErr error
	}{
		{
			name:  "not available alias on same workspace",
			seeds: project.List{p1, p2},
			args: args{
				workspace: wid1,
				alias:     "test123",
				operator:  op,
			},
			want:    false,
			wantErr: nil,
		},
		{
			name:  "available alias on diffrent workspace",
			seeds: project.List{p1, p2},
			args: args{
				workspace: wid2,
				alias:     "test123",
				operator:  op,
			},
			want:    true,
			wantErr: nil,
		},
		{
			name:  "Check not found",
			seeds: project.List{p1, p2},
			args: args{
				alias:    "321test",
				operator: op,
			},
			want:    true,
			wantErr: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			for _, p := range tc.seeds {
				err := db.Project.Save(ctx, p.Clone())
				assert.NoError(t, err)
			}
			projectUC := NewProject(db, nil)

			got, err := projectUC.CheckAlias(ctx, tc.args.workspace, tc.args.alias)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProject_Delete(t *testing.T) {
	wid1 := accountdomain.NewWorkspaceID()
	wid2 := accountdomain.NewWorkspaceID()

	pid1 := id.NewProjectID()
	p1 := project.New().ID(pid1).Workspace(wid1).MustBuild()

	pid2 := id.NewProjectID()
	p2 := project.New().ID(pid2).Workspace(wid2).MustBuild()

	pid3 := id.NewProjectID()
	p3 := project.New().ID(pid3).Workspace(wid1).MustBuild()

	modelOf := func(pid id.ProjectID) *model.Model {
		return model.New().NewID().Schema(id.NewSchemaID()).Key(id.RandomKey()).Project(pid).MustBuild()
	}
	groupOf := func(pid id.ProjectID) *group.Group {
		return group.New().NewID().Name("g").Schema(id.NewSchemaID()).Key(id.RandomKey()).Project(pid).MustBuild()
	}

	u := user.New().Name("aaa").NewID().Email("aaa@bbb.com").Workspace(wid1).MustBuild()
	op := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               new(u.ID()),
			ReadableWorkspaces: []accountdomain.WorkspaceID{wid1, wid2},
			WritableWorkspaces: []accountdomain.WorkspaceID{wid1},
		},
	}

	opOwner := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               new(u.ID()),
			ReadableWorkspaces: []accountdomain.WorkspaceID{wid1, wid2},
			WritableWorkspaces: []accountdomain.WorkspaceID{wid1},
			OwningWorkspaces:   []accountdomain.WorkspaceID{wid1},
		},
	}

	type args struct {
		id       id.ProjectID
		operator *usecase.Operator
	}
	tests := []struct {
		name           string
		seeds          project.List
		modelsSeeds    model.List
		groupsSeeds    group.List
		args           args
		mockProjectErr bool
		modelErr       error
		groupErr       error
		wantKept       bool
		policyChecker  gateway.PolicyChecker
		wantErr        error
		setupAuth      func(mock *gatewaymock.MockAuthorization)
	}{
		{
			name:  "delete",
			seeds: project.List{p1, p2},
			args: args{
				id:       pid1,
				operator: opOwner,
			},
			wantErr: nil,
		},
		{
			name:        "delete rejected when project has models",
			seeds:       project.List{p1, p2},
			modelsSeeds: model.List{modelOf(pid1)},
			args: args{
				id:       pid1,
				operator: opOwner,
			},
			wantErr:  interfaces.ErrProjectHasModels,
			wantKept: true,
		},
		{
			name:        "delete rejected when project has groups",
			seeds:       project.List{p1, p2},
			groupsSeeds: group.List{groupOf(pid1)},
			args: args{
				id:       pid1,
				operator: opOwner,
			},
			wantErr:  interfaces.ErrProjectHasGroups,
			wantKept: true,
		},
		{
			name:        "delete rejected when project has both models and groups",
			seeds:       project.List{p1},
			modelsSeeds: model.List{modelOf(pid1)},
			groupsSeeds: group.List{groupOf(pid1)},
			args: args{
				id:       pid1,
				operator: opOwner,
			},
			wantErr:  interfaces.ErrProjectHasModels,
			wantKept: true,
		},
		{
			name:        "delete not blocked by models and groups of another project",
			seeds:       project.List{p1, p3},
			modelsSeeds: model.List{modelOf(pid3)},
			groupsSeeds: group.List{groupOf(pid3)},
			args: args{
				id:       pid1,
				operator: opOwner,
			},
			wantErr: nil,
		},
		{
			name:  "model repository error",
			seeds: project.List{p1},
			args: args{
				id:       pid1,
				operator: opOwner,
			},
			modelErr: errors.New("model error"),
			wantErr:  errors.New("model error"),
			wantKept: true,
		},
		{
			name:  "group repository error",
			seeds: project.List{p1},
			args: args{
				id:       pid1,
				operator: opOwner,
			},
			groupErr: errors.New("group error"),
			wantErr:  errors.New("group error"),
			wantKept: true,
		},
		{
			name:  "delete not found",
			seeds: project.List{p1, p2},
			args: args{
				id:       id.NewProjectID(),
				operator: op,
			},
			wantErr: rerror.ErrNotFound,
		},
		{
			name:  "delete operation denied",
			seeds: project.List{},
			args: args{
				id:       pid2,
				operator: op,
			},
			wantErr: rerror.ErrNotFound,
		},
		{
			name:  "delete operation denied 2",
			seeds: project.List{},
			args: args{
				id:       pid1,
				operator: op,
			},
			wantErr: rerror.ErrNotFound,
		},
		{
			name: "mock error",
			args: args{
				id:       pid1,
				operator: op,
			},
			wantErr:        errors.New("test"),
			mockProjectErr: true,
		},
		{
			name:  "delete denied by general operation policy",
			seeds: project.List{p1},
			args: args{
				id:       pid1,
				operator: opOwner,
			},
			policyChecker: &sequentialPolicyChecker{
				responses: []gateway.PolicyCheckResponse{
					{Allowed: false, CurrentLimit: "test limit", Message: "general operation denied"},
				},
			},
			wantErr: interfaces.ErrOperationDenied,
		},
		{
			name:  "Cerbos permission denied",
			seeds: project.List{p1},
			args: args{
				id:       pid1,
				operator: opOwner,
			},
			wantErr: interfaces.ErrOperationDenied,
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionDelete, wid1).Return(false, nil)
			},
		},
		{
			name:  "Cerbos permission check error",
			seeds: project.List{p1},
			args: args{
				id:       pid1,
				operator: opOwner,
			},
			wantErr: errors.New("cerbos unavailable"),
			setupAuth: func(mock *gatewaymock.MockAuthorization) {
				mock.EXPECT().CheckPermission(gomock.Any(), rbac.ResourceProject, rbac.ActionDelete, wid1).Return(false, errors.New("cerbos unavailable"))
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			if tc.mockProjectErr {
				memory.SetProjectError(db.Project, tc.wantErr)
			}
			for _, p := range tc.seeds {
				err := db.Project.Save(ctx, p.Clone())
				assert.NoError(t, err)
			}
			for _, m := range tc.modelsSeeds {
				require.NoError(t, db.Model.Save(ctx, m))
			}
			for _, g := range tc.groupsSeeds {
				require.NoError(t, db.Group.Save(ctx, g))
			}
			if tc.modelErr != nil {
				memory.SetModelError(db.Model, tc.modelErr)
			}
			if tc.groupErr != nil {
				memory.SetGroupError(db.Group, tc.groupErr)
			}

			var gateways *gateway.Container
			if tc.policyChecker != nil || tc.setupAuth != nil {
				gateways = &gateway.Container{}
			}
			if tc.policyChecker != nil {
				gateways.PolicyChecker = tc.policyChecker
			}
			if tc.setupAuth != nil {
				ctrl := gomock.NewController(t)
				mockAuth := gatewaymock.NewMockAuthorization(ctrl)
				tc.setupAuth(mockAuth)
				gateways.Authorization = mockAuth
			}
			projectUC := NewProject(db, gateways)

			err := projectUC.Delete(ctx, tc.args.id, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				if tc.wantKept {
					_, err = db.Project.FindByID(ctx, tc.args.id)
					assert.NoError(t, err, "project must be kept when deletion is rejected")
				}
				return
			}
			assert.NoError(t, err)

			_, err = db.Project.FindByID(ctx, tc.args.id)
			assert.Equal(t, rerror.ErrNotFound, err)
		})
	}
}

// conditionalPolicyChecker allows different responses for different check types
type conditionalPolicyChecker struct {
	publicAllowed    bool
	privateAllowed   bool
	generalOpAllowed bool
	shouldError      bool
	errorType        gateway.PolicyCheckType
}

func (c *conditionalPolicyChecker) CheckPolicy(ctx context.Context, req gateway.PolicyCheckRequest) (*gateway.PolicyCheckResponse, error) {
	if c.shouldError && req.CheckType == c.errorType {
		return nil, errors.New("policy check error")
	}

	var allowed bool
	switch req.CheckType {
	case gateway.PolicyCheckGeneralOperationAllowed:
		allowed = c.generalOpAllowed
	case gateway.PolicyCheckGeneralPublicProjectCreation:
		allowed = c.publicAllowed
	case gateway.PolicyCheckGeneralPrivateProjectCreation:
		allowed = c.privateAllowed
	default:
		allowed = true
	}

	return &gateway.PolicyCheckResponse{
		Allowed:      allowed,
		CheckType:    req.CheckType,
		CurrentLimit: "test limit",
		Message:      "test message",
		Value:        req.Value,
	}, nil
}

func TestProject_CheckProjectLimits(t *testing.T) {
	wid1 := accountdomain.NewWorkspaceID()
	wid2 := accountdomain.NewWorkspaceID()

	u := user.New().Name("test").NewID().Email("test@test.com").Workspace(wid1).MustBuild()

	// Valid operator with access to wid1
	validOp := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               new(u.ID()),
			ReadableWorkspaces: []accountdomain.WorkspaceID{wid1},
		},
	}

	// Invalid operator (no user)
	invalidOp := &usecase.Operator{
		AcOperator: &accountusecase.Operator{},
	}

	// Operator without workspace access
	noAccessOp := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               new(u.ID()),
			ReadableWorkspaces: []accountdomain.WorkspaceID{wid2}, // different workspace
		},
	}

	tests := []struct {
		name          string
		workspaceID   accountdomain.WorkspaceID
		operator      *usecase.Operator
		policyChecker gateway.PolicyChecker
		want          *interfaces.ProjectLimitsResult
		wantErr       error
	}{
		{
			name:        "invalid operator",
			workspaceID: wid1,
			operator:    invalidOp,
			want:        nil,
			wantErr:     interfaces.ErrInvalidOperator,
		},
		{
			name:        "no workspace access",
			workspaceID: wid1,
			operator:    noAccessOp,
			want:        nil,
			wantErr:     interfaces.ErrOperationDenied,
		},
		{
			name:          "no policy checker - default allow",
			workspaceID:   wid1,
			operator:      validOp,
			policyChecker: nil,
			want: &interfaces.ProjectLimitsResult{
				PublicProjectsAllowed:  true,
				PrivateProjectsAllowed: true,
			},
			wantErr: nil,
		},
		{
			name:        "both projects allowed",
			workspaceID: wid1,
			operator:    validOp,
			policyChecker: &conditionalPolicyChecker{
				generalOpAllowed: true,
				publicAllowed:    true,
				privateAllowed:   true,
			},
			want: &interfaces.ProjectLimitsResult{
				PublicProjectsAllowed:  true,
				PrivateProjectsAllowed: true,
			},
			wantErr: nil,
		},
		{
			name:        "only public projects allowed",
			workspaceID: wid1,
			operator:    validOp,
			policyChecker: &conditionalPolicyChecker{
				generalOpAllowed: true,
				publicAllowed:    true,
				privateAllowed:   false,
			},
			want: &interfaces.ProjectLimitsResult{
				PublicProjectsAllowed:  true,
				PrivateProjectsAllowed: false,
			},
			wantErr: nil,
		},
		{
			name:        "only private projects allowed",
			workspaceID: wid1,
			operator:    validOp,
			policyChecker: &conditionalPolicyChecker{
				generalOpAllowed: true,
				publicAllowed:    false,
				privateAllowed:   true,
			},
			want: &interfaces.ProjectLimitsResult{
				PublicProjectsAllowed:  false,
				PrivateProjectsAllowed: true,
			},
			wantErr: nil,
		},
		{
			name:        "both projects denied",
			workspaceID: wid1,
			operator:    validOp,
			policyChecker: &conditionalPolicyChecker{
				generalOpAllowed: true,
				publicAllowed:    false,
				privateAllowed:   false,
			},
			want: &interfaces.ProjectLimitsResult{
				PublicProjectsAllowed:  false,
				PrivateProjectsAllowed: false,
			},
			wantErr: nil,
		},
		{
			name:        "public policy check error",
			workspaceID: wid1,
			operator:    validOp,
			policyChecker: &conditionalPolicyChecker{
				generalOpAllowed: true,
				publicAllowed:    true,
				privateAllowed:   true,
				shouldError:      true,
				errorType:        gateway.PolicyCheckGeneralPublicProjectCreation,
			},
			want:    nil,
			wantErr: errors.New("policy check error"),
		},
		{
			name:        "private policy check error",
			workspaceID: wid1,
			operator:    validOp,
			policyChecker: &conditionalPolicyChecker{
				generalOpAllowed: true,
				publicAllowed:    true,
				privateAllowed:   true,
				shouldError:      true,
				errorType:        gateway.PolicyCheckGeneralPrivateProjectCreation,
			},
			want:    nil,
			wantErr: errors.New("policy check error"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()

			var gateways *gateway.Container
			if tc.policyChecker != nil {
				gateways = &gateway.Container{
					PolicyChecker: tc.policyChecker,
				}
			}

			projectUC := NewProject(db, gateways)

			got, err := projectUC.CheckProjectLimits(ctx, tc.workspaceID, tc.operator)

			if tc.wantErr != nil {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr.Error())
				assert.Nil(t, got)
				return
			}

			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProject_StarProject(t *testing.T) {
	now := util.Now()
	defer util.MockNow(now)()

	wid1 := accountdomain.NewWorkspaceID()
	w1 := workspace.New().ID(wid1).MustBuild()
	wid2 := accountdomain.NewWorkspaceID()
	w2 := workspace.New().ID(wid2).MustBuild()

	u1 := user.New().Name("user1").NewID().Email("user1@test.com").Workspace(wid1).MustBuild()
	u1ID := u1.ID()

	u2 := user.New().Name("user2").NewID().Email("user2@test.com").Workspace(wid2).MustBuild()
	u2ID := u2.ID()

	pid1 := id.NewProjectID()
	p1 := project.New().ID(pid1).Workspace(wid1).Alias("test-project").UpdatedAt(now.Add(-time.Hour)).MustBuild()

	pid2 := id.NewProjectID()
	p2 := project.New().ID(pid2).Workspace(wid2).UpdatedAt(now.Add(-time.Hour)).MustBuild()

	u1Op := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               new(u1ID),
			ReadableWorkspaces: []accountdomain.WorkspaceID{wid1},
			WritableWorkspaces: []accountdomain.WorkspaceID{wid1},
		},
	}

	u2Op := &usecase.Operator{
		AcOperator: &accountusecase.Operator{
			User:               new(u2ID),
			ReadableWorkspaces: []accountdomain.WorkspaceID{wid2},
			WritableWorkspaces: []accountdomain.WorkspaceID{wid2},
		},
	}

	invalidOp := &usecase.Operator{
		AcOperator: &accountusecase.Operator{},
	}

	type args struct {
		wIdOrAlias workspace.IDOrAlias
		pIdOrAlias project.IDOrAlias
		operator   *usecase.Operator
	}
	tests := []struct {
		name           string
		seeds          project.List
		args           args
		want           *project.Project
		mockProjectErr bool
		wantErr        error
	}{
		{
			name:  "star project owned by another user",
			seeds: project.List{p1.Clone()},
			args: args{
				wIdOrAlias: workspace.IDOrAlias(wid1.String()),
				pIdOrAlias: project.IDOrAlias(p1.ID().String()),
				operator:   u2Op,
			},
			want: func() *project.Project {
				p := p1.Clone()
				p.Star(u2ID)
				p.SetUpdatedAt(now.Add(-time.Hour))
				return p
			}(),
			wantErr: nil,
		},
		{
			name:  "star project by ID",
			seeds: project.List{p1.Clone()},
			args: args{
				wIdOrAlias: workspace.IDOrAlias(wid1.String()),
				pIdOrAlias: project.IDOrAlias(pid1.String()),
				operator:   u1Op,
			},
			want: func() *project.Project {
				p := p1.Clone()
				p.Star(u1ID)
				p.SetUpdatedAt(now.Add(-time.Hour))
				return p
			}(),
			wantErr: nil,
		},
		{
			name:  "star project by alias",
			seeds: project.List{p1.Clone()},
			args: args{
				wIdOrAlias: workspace.IDOrAlias(wid1.String()),
				pIdOrAlias: project.IDOrAlias("test-project"),
				operator:   u1Op,
			},
			want: func() *project.Project {
				p := p1.Clone()
				p.Star(u1ID)
				p.SetUpdatedAt(now.Add(-time.Hour))
				return p
			}(),
			wantErr: nil,
		},
		{
			name:  "star project in different workspace",
			seeds: project.List{p2.Clone()},
			args: args{
				wIdOrAlias: workspace.IDOrAlias(wid2.String()),
				pIdOrAlias: project.IDOrAlias(pid2.String()),
				operator:   u1Op,
			},
			want: func() *project.Project {
				p := p2.Clone()
				p.Star(u1ID)
				p.SetUpdatedAt(now.Add(-time.Hour))
				return p
			}(),
			wantErr: nil,
		},
		{
			name:  "invalid operator - no user",
			seeds: project.List{p1.Clone()},
			args: args{
				wIdOrAlias: workspace.IDOrAlias(wid1.String()),
				pIdOrAlias: project.IDOrAlias(pid1.String()),
				operator:   invalidOp,
			},
			want:    nil,
			wantErr: interfaces.ErrInvalidOperator,
		},
		{
			name:  "workspace not found",
			seeds: project.List{p1.Clone()},
			args: args{
				wIdOrAlias: workspace.IDOrAlias(accountdomain.NewWorkspaceID().String()),
				pIdOrAlias: project.IDOrAlias(pid1.String()),
				operator:   u1Op,
			},
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
		{
			name:  "project not found by ID",
			seeds: project.List{},
			args: args{
				wIdOrAlias: workspace.IDOrAlias(wid1.String()),
				pIdOrAlias: project.IDOrAlias(id.NewProjectID().String()),
				operator:   u1Op,
			},
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
		{
			name:  "project not found in the workspace",
			seeds: project.List{},
			args: args{
				wIdOrAlias: workspace.IDOrAlias(wid1.String()),
				pIdOrAlias: project.IDOrAlias(pid2.String()),
				operator:   u1Op,
			},
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
		{
			name:  "project not found by alias",
			seeds: project.List{},
			args: args{
				wIdOrAlias: workspace.IDOrAlias(wid1.String()),
				pIdOrAlias: project.IDOrAlias("non-existent-alias"),
				operator:   u1Op,
			},
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
		{
			name: "repository error on find",
			args: args{
				wIdOrAlias: workspace.IDOrAlias(wid1.String()),
				pIdOrAlias: project.IDOrAlias(pid1.String()),
				operator:   u1Op,
			},
			mockProjectErr: true,
			want:           nil,
			wantErr:        errors.New("test"),
		},
		{
			name: "updated_at should not change when starring",
			seeds: project.List{func() *project.Project {
				p := p1.Clone()
				p.SetUpdatedAt(now.Add(-time.Hour)) // Set to an hour ago
				return p
			}()},
			args: args{
				wIdOrAlias: workspace.IDOrAlias(wid1.String()),
				pIdOrAlias: project.IDOrAlias(pid1.String()),
				operator:   u1Op,
			},
			want: func() *project.Project {
				p := p1.Clone()
				p.Star(u1ID)
				p.SetUpdatedAt(now.Add(-time.Hour)) // Should remain the same
				return p
			}(),
			wantErr: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Removed t.Parallel() to fix user ID consistency issue in unstar test

			ctx := context.Background()
			db := memory.New()
			if tc.mockProjectErr {
				memory.SetProjectError(db.Project, tc.wantErr)
			}
			require.NoError(t, db.Workspace.SaveAll(ctx, workspace.List{w1, w2}))

			for _, p := range tc.seeds {
				require.NoError(t, db.Project.Save(ctx, p))
			}

			projectUC := NewProject(db, nil)

			got, err := projectUC.StarProject(ctx, tc.args.wIdOrAlias, tc.args.pIdOrAlias, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)

			// For star tests, check that the user IS in the starred list
			if tc.wantErr == nil {
				assert.Contains(t, got.StarredBy(), tc.args.operator.AcOperator.User.String())
				assert.Len(t, got.StarredBy(), 1)
			}

			// Verify that UpdatedAt was NOT updated when starring (should remain 1 hour ago)
			expectedTime := now.Add(-time.Hour)
			assert.True(t, got.UpdatedAt().Equal(expectedTime) || got.UpdatedAt().Equal(expectedTime.Truncate(time.Microsecond)),
				"UpdatedAt should remain unchanged: expected %v, got %v", expectedTime, got.UpdatedAt())

			// check db state matches returned project
			dbGot, err := db.Project.FindByID(ctx, got.ID())
			assert.NoError(t, err)
			assert.Equal(t, got, dbGot)
		})
	}
}

func TestProject_FindByWorkspace_Visibility(t *testing.T) {
	t.Parallel()

	w1Id := accountdomain.NewWorkspaceID()
	w2Id := accountdomain.NewWorkspaceID()
	w1 := workspace.New().ID(w1Id).MustBuild()

	privateAcc := project.NewPrivateAccessibility(project.PublicationSettings{}, nil)
	publicAcc := project.NewPublicAccessibility()

	w1p1IdPub := id.NewProjectID()
	w1p1Pub := project.New().ID(w1p1IdPub).Workspace(w1Id).Accessibility(publicAcc).MustBuild()

	w1p2IdPrv := id.NewProjectID()
	w1p2Prv := project.New().ID(w1p2IdPrv).Workspace(w1Id).Accessibility(privateAcc).MustBuild()

	u := user.New().Name("u").NewID().Email("u@test.com").Workspace(w1Id).MustBuild()

	opWithAccess := &usecase.Operator{
		ReadableProjects: project.IDList{w1p2IdPrv},
		AcOperator: &accountusecase.Operator{
			User:               u.ID().Ref(),
			ReadableWorkspaces: []accountdomain.WorkspaceID{w1Id},
		},
	}

	opOther := &usecase.Operator{
		ReadableProjects: project.IDList{},
		WritableProjects: project.IDList{},
		AcOperator: &accountusecase.Operator{
			User:               user.NewID().Ref(),
			ReadableWorkspaces: []accountdomain.WorkspaceID{w2Id},
			WritableWorkspaces: []accountdomain.WorkspaceID{w2Id},
		},
	}

	opNoAccess := &usecase.Operator{
		ReadableProjects: project.IDList{},
		WritableProjects: project.IDList{},
		AcOperator: &accountusecase.Operator{
			User:               u.ID().Ref(),
			ReadableWorkspaces: []accountdomain.WorkspaceID{},
			WritableWorkspaces: []accountdomain.WorkspaceID{},
		},
	}

	machineOp := &usecase.Operator{
		Machine: true,
		AcOperator: &accountusecase.Operator{
			ReadableWorkspaces: []accountdomain.WorkspaceID{w1Id},
		},
	}

	tests := []struct {
		name         string
		op           *usecase.Operator
		attachPublic bool
		workspace    accountdomain.WorkspaceID
		wantIDs      []id.ProjectID
		wantNIDs     []id.ProjectID
	}{
		{
			name:         "nil operator → no restricted access",
			op:           nil,
			attachPublic: false,
			workspace:    w1Id,
			wantIDs:      []id.ProjectID{w1p1IdPub, w1p2IdPrv},
			wantNIDs:     nil,
		},
		{
			name:         "machine operator → all projects",
			op:           machineOp,
			attachPublic: false,
			workspace:    w1Id,
			wantIDs:      []id.ProjectID{w1p1IdPub, w1p2IdPrv},
			wantNIDs:     nil,
		},
		{
			name:         "operator with explicit access → sees private project",
			op:           opWithAccess,
			attachPublic: false,
			workspace:    w1Id,
			wantIDs:      []id.ProjectID{w1p1IdPub, w1p2IdPrv},
			wantNIDs:     nil,
		},
		{
			name:         "operator without explicit access → no projects returned",
			op:           opNoAccess,
			attachPublic: false,
			workspace:    w1Id,
			wantIDs:      []id.ProjectID{},
			wantNIDs:     []id.ProjectID{w1p2IdPrv, w1p1IdPub},
		},
		{
			name:         "other operator without explicit access → no projects returned",
			op:           opOther,
			attachPublic: false,
			workspace:    w1Id,
			wantIDs:      []id.ProjectID{},
			wantNIDs:     []id.ProjectID{w1p2IdPrv, w1p1IdPub},
		},
		{
			name:         "operator without explicit access + attach public project → private project hidden",
			op:           opNoAccess,
			attachPublic: true,
			workspace:    w1Id,
			wantIDs:      []id.ProjectID{w1p1IdPub},
			wantNIDs:     []id.ProjectID{w1p2IdPrv},
		},
		{
			name:         "other operator + attach public → public project only",
			op:           opOther,
			attachPublic: true,
			workspace:    w1Id,
			wantIDs:      []id.ProjectID{w1p1IdPub},
			wantNIDs:     []id.ProjectID{w1p2IdPrv},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			require.NoError(t, db.Workspace.SaveAll(ctx, workspace.List{w1}))
			require.NoError(t, db.Project.Save(ctx, w1p1Pub.Clone()))
			require.NoError(t, db.Project.Save(ctx, w1p2Prv.Clone()))

			filteredDB := db.Filtered(repo.WorkspaceFilterFromOperator(tc.op), repo.ProjectFilterFromOperator(tc.op, tc.attachPublic))
			projectUC := NewProject(filteredDB, nil)
			got, _, err := projectUC.FindByWorkspace(ctx, tc.workspace, nil, tc.op)
			assert.NoError(t, err)

			for _, want := range tc.wantIDs {
				assert.Contains(t, got.IDs(), want)
			}
			for _, notWant := range tc.wantNIDs {
				assert.NotContains(t, got.IDs(), notWant)
			}
		})
	}
}

func TestProject_FindByIDOrAlias_Visibility(t *testing.T) {
	t.Parallel()

	w1Id := accountdomain.NewWorkspaceID()
	w2Id := accountdomain.NewWorkspaceID()
	w1 := workspace.New().ID(w1Id).MustBuild()

	privateAcc := project.NewPrivateAccessibility(project.PublicationSettings{}, nil)
	publicAcc := project.NewPublicAccessibility()

	w1p1IdPub := id.NewProjectID()
	w1p1Pub := project.New().ID(w1p1IdPub).Workspace(w1Id).Accessibility(publicAcc).MustBuild()

	w1p2IdPrv := id.NewProjectID()
	w1p2Prv := project.New().ID(w1p2IdPrv).Workspace(w1Id).Accessibility(privateAcc).MustBuild()

	u := user.New().Name("u").NewID().Email("u@test.com").Workspace(w1Id).MustBuild()

	opWithAccess := &usecase.Operator{
		ReadableProjects: project.IDList{w1p2IdPrv},
		AcOperator: &accountusecase.Operator{
			User:               u.ID().Ref(),
			ReadableWorkspaces: []accountdomain.WorkspaceID{w1Id},
		},
	}

	opOther := &usecase.Operator{
		ReadableProjects: project.IDList{},
		WritableProjects: project.IDList{},
		AcOperator: &accountusecase.Operator{
			User:               user.NewID().Ref(),
			ReadableWorkspaces: []accountdomain.WorkspaceID{w2Id},
			WritableWorkspaces: []accountdomain.WorkspaceID{w2Id},
		},
	}

	opNoAccess := &usecase.Operator{
		ReadableProjects: project.IDList{},
		WritableProjects: project.IDList{},
		AcOperator: &accountusecase.Operator{
			User:               u.ID().Ref(),
			ReadableWorkspaces: []accountdomain.WorkspaceID{},
			WritableWorkspaces: []accountdomain.WorkspaceID{},
		},
	}

	machineOp := &usecase.Operator{
		Machine: true,
		AcOperator: &accountusecase.Operator{
			ReadableWorkspaces: []accountdomain.WorkspaceID{w1Id},
		},
	}

	tests := []struct {
		name         string
		op           *usecase.Operator
		workspace    string
		project      string
		attachPublic bool
		wantErr      bool
	}{
		{
			name:         "nil operator + non-existing project → no restricted access",
			op:           nil,
			attachPublic: false,
			project:      "any",
			workspace:    "any",
			wantErr:      true,
		},
		{
			name:         "nil operator → no restricted access",
			op:           nil,
			attachPublic: false,
			project:      w1p1IdPub.String(),
			workspace:    w1Id.String(),
			wantErr:      false,
		},
		{
			name:         "nil operator → no restricted access",
			op:           nil,
			attachPublic: false,
			project:      w1p2IdPrv.String(),
			workspace:    w1Id.String(),
			wantErr:      false,
		},
		{
			name:         "machine operator → all projects",
			op:           machineOp,
			attachPublic: false,
			project:      w1p1IdPub.String(),
			workspace:    w1Id.String(),
			wantErr:      false,
		},
		{
			name:         "machine operator → all projects",
			op:           machineOp,
			attachPublic: false,
			project:      w1p2IdPrv.String(),
			workspace:    w1Id.String(),
			wantErr:      false,
		},
		{
			name:         "operator with explicit access → sees private project",
			op:           opWithAccess,
			attachPublic: false,
			project:      w1p2IdPrv.String(),
			workspace:    w1Id.String(),
			wantErr:      false,
		},
		{
			name:         "operator without explicit access → no projects returned",
			op:           opNoAccess,
			attachPublic: false,
			project:      w1p1IdPub.String(),
			workspace:    w1Id.String(),
			wantErr:      true,
		},
		{
			name:         "operator without explicit access → no projects returned",
			op:           opNoAccess,
			attachPublic: false,
			project:      w1p2IdPrv.String(),
			workspace:    w1Id.String(),
			wantErr:      true,
		},
		{
			name:         "other operator without explicit access → no projects returned",
			op:           opOther,
			attachPublic: false,
			project:      w1p1IdPub.String(),
			workspace:    w1Id.String(),
			wantErr:      true,
		},
		{
			name:         "other operator without explicit access → no projects returned",
			op:           opOther,
			attachPublic: false,
			project:      w1p2IdPrv.String(),
			workspace:    w1Id.String(),
			wantErr:      true,
		},
		{
			name:         "operator without explicit access + attach public project → private project hidden",
			op:           opNoAccess,
			attachPublic: true,
			project:      w1p1IdPub.String(),
			workspace:    w1Id.String(),
			wantErr:      false,
		},
		{
			name:         "operator without explicit access + attach public project → private project hidden",
			op:           opNoAccess,
			attachPublic: true,
			project:      w1p2IdPrv.String(),
			workspace:    w1Id.String(),
			wantErr:      true,
		},
		{
			name:         "other operator + attach public → public project only",
			op:           opOther,
			attachPublic: true,
			project:      w1p1IdPub.String(),
			workspace:    w1Id.String(),
			wantErr:      false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			require.NoError(t, db.Workspace.SaveAll(ctx, workspace.List{w1}))
			require.NoError(t, db.Project.Save(ctx, w1p1Pub.Clone()))
			require.NoError(t, db.Project.Save(ctx, w1p2Prv.Clone()))

			filteredDB := db.Filtered(repo.WorkspaceFilterFromOperator(tc.op), repo.ProjectFilterFromOperator(tc.op, tc.attachPublic))
			projectUC := NewProject(filteredDB, nil)
			got, err := projectUC.FindByIDOrAlias(ctx, workspace.IDOrAlias(tc.workspace), project.IDOrAlias(tc.project), tc.op)
			if tc.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, got)
		})
	}
}
