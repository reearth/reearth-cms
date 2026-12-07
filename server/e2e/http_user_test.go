package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/reearth/reearth-cms/server/pkg/id"

	adapterhttp "github.com/reearth/reearth-cms/server/internal/adapter/http"
	"github.com/reearth/reearth-cms/server/internal/app"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func baseSeederHTTPUser(ctx context.Context, r *repo.Container, g *gateway.Container) error {
	u := user.New().ID(uId1).
		Name("e2e").
		Email("e2e@e2e.com").
		Auths([]string{"provider"}).
		Theme(user.ThemeDark).
		Lang(language.Japanese).
		Workspace(wId).
		MustBuild()
	u2 := user.New().ID(uId2).
		Name("e2e2").
		Email("e2e2@e2e.com").
		Theme(user.ThemeDark).
		Lang(language.Japanese).
		MustBuild()
	u3 := user.New().ID(uId3).
		Name("e2e2").
		Email("e2e3@e2e.com").
		Theme(user.ThemeDark).
		Lang(language.Japanese).
		MustBuild()
	if err := accounts(g).SaveUsers(ctx, u, u2, u3); err != nil {
		return err
	}

	w := workspace.New().ID(wId).
		Name("e2e").
		Users(map[id.UserID]workspace.UserMember{
			uId1: {Role: workspace.RoleOwner},
		}).
		Integrations(map[workspace.IntegrationID]workspace.IntegrationMember{
			iId1: {Role: workspace.RoleOwner, Active: true},
		}).
		MustBuild()
	if err := accounts(g).SaveWorkspaces(ctx, w); err != nil {
		return err
	}

	return nil
}

func TestSignUp(t *testing.T) {
	e, _, ar := StartServerWithRepos(t, &app.Config{}, true, baseSeederHTTPUser)
	input := &adapterhttp.SignupInput{
		Name:        "name",
		Email:       "test@example.com",
		Password:    "Jwhdpk7diw",
		WorkspaceID: new(wId),
	}
	jsonData, err := json.Marshal(input)
	if err != nil {
		assert.NoError(t, err)
	}
	o := e.POST("/api/signup").
		WithHeader("authorization", "Bearer test").
		WithHeader("Content-Type", "application/json").
		WithBytes(jsonData).Expect().Status(http.StatusOK).JSON().Object()
	o.Value("name").String().IsEqual("name")
	o.Value("email").String().IsEqual("test@example.com")
	o.Value("id").String().NotEmpty()

	u, err := ar.FindUserByEmail(context.Background(), "test@example.com")
	assert.NoError(t, err)
	assert.Equal(t, "name", u.Name())
	assert.Equal(t, wId, u.Workspace())
}
