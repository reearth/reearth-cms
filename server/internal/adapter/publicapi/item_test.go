package publicapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/reearth/reearth-cms/server/internal/adapter"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/fs"
	"github.com/reearth/reearth-cms/server/internal/infrastructure/memory"
	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/interactor"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/model"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/reearth/reearth-cms/server/pkg/version"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/reearth/reearthx/account/accountdomain/workspace"
	"github.com/reearth/reearthx/account/accountinfrastructure/accountmemory"
	"github.com/reearth/reearthx/account/accountusecase"
	"github.com/reearth/reearthx/account/accountusecase/accountrepo"
	"github.com/reearth/reearthx/rerror"
	"github.com/samber/lo"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupPostingTest(t *testing.T, projectPostingEnabled *bool, allowedOrigins []string, modelPostingEnabled *bool, schemaFields ...*schema.Field) (ctrl *Controller, wAlias, pAlias, mKey string, ctx context.Context) {
	t.Helper()
	ctx = context.Background()

	wid := accountdomain.NewWorkspaceID()
	wAlias = wid.String()
	pid := id.NewProjectID()
	pAlias = pid.String()

	ws := workspace.New().
		ID(accountdomain.WorkspaceID(wid)).
		Name("test-ws").
		Members(map[accountdomain.UserID]workspace.Member{}).
		MustBuild()

	pEnabled := true
	if projectPostingEnabled != nil {
		pEnabled = *projectPostingEnabled
	}
	ps, psErr := project.NewPostingSettings(pEnabled, allowedOrigins)
	require.NoError(t, psErr)
	a11y := project.NewAccessibility(
		project.VisibilityPublic,
		nil,
		ps,
		nil,
	)
	p := project.New().
		ID(pid).
		Workspace(wid).
		Alias(pAlias).
		Name("test-project").
		Accessibility(a11y).
		MustBuild()

	sid := id.NewSchemaID()
	s := schema.New().
		ID(sid).
		Workspace(accountdomain.WorkspaceID(wid)).
		Project(pid).
		Fields(schemaFields).
		MustBuild()

	mEnabled := true
	if modelPostingEnabled != nil {
		mEnabled = *modelPostingEnabled
	}
	mk := id.RandomKey()
	mKey = mk.String()
	m := model.New().
		NewID().
		Schema(sid).
		Key(mk).
		Project(pid).
		PostingEnabled(mEnabled).
		MustBuild()

	db := memory.New()
	wsRepo := accountmemory.NewWorkspace()
	require.NoError(t, wsRepo.Save(ctx, ws))
	require.NoError(t, db.Project.Save(ctx, p))
	require.NoError(t, db.Schema.Save(ctx, s))
	require.NoError(t, db.Model.Save(ctx, m))

	ar := &accountrepo.Container{Workspace: wsRepo}
	uc := interactor.New(db, nil, ar, nil, interactor.ContainerConfig{})

	op := &usecase.Operator{AcOperator: &accountusecase.Operator{}, Anonymous: true}
	ctx = adapter.AttachOperator(ctx, op)
	ctx = adapter.AttachUsecases(ctx, &uc)

	ctrl = NewController(wsRepo, db.Project, &uc)
	return ctrl, wAlias, pAlias, mKey, ctx
}

func TestController_PostItem(t *testing.T) {
	t.Parallel()

	const allowedOrigin = "https://example.com"

	requiredTextField := schema.NewField(schema.NewText(nil).TypeProperty()).
		NewID().Key(id.NewKey("title")).Required(true).MustBuild()
	requiredWithDefaultField := schema.NewField(schema.NewText(nil).TypeProperty()).
		NewID().Key(id.NewKey("status")).Required(true).DefaultValue(value.TypeText.Value("draft").AsMultiple()).MustBuild()
	maxCount := int64(100)
	countsField := schema.NewField(schema.MustNewInteger(nil, &maxCount).TypeProperty()).
		NewID().Key(id.NewKey("counts")).Multiple(true).MustBuild()
	activeField := schema.NewField(schema.NewBool().TypeProperty()).
		NewID().Key(id.NewKey("active")).MustBuild()

	tests := []struct {
		name            string
		schemaFields    []*schema.Field
		body            map[string]any
		mutateAliases   func(wAlias, pAlias, mKey string) (string, string, string)
		wantErr         error
		wantFieldErrors schema.FieldValidationErrors
	}{
		{
			name:         "valid body returns no error",
			schemaFields: []*schema.Field{requiredTextField},
			body:         map[string]any{"title": "hello"},
			wantErr:      nil,
		},
		{
			name:         "empty body missing required field returns field errors",
			schemaFields: []*schema.Field{requiredTextField},
			body:         map[string]any{},
			wantFieldErrors: schema.FieldValidationErrors{
				{Field: requiredTextField.ID().Ref(), Key: requiredTextField.Key().Ref(), Code: schema.FieldValidationCodeRequired, Detail: schema.ErrValueRequired},
			},
		},
		{
			name:         "every problem of the body is reported at once",
			schemaFields: []*schema.Field{requiredTextField, countsField, activeField},
			body: map[string]any{
				"counts": []any{float64(5), "x", float64(200)},
				"active": []any{true},
			},
			wantFieldErrors: schema.FieldValidationErrors{
				{Field: countsField.ID().Ref(), Key: countsField.Key().Ref(), Code: schema.FieldValidationCodeTypeMismatch, Detail: schema.ErrInvalidValue, Index: lo.ToPtr(1)},
				{Field: countsField.ID().Ref(), Key: countsField.Key().Ref(), Code: schema.FieldValidationCodeConstraint, Detail: schema.ErrIntegerFieldMaxExceeded(100), Index: lo.ToPtr(2)},
				{Field: activeField.ID().Ref(), Key: activeField.Key().Ref(), Code: schema.FieldValidationCodeTypeMismatch, Detail: schema.ErrFieldValueMultiple},
				{Field: requiredTextField.ID().Ref(), Key: requiredTextField.Key().Ref(), Code: schema.FieldValidationCodeRequired, Detail: schema.ErrValueRequired},
			},
		},
		{
			name:         "required field with a schema default succeeds without it in the body",
			schemaFields: []*schema.Field{requiredTextField, requiredWithDefaultField},
			body:         map[string]any{"title": "hello"},
			wantErr:      nil,
		},
		{
			name: "unknown workspace returns ErrNotFound",
			mutateAliases: func(_, pAlias, mKey string) (string, string, string) {
				return "nonexistent-workspace", pAlias, mKey
			},
			wantErr: rerror.ErrNotFound,
		},
		{
			name: "unknown project returns ErrNotFound",
			mutateAliases: func(wAlias, _, mKey string) (string, string, string) {
				return wAlias, "nonexistent-project", mKey
			},
			wantErr: rerror.ErrNotFound,
		},
		{
			name: "unknown model returns ErrNotFound",
			mutateAliases: func(wAlias, pAlias, _ string) (string, string, string) {
				return wAlias, pAlias, "nonexistent-model"
			},
			wantErr: rerror.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl, wAlias, pAlias, mKey, ctx := setupPostingTest(t, nil, []string{allowedOrigin}, nil, tt.schemaFields...)
			if tt.mutateAliases != nil {
				wAlias, pAlias, mKey = tt.mutateAliases(wAlias, pAlias, mKey)
			}

			body := tt.body
			if body == nil {
				body = map[string]any{}
			}

			// ValidatePostingAccess now returns the WPM so PostItem avoids a second load.
			wpm, validateErr := ctrl.ValidatePostingAccess(ctx, wAlias, pAlias, mKey, allowedOrigin)
			if validateErr != nil {
				if tt.wantErr != nil {
					assert.ErrorIs(t, validateErr, tt.wantErr)
				} else {
					assert.NoError(t, validateErr)
				}
				return
			}

			result := ctrl.PostItem(ctx, wpm, body)

			if tt.wantErr != nil {
				assert.ErrorIs(t, result.Err, tt.wantErr)
			} else {
				assert.NoError(t, result.Err)
			}
			assert.ElementsMatch(t, tt.wantFieldErrors, result.FieldErrors)
		})
	}
}

func TestController_ValidatePostingAccess(t *testing.T) {
	t.Parallel()

	const allowedOrigin = "https://example.com"

	tests := []struct {
		name                  string
		projectPostingEnabled *bool
		modelPostingEnabled   *bool
		allowedOrigins        []string
		origin                string
		mutateAliases         func(wAlias, pAlias, mKey string) (string, string, string)
		wantErr               error
	}{
		{
			name:           "unknown workspace returns ErrNotFound",
			allowedOrigins: []string{allowedOrigin},
			origin:         allowedOrigin,
			mutateAliases: func(_, pAlias, mKey string) (string, string, string) {
				return "nonexistent-workspace", pAlias, mKey
			},
			wantErr: rerror.ErrNotFound,
		},
		{
			name:                  "project posting disabled returns ErrProjectPostingDisabled",
			projectPostingEnabled: new(false),
			allowedOrigins:        []string{allowedOrigin},
			origin:                allowedOrigin,
			wantErr:               ErrProjectPostingDisabled,
		},
		{
			name:                "model posting disabled returns ErrModelPostingDisabled",
			modelPostingEnabled: new(false),
			allowedOrigins:      []string{allowedOrigin},
			origin:              allowedOrigin,
			wantErr:             ErrModelPostingDisabled,
		},
		{
			name:           "no origins configured returns ErrNoOriginsConfigured",
			allowedOrigins: []string{},
			origin:         allowedOrigin,
			wantErr:        project.ErrNoOriginsConfigured,
		},
		{
			name:           "absent origin skips origin check",
			allowedOrigins: []string{allowedOrigin},
			origin:         "",
			wantErr:        nil,
		},
		{
			name:           "absent origin with no origins configured skips origin check",
			allowedOrigins: []string{},
			origin:         "",
			wantErr:        nil,
		},
		{
			name:           "origin not in list returns ErrOriginNotAllowed",
			allowedOrigins: []string{allowedOrigin},
			origin:         "https://evil.com",
			wantErr:        project.ErrOriginNotAllowed,
		},
		{
			name:           "matching origin returns no error",
			allowedOrigins: []string{allowedOrigin},
			origin:         allowedOrigin,
			wantErr:        nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl, wAlias, pAlias, mKey, ctx := setupPostingTest(t, tt.projectPostingEnabled, tt.allowedOrigins, tt.modelPostingEnabled)
			if tt.mutateAliases != nil {
				wAlias, pAlias, mKey = tt.mutateAliases(wAlias, pAlias, mKey)
			}

			_, err := ctrl.ValidatePostingAccess(ctx, wAlias, pAlias, mKey, tt.origin)

			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestHandler_PostItem(t *testing.T) {
	t.Parallel()

	const allowedOrigin = "https://example.com"

	tests := []struct {
		name                  string
		projectPostingEnabled *bool
		modelPostingEnabled   *bool
		allowedOrigins        []string
		origin                string
		wantStatus            int
		wantErrorCode         string
		wantMessage           string
		wantACOrigin          string
	}{
		{
			name:                  "project posting disabled returns 403",
			projectPostingEnabled: new(false),
			allowedOrigins:        []string{allowedOrigin},
			origin:                allowedOrigin,
			wantStatus:            http.StatusForbidden,
			wantErrorCode:         "posting_disabled",
			wantMessage:           msgPostingDisabled,
		},
		{
			name:                "model posting disabled returns 403",
			modelPostingEnabled: new(false),
			allowedOrigins:      []string{allowedOrigin},
			origin:              allowedOrigin,
			wantStatus:          http.StatusForbidden,
			wantErrorCode:       "model_posting_disabled",
			wantMessage:         msgModelPostingDisabled,
		},
		{
			name:           "no origins configured returns 403",
			allowedOrigins: []string{},
			origin:         allowedOrigin,
			wantStatus:     http.StatusForbidden,
			wantErrorCode:  "origin_not_allowed",
			wantMessage:    msgNoOriginsConfigured,
		},
		{
			name:           "absent origin passes through without CORS header",
			allowedOrigins: []string{allowedOrigin},
			origin:         "",
			wantStatus:     http.StatusAccepted,
		},
		{
			name:           "absent origin with no origins configured passes through",
			allowedOrigins: []string{},
			origin:         "",
			wantStatus:     http.StatusAccepted,
		},
		{
			name:           "origin not in list returns 403",
			allowedOrigins: []string{allowedOrigin},
			origin:         "https://evil.com",
			wantStatus:     http.StatusForbidden,
			wantErrorCode:  "origin_not_allowed",
			wantMessage:    msgOriginNotAllowed,
		},
		{
			name:           "matching origin returns 202 and CORS header",
			allowedOrigins: []string{allowedOrigin},
			origin:         allowedOrigin,
			wantStatus:     http.StatusAccepted,
			wantACOrigin:   allowedOrigin,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl, wAlias, pAlias, mKey, baseCtx := setupPostingTest(t, tt.projectPostingEnabled, tt.allowedOrigins, tt.modelPostingEnabled)

			e := echo.New()
			bodyBytes, _ := json.Marshal(map[string]any{})
			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(bodyBytes))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			rec := httptest.NewRecorder()

			reqCtx := AttachController(baseCtx, ctrl)
			req = req.WithContext(reqCtx)

			c := e.NewContext(req, rec)
			c.SetPathValues(echo.PathValues{
				{Name: "workspace", Value: wAlias},
				{Name: "project", Value: pAlias},
				{Name: "model", Value: mKey},
			})

			err := PostItem()(c)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)

			if tt.wantErrorCode != "" {
				var resp apiErrorResponse
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
				assert.Equal(t, tt.wantErrorCode, resp.Error)
				assert.Equal(t, tt.wantMessage, resp.Message)
			}
			assert.Equal(t, tt.wantACOrigin, rec.Header().Get("Access-Control-Allow-Origin"))
		})
	}
}

func TestHandler_PreflightItem(t *testing.T) {
	t.Parallel()

	const allowedOrigin = "https://example.com"

	tests := []struct {
		name                  string
		projectPostingEnabled *bool
		modelPostingEnabled   *bool
		allowedOrigins        []string
		origin                string
		wantStatus            int
		wantACOrigin          string
		wantErrorCode         string
	}{
		{
			name:           "approved preflight returns 204 and CORS headers",
			allowedOrigins: []string{allowedOrigin},
			origin:         allowedOrigin,
			wantStatus:     http.StatusNoContent,
			wantACOrigin:   allowedOrigin,
		},
		{
			name:                  "project posting disabled returns 403",
			projectPostingEnabled: new(false),
			allowedOrigins:        []string{allowedOrigin},
			origin:                allowedOrigin,
			wantStatus:            http.StatusForbidden,
			wantACOrigin:          "",
			wantErrorCode:         "posting_disabled",
		},
		{
			name:                "model posting disabled returns 403",
			modelPostingEnabled: new(false),
			allowedOrigins:      []string{allowedOrigin},
			origin:              allowedOrigin,
			wantStatus:          http.StatusForbidden,
			wantACOrigin:        "",
			wantErrorCode:       "model_posting_disabled",
		},
		{
			name:           "rejected preflight returns 403 and no CORS headers",
			allowedOrigins: []string{allowedOrigin},
			origin:         "https://evil.com",
			wantStatus:     http.StatusForbidden,
			wantACOrigin:   "",
			wantErrorCode:  "origin_not_allowed",
		},
		{
			name:           "no origins configured rejects preflight",
			allowedOrigins: []string{},
			origin:         allowedOrigin,
			wantStatus:     http.StatusForbidden,
			wantACOrigin:   "",
			wantErrorCode:  "origin_not_allowed",
		},
		{
			name:           "absent origin passes through without CORS headers",
			allowedOrigins: []string{allowedOrigin},
			origin:         "",
			wantStatus:     http.StatusNoContent,
			wantACOrigin:   "",
		},
		{
			name:           "absent origin with no origins configured passes through",
			allowedOrigins: []string{},
			origin:         "",
			wantStatus:     http.StatusNoContent,
			wantACOrigin:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl, wAlias, pAlias, mKey, baseCtx := setupPostingTest(t, tt.projectPostingEnabled, tt.allowedOrigins, tt.modelPostingEnabled)

			e := echo.New()
			req := httptest.NewRequest(http.MethodOptions, "/", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			req.Header.Set("Access-Control-Request-Method", "POST")
			rec := httptest.NewRecorder()

			reqCtx := AttachController(baseCtx, ctrl)
			req = req.WithContext(reqCtx)

			c := e.NewContext(req, rec)
			c.SetPathValues(echo.PathValues{
				{Name: "workspace", Value: wAlias},
				{Name: "project", Value: pAlias},
				{Name: "model", Value: mKey},
			})

			err := PreflightItem()(c)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantACOrigin, rec.Header().Get("Access-Control-Allow-Origin"))

			if tt.wantErrorCode != "" {
				var resp apiErrorResponse
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
				assert.Equal(t, tt.wantErrorCode, resp.Error)
			}

			if tt.wantACOrigin != "" {
				assert.Equal(t, "POST", rec.Header().Get("Access-Control-Allow-Methods"))
				assert.Equal(t, "Content-Type", rec.Header().Get("Access-Control-Allow-Headers"))
				assert.Empty(t, rec.Header().Get("Access-Control-Max-Age"))
			} else {
				assert.Empty(t, rec.Header().Get("Access-Control-Allow-Methods"))
				assert.Empty(t, rec.Header().Get("Access-Control-Allow-Headers"))
			}
		})
	}
}

func TestFieldsFromBody(t *testing.T) {
	t.Parallel()

	textField := schema.NewField(schema.NewText(nil).TypeProperty()).
		NewID().Key(id.NewKey("title")).MustBuild()
	numberTP, err := schema.NewNumber(nil, nil)
	require.NoError(t, err)
	numberField := schema.NewField(numberTP.TypeProperty()).
		NewID().Key(id.NewKey("count")).MustBuild()

	s := schema.New().NewID().
		Workspace(accountdomain.NewWorkspaceID()).
		Project(id.NewProjectID()).
		Fields([]*schema.Field{textField, numberField}).
		MustBuild()

	titleParam := item.FieldInput{Field: textField.ID().Ref(), Key: textField.Key().Ref(), Value: "hello"}
	countParam := item.FieldInput{Field: numberField.ID().Ref(), Key: numberField.Key().Ref(), Value: 42}

	tests := []struct {
		name string
		body map[string]any
		want item.FieldInputList
	}{
		{
			name: "maps known fields by key",
			body: map[string]any{"title": "hello", "count": 42},
			want: item.FieldInputList{titleParam, countParam},
		},
		{
			name: "ignores keys not in schema",
			body: map[string]any{"title": "hello", "unknown": "x"},
			want: item.FieldInputList{titleParam},
		},
		{
			name: "empty body returns empty slice",
			body: map[string]any{},
			want: item.FieldInputList{},
		},
		{
			name: "missing field is not included",
			body: map[string]any{"count": 1},
			want: item.FieldInputList{{Field: numberField.ID().Ref(), Key: numberField.Key().Ref(), Value: 1}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.ElementsMatch(t, tt.want, fieldsFromBody(tt.body, s))
		})
	}
}

type publicReadFixture struct {
	ctrl            *Controller
	ctx             context.Context
	db              *repo.Container
	wAlias, pAlias  string
	pid             id.ProjectID
	model           *model.Model
	publicRef       *model.Model
	privateRef      *model.Model
	publicRefField  *schema.Field
	privateRefField *schema.Field
}

func setupPublicReadTest(t *testing.T) publicReadFixture {
	t.Helper()
	ctx := context.Background()

	wid := accountdomain.NewWorkspaceID()
	pid := id.NewProjectID()
	ws := workspace.New().ID(wid).Name("test-ws").Members(map[accountdomain.UserID]workspace.Member{}).MustBuild()

	newModel := func(fields ...*schema.Field) (*model.Model, *schema.Schema) {
		s := schema.New().NewID().Workspace(wid).Project(pid).Fields(fields).MustBuild()
		m := model.New().NewID().Schema(s.ID()).Key(id.RandomKey()).Project(pid).MustBuild()
		return m, s
	}
	publicRef, publicRefSchema := newModel()
	privateRef, privateRefSchema := newModel()
	publicRefField := schema.NewField(schema.NewReference(publicRef.ID(), publicRefSchema.ID(), nil, nil).TypeProperty()).
		NewID().Key(id.NewKey("public-ref")).Multiple(true).MustBuild()
	privateRefField := schema.NewField(schema.NewReference(privateRef.ID(), privateRefSchema.ID(), nil, nil).TypeProperty()).
		NewID().Key(id.NewKey("private-ref")).MustBuild()
	m, s := newModel(publicRefField, privateRefField)

	p := project.New().ID(pid).Workspace(wid).Alias(pid.String()).Name("test-project").
		Accessibility(project.NewAccessibility(
			project.VisibilityPrivate,
			project.NewPublicationSettings(id.ModelIDList{m.ID(), publicRef.ID()}, true),
			nil,
			nil,
		)).
		MustBuild()

	db := memory.New()
	wsRepo := accountmemory.NewWorkspace()
	require.NoError(t, wsRepo.Save(ctx, ws))
	require.NoError(t, db.Project.Save(ctx, p))
	for _, s := range []*schema.Schema{s, publicRefSchema, privateRefSchema} {
		require.NoError(t, db.Schema.Save(ctx, s))
	}
	for _, m := range []*model.Model{m, publicRef, privateRef} {
		require.NoError(t, db.Model.Save(ctx, m))
	}

	file, err := fs.NewFile(afero.NewMemMapFs(), "https://example.com", false)
	require.NoError(t, err)
	uc := interactor.New(db, &gateway.Container{File: file}, &accountrepo.Container{Workspace: wsRepo}, nil, interactor.ContainerConfig{})
	ctx = adapter.AttachOperator(ctx, &usecase.Operator{AcOperator: &accountusecase.Operator{}, Anonymous: true})
	ctx = adapter.AttachUsecases(ctx, &uc)

	return publicReadFixture{
		ctrl:            NewController(wsRepo, db.Project, &uc),
		ctx:             ctx,
		db:              db,
		wAlias:          wid.String(),
		pAlias:          pid.String(),
		pid:             pid,
		model:           m,
		publicRef:       publicRef,
		privateRef:      privateRef,
		publicRefField:  publicRefField,
		privateRefField: privateRefField,
	}
}

func (f publicReadFixture) saveItem(t *testing.T, m *model.Model, published bool, fields ...*item.Field) *item.Item {
	t.Helper()
	it := item.New().NewID().Schema(m.Schema()).Model(m.ID()).Project(f.pid).
		Thread(id.NewThreadID().Ref()).Anonymous(true).Fields(fields).MustBuild()
	require.NoError(t, f.db.Item.Save(f.ctx, it))
	if published {
		require.NoError(t, f.db.Item.UpdateRef(f.ctx, it.ID(), version.Public, version.Latest.OrVersion().Ref()))
	}
	return it
}

func TestController_GetItem(t *testing.T) {
	t.Parallel()

	f := setupPublicReadTest(t)
	own := f.saveItem(t, f.model, true)
	otherModel := f.saveItem(t, f.publicRef, true)

	tests := []struct {
		name    string
		itemID  id.ItemID
		wantErr error
	}{
		{name: "item of the URL model", itemID: own.ID()},
		{name: "item of another model", itemID: otherModel.ID(), wantErr: rerror.ErrNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := f.ctrl.GetItem(f.ctx, f.wAlias, f.pAlias, f.model.Key().String(), tt.itemID.String())
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.itemID.String(), got.ID)
		})
	}
}

func TestGetReferencedItems(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		publicModels func(f publicReadFixture) id.ModelIDList
		repoErr      error
		want         func(published *item.Item) []string
	}{
		{
			name:         "keeps published items of public models",
			publicModels: func(f publicReadFixture) id.ModelIDList { return id.ModelIDList{f.publicRef.ID()} },
			want:         func(published *item.Item) []string { return []string{published.ID().String()} },
		},
		{
			name:         "no public models",
			publicModels: func(publicReadFixture) id.ModelIDList { return nil },
			want:         func(*item.Item) []string { return []string{} },
		},
		{
			name:         "item load error",
			publicModels: func(f publicReadFixture) id.ModelIDList { return id.ModelIDList{f.publicRef.ID()} },
			repoErr:      errors.New("load failed"),
			want:         func(*item.Item) []string { return []string{} },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := setupPublicReadTest(t)
			published := f.saveItem(t, f.publicRef, true)
			draft := f.saveItem(t, f.publicRef, false)
			privateModel := f.saveItem(t, f.privateRef, true)
			it := f.saveItem(t, f.model, true,
				item.NewField(f.publicRefField.ID(), value.NewMultiple(value.TypeReference, []any{published.ID(), draft.ID()}), nil),
				item.NewField(f.privateRefField.ID(), value.NewMultiple(value.TypeReference, []any{privateModel.ID()}), nil),
			)
			sp, err := adapter.Usecases(f.ctx).Schema.FindByModel(f.ctx, f.model.ID(), nil)
			require.NoError(t, err)
			if tt.repoErr != nil {
				memory.SetItemError(f.db.Item, tt.repoErr)
			}

			got := getReferencedItems(f.ctx, it, sp, tt.publicModels(f), false)
			assert.Equal(t, tt.want(published), lo.Map(got, func(i Item, _ int) string { return i.ID }))
		})
	}
}
