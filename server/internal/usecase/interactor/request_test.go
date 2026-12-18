package interactor

import (
	"context"
	"errors"
	"testing"

	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/model"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/request"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/version"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/rerror"
	"github.com/reearth/reearthx/usecasex"
	"github.com/reearth/reearthx/util"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequest_FindByID(t *testing.T) {
	pid := id.NewProjectID()
	item, _ := request.NewItemWithVersion(id.NewItemID(), version.New().OrRef())
	wid := id.NewWorkspaceID()

	req1 := request.New().
		NewID().
		Workspace(wid).
		Project(pid).
		CreatedBy(id.NewUserID()).
		Thread(id.NewThreadID().Ref()).
		Items(request.ItemList{item}).
		Title("foo").
		MustBuild()
	req2 := request.New().
		NewID().
		Workspace(wid).
		Project(pid).
		CreatedBy(id.NewUserID()).
		Thread(id.NewThreadID().Ref()).
		Items(request.ItemList{item}).
		Title("hoge").
		MustBuild()
	u := user.New().Name("aaa").NewID().Email("aaa@bbb.com").Workspace(wid).MustBuild()
	op := &usecase.Operator{
		AcOperator: &usecase.AccountOperator{
			User: new(u.ID()),
		},
	}

	tests := []struct {
		name  string
		seeds request.List
		args  struct {
			id       id.RequestID
			operator *usecase.Operator
		}
		want           *request.Request
		mockRequestErr bool
		wantErr        error
	}{
		{
			name:  "find 1 of 2",
			seeds: request.List{req1, req2},
			args: struct {
				id       id.RequestID
				operator *usecase.Operator
			}{
				id:       req1.ID(),
				operator: op,
			},
			want:    req1,
			wantErr: nil,
		},
		{
			name:  "find 1 of 0",
			seeds: request.List{},
			args: struct {
				id       id.RequestID
				operator *usecase.Operator
			}{
				id:       req1.ID(),
				operator: op,
			},
			want:    nil,
			wantErr: rerror.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			if tc.mockRequestErr {
				memory.SetRequestError(db.Request, tc.wantErr)
			}
			for _, p := range tc.seeds {
				err := db.Request.Save(ctx, p)
				assert.NoError(t, err)
			}
			requestUC := NewRequest(db, withAccounts(nil))

			got, err := requestUC.FindByID(ctx, tc.args.id, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestRequest_FindByIDs(t *testing.T) {
	pid := id.NewProjectID()
	item, _ := request.NewItemWithVersion(id.NewItemID(), version.New().OrRef())
	wid := id.NewWorkspaceID()

	req1 := request.New().
		NewID().
		Workspace(wid).
		Project(pid).
		CreatedBy(id.NewUserID()).
		Thread(id.NewThreadID().Ref()).
		Items(request.ItemList{item}).
		Title("foo").
		MustBuild()
	req2 := request.New().
		NewID().
		Workspace(wid).
		Project(pid).
		CreatedBy(id.NewUserID()).
		Thread(id.NewThreadID().Ref()).
		Items(request.ItemList{item}).
		Title("hoge").
		MustBuild()
	req3 := request.New().
		NewID().
		Workspace(wid).
		Project(pid).
		CreatedBy(id.NewUserID()).
		Thread(id.NewThreadID().Ref()).
		Items(request.ItemList{item}).
		Title("xxx").
		MustBuild()
	u := user.New().Name("aaa").NewID().Email("aaa@bbb.com").Workspace(wid).MustBuild()
	op := &usecase.Operator{
		AcOperator: &usecase.AccountOperator{
			User: new(u.ID()),
		}}

	tests := []struct {
		name  string
		seeds request.List
		args  struct {
			ids      id.RequestIDList
			operator *usecase.Operator
		}
		want           int
		mockRequestErr bool
		wantErr        error
	}{
		{
			name:  "find 2 of 3",
			seeds: request.List{req1, req2, req3},
			args: struct {
				ids      id.RequestIDList
				operator *usecase.Operator
			}{
				ids:      id.RequestIDList{req1.ID(), req2.ID()},
				operator: op,
			},
			want: 2,
		},
		{
			name:  "find 0 of 3",
			seeds: request.List{req1, req2, req3},
			args: struct {
				ids      id.RequestIDList
				operator *usecase.Operator
			}{
				ids:      id.RequestIDList{id.NewRequestID()},
				operator: op,
			},
			want: 0,
		},
		{
			name:           "mock error",
			mockRequestErr: true,
			wantErr:        errors.New("test"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			if tc.mockRequestErr {
				memory.SetRequestError(db.Request, tc.wantErr)
			}
			for _, p := range tc.seeds {
				err := db.Request.Save(ctx, p)
				assert.NoError(t, err)
			}
			requestUC := NewRequest(db, withAccounts(nil))

			got, err := requestUC.FindByIDs(ctx, tc.args.ids, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, len(got))
		})
	}
}

func TestRequest_FindByProject(t *testing.T) {
	item, _ := request.NewItemWithVersion(id.NewItemID(), version.New().OrRef())
	wid := id.NewWorkspaceID()
	prj := project.New().NewID().Workspace(wid).MustBuild()
	pid := prj.ID()

	req1 := request.New().
		NewID().
		Workspace(id.NewWorkspaceID()).
		Project(pid).
		CreatedBy(id.NewUserID()).
		Thread(id.NewThreadID().Ref()).
		Items(request.ItemList{item}).
		Title("foo").
		MustBuild()
	req2 := request.New().
		NewID().
		Workspace(id.NewWorkspaceID()).
		Project(pid).
		CreatedBy(id.NewUserID()).
		Thread(id.NewThreadID().Ref()).
		Items(request.ItemList{item}).
		State(request.StateDraft).
		Title("hoge").
		MustBuild()
	u := user.New().Name("aaa").NewID().Email("aaa@bbb.com").Workspace(wid).MustBuild()
	op := &usecase.Operator{
		AcOperator: &usecase.AccountOperator{
			User: new(u.ID()),
		}}

	tests := []struct {
		name  string
		seeds request.List
		args  struct {
			pid      id.ProjectID
			filter   interfaces.RequestFilter
			operator *usecase.Operator
		}
		want           int
		mockRequestErr bool
		wantErr        error
	}{
		{
			name:  "must find 2",
			seeds: request.List{req1, req2},
			args: struct {
				pid      id.ProjectID
				filter   interfaces.RequestFilter
				operator *usecase.Operator
			}{
				pid:      pid,
				operator: op,
			},
			want: 2,
		},
		{
			name:  "must find 1",
			seeds: request.List{req1, req2},
			args: struct {
				pid      id.ProjectID
				filter   interfaces.RequestFilter
				operator *usecase.Operator
			}{
				pid: pid,
				filter: interfaces.RequestFilter{
					Keyword: new("foo"),
				},
				operator: op,
			},
			want: 1,
		},
		{
			name:  "must find 1",
			seeds: request.List{req1, req2},
			args: struct {
				pid      id.ProjectID
				filter   interfaces.RequestFilter
				operator *usecase.Operator
			}{
				pid: pid,
				filter: interfaces.RequestFilter{
					State: []request.State{request.StateDraft},
				},
				operator: op,
			},
			want: 1,
		},
		{
			name:           "mock error",
			mockRequestErr: true,
			args: struct {
				pid      id.ProjectID
				filter   interfaces.RequestFilter
				operator *usecase.Operator
			}{
				pid:      pid,
				operator: op,
			},
			wantErr: errors.New("test"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			if tc.mockRequestErr {
				memory.SetRequestError(db.Request, tc.wantErr)
			}
			assert.NoError(t, db.Project.Save(ctx, prj))
			for _, p := range tc.seeds {
				err := db.Request.Save(ctx, p)
				assert.NoError(t, err)
			}
			requestUC := NewRequest(db, withAccounts(nil))

			pagination := usecasex.CursorPagination{First: new(int64(10))}.Wrap()
			got, _, err := requestUC.FindByProject(ctx, tc.args.pid, tc.args.filter, nil, pagination, tc.args.operator)
			if tc.wantErr != nil {
				assert.Equal(t, tc.wantErr, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, len(got))
		})
	}
}

func TestRequest_Approve(t *testing.T) {
	now := util.Now()
	defer util.MockNow(now)()

	// TODO: add error cases
	wid := id.NewWorkspaceID()
	prj := project.New().NewID().MustBuild()
	s := schema.New().NewID().Workspace(id.NewWorkspaceID()).Project(prj.ID()).MustBuild()
	m := model.New().NewID().Schema(s.ID()).RandomKey().MustBuild()
	i := item.New().NewID().Schema(s.ID()).Model(m.ID()).Project(prj.ID()).Thread(id.NewThreadID().Ref()).Anonymous(true).MustBuild()
	u := user.New().Name("aaa").NewID().Email("aaa@bbb.com").Workspace(wid).MustBuild()

	ctx := context.Background()
	db := memory.New()
	// if tc.mockRequestErr {
	//	memory.SetRequestError(db.Request, tc.wantErr)
	// }
	err := db.Project.Save(ctx, prj)
	assert.NoError(t, err)
	err = db.Schema.Save(ctx, s)
	assert.NoError(t, err)
	err = db.Model.Save(ctx, m)
	assert.NoError(t, err)
	err = db.Item.Save(ctx, i)
	assert.NoError(t, err)

	vi, err := db.Item.FindByID(ctx, i.ID(), nil)
	assert.NoError(t, err)
	ri, _ := request.NewItem(i.ID(), new(vi.Version().String()))
	req1 := request.New().
		NewID().
		Workspace(wid).
		Project(prj.ID()).
		Reviewers(id.UserIDList{u.ID()}).
		CreatedBy(id.NewUserID()).
		Thread(id.NewThreadID().Ref()).
		Items(request.ItemList{ri}).
		Title("foo").
		MustBuild()
	op := &usecase.Operator{
		AcOperator: &usecase.AccountOperator{
			User:             new(u.ID()),
			OwningWorkspaces: id.WorkspaceIDList{wid},
		},
	}

	err = db.Request.Save(ctx, req1)
	assert.NoError(t, err)

	requestUC := NewRequest(db, withAccounts(nil))
	_, err = requestUC.Approve(ctx, req1.ID(), op)
	assert.NoError(t, err)

	itemUC := NewItem(db, withAccounts(nil))
	itm, err := itemUC.FindByID(ctx, i.ID(), nil, op)
	assert.NoError(t, err)
	expected := version.MustBeValue(itm.Version(), nil, version.NewRefs(version.Public, version.Latest), now, i)
	assert.Equal(t, expected, itm)
}

func TestRequest_Update(t *testing.T) {
	wid := id.NewWorkspaceID()
	creator := id.NewUserID()
	writer := id.NewUserID()
	reader := id.NewUserID()
	maintainer := id.NewUserID()
	outsider := id.NewUserID()

	ws := workspace.New().ID(wid).Name("ws").Users(map[id.UserID]workspace.UserMember{
		creator:    {Role: workspace.RoleWriter},
		writer:     {Role: workspace.RoleWriter},
		reader:     {Role: workspace.RoleReader},
		maintainer: {Role: workspace.RoleMaintainer},
	}).MustBuild()

	tests := []struct {
		name     string
		operator *usecase.Operator
		wantErr  error
	}{
		{
			name:     "creator with write access",
			operator: &usecase.Operator{AcOperator: &usecase.AccountOperator{User: &creator, WritableWorkspaces: id.WorkspaceIDList{wid}}},
		},
		{
			name:     "maintainer",
			operator: &usecase.Operator{AcOperator: &usecase.AccountOperator{User: &maintainer, MaintainableWorkspaces: id.WorkspaceIDList{wid}}},
		},
		{
			name:     "creator without write access",
			operator: &usecase.Operator{AcOperator: &usecase.AccountOperator{User: &creator, ReadableWorkspaces: id.WorkspaceIDList{wid}}},
			wantErr:  interfaces.ErrOperationDenied,
		},
		{
			name:     "writer who is not the creator",
			operator: &usecase.Operator{AcOperator: &usecase.AccountOperator{User: &writer, WritableWorkspaces: id.WorkspaceIDList{wid}}},
			wantErr:  interfaces.ErrOperationDenied,
		},
		{
			name:     "reader",
			operator: &usecase.Operator{AcOperator: &usecase.AccountOperator{User: &reader, ReadableWorkspaces: id.WorkspaceIDList{wid}}},
			wantErr:  interfaces.ErrOperationDenied,
		},
		{
			name:     "non-member",
			operator: &usecase.Operator{AcOperator: &usecase.AccountOperator{User: &outsider}},
			wantErr:  interfaces.ErrOperationDenied,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			db := memory.New()
			accountsGW := withAccounts(nil)
			require.NoError(t, accounts(accountsGW).SaveWorkspaces(ctx, ws))
			ri, _ := request.NewItemWithVersion(id.NewItemID(), version.New().OrRef())
			req := request.New().
				NewID().
				Workspace(wid).
				Project(id.NewProjectID()).
				CreatedBy(creator).
				Thread(id.NewThreadID().Ref()).
				Items(request.ItemList{ri}).
				Title("before").
				MustBuild()
			require.NoError(t, db.Request.Save(ctx, req))

			_, err := NewRequest(db, accountsGW).Update(ctx, interfaces.UpdateRequestParam{RequestID: req.ID(), Title: lo.ToPtr("after")}, tc.operator)

			saved, findErr := db.Request.FindByID(ctx, req.ID())
			require.NoError(t, findErr)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				assert.Equal(t, "before", saved.Title())
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "after", saved.Title())
		})
	}
}
