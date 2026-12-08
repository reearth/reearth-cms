package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/reearth/reearth-cms/server/internal/app"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/rerror"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func baseSeederUser(ctx context.Context, r *repo.Container, g *gateway.Container) error {
	u := user.New().ID(uId1).
		Name("e2e").
		Email("e2e@e2e.com").
		Auths([]string{"reearth"}).
		Workspace(wId).
		Theme(user.ThemeDark).
		Lang(language.English).
		MustBuild()
	u2 := user.New().ID(uId2).
		Name("e2e2").
		Workspace(wId2).
		Email("e2e2@e2e.com").
		Theme(user.ThemeDefault).
		Lang(language.Japanese).
		MustBuild()
	u3 := user.New().ID(uId3).
		Name("e2e3").
		Workspace(wId2).
		Email("e2e3@e2e.com").
		Theme(user.ThemeDefault).
		Lang(language.Japanese).
		MustBuild()
	u4 := user.New().ID(uId4).
		Name("e2e4").
		Workspace(wId).
		Email("e2e4@e2e.com").
		Theme(user.ThemeDefault).
		Lang(language.Japanese).
		MustBuild()
	if err := accounts(g).SaveUsers(ctx, u, u2, u3, u4); err != nil {
		return err
	}

	integrationOwner := workspace.IntegrationMember{Role: workspace.RoleOwner, Active: true, InvitedBy: uId1}
	w := workspace.New().ID(wId).
		Name("e2e").
		Alias("test-workspace").
		Users(map[id.UserID]workspace.UserMember{
			uId1: {Role: workspace.RoleOwner},
			uId4: {Role: workspace.RoleMaintainer},
		}).
		Integrations(map[workspace.IntegrationID]workspace.IntegrationMember{
			iId1: integrationOwner,
		}).
		MustBuild()
	w2 := workspace.New().ID(wId2).
		Name("e2e2").
		Users(map[id.UserID]workspace.UserMember{
			uId1: {Role: workspace.RoleOwner},
			uId3: {Role: workspace.RoleReader},
		}).
		Integrations(map[workspace.IntegrationID]workspace.IntegrationMember{
			iId1: integrationOwner,
		}).
		MustBuild()
	return accounts(g).SaveWorkspaces(ctx, w, w2)
}

func TestUpdateMe(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)
	query := `mutation { updateMe(input: {name: "updated",email:"hoge@test.com",lang: "ja",theme: DEFAULT,password: "Ajsownndww1",passwordConfirmation: "Ajsownndww1"}){ me{ id name email lang theme } }}`
	request := GraphQLRequest{
		Query: query,
	}
	jsonData, err := json.Marshal(request)
	if err != nil {
		assert.NoError(t, err)
	}
	o := e.POST("/api/graphql").
		WithHeader("authorization", "Bearer test").
		WithHeader("Content-Type", "application/json").
		WithHeader("X-Reearth-Debug-User", uId1.String()).
		WithBytes(jsonData).Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("updateMe").Object().Value("me").Object()
	o.Value("name").String().IsEqual("updated")
	o.Value("email").String().IsEqual("hoge@test.com")
	o.Value("lang").String().IsEqual("ja")
	o.Value("theme").String().IsEqual("default")
}

func TestRemoveMyAuth(t *testing.T) {
	e, _, ar := StartServerWithRepos(t, &app.Config{}, true, baseSeederUser)

	u, err := ar.FindUserByID(context.Background(), uId1)
	assert.Nil(t, err)
	assert.Equal(t, []string{"reearth"}, u.Auths())

	query := `mutation { removeMyAuth(input: {auth: "reearth"}){ me{ id name email lang theme } }}`
	request := GraphQLRequest{
		Query: query,
	}
	jsonData, err := json.Marshal(request)
	if err != nil {
		assert.NoError(t, err)
	}
	e.POST("/api/graphql").
		WithHeader("authorization", "Bearer test").
		WithHeader("Content-Type", "application/json").
		WithHeader("X-Reearth-Debug-User", uId1.String()).
		WithBytes(jsonData).Expect().Status(http.StatusOK).JSON().Object()

	u, err = ar.FindUserByID(context.Background(), uId1)
	assert.Nil(t, err)
	assert.NotContains(t, u.Auths(), "reearth")
}

func TestDeleteMe(t *testing.T) {
	e, _, ar := StartServerWithRepos(t, &app.Config{}, true, baseSeederUser)

	u, err := ar.FindUserByID(context.Background(), uId1)
	assert.Nil(t, err)
	assert.NotNil(t, u)

	query := fmt.Sprintf(`mutation { deleteMe(input: {userId: "%s"}){ userId }}`, uId1)
	request := GraphQLRequest{
		Query: query,
	}
	jsonData, err := json.Marshal(request)
	if err != nil {
		assert.NoError(t, err)
	}
	e.POST("/api/graphql").
		WithHeader("authorization", "Bearer test").
		WithHeader("Content-Type", "application/json").
		WithHeader("X-Reearth-Debug-User", uId1.String()).
		WithBytes(jsonData).Expect().Status(http.StatusOK).JSON().Object()

	_, err = ar.FindUserByID(context.Background(), uId1)
	assert.Equal(t, rerror.ErrNotFound, err)
}

func TestMe(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)
	query := ` { me{ id name email lang theme myWorkspaceId profilePictureUrl } }`
	request := GraphQLRequest{
		Query: query,
	}
	jsonData, err := json.Marshal(request)
	if err != nil {
		assert.NoError(t, err)
	}
	e.POST("/api/graphql").
		WithHeader("Content-Type", "application/json").
		WithBytes(jsonData).Expect().Status(http.StatusUnauthorized)

	o := e.POST("/api/graphql").
		WithHeader("authorization", "Bearer test").
		WithHeader("Content-Type", "application/json").
		WithHeader("X-Reearth-Debug-User", uId1.String()).
		WithBytes(jsonData).Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("me").Object()

	o.Value("id").String().IsEqual(uId1.String())
	o.Value("name").String().IsEqual("e2e")
	o.Value("email").String().IsEqual("e2e@e2e.com")
	o.Value("lang").String().IsEqual("en")
	o.Value("theme").String().IsEqual("dark")
	o.Value("myWorkspaceId").String().IsEqual(wId.String())
	o.Value("profilePictureUrl").String().IsEqual("")

	o = e.POST("/api/graphql").
		WithHeader("authorization", "Bearer test").
		WithHeader("Content-Type", "application/json").
		WithHeader("X-Reearth-Debug-User", uId2.String()).
		WithBytes(jsonData).Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("me").Object()
	o.Value("id").String().IsEqual(uId2.String())
	o.Value("name").String().IsEqual("e2e2")
	o.Value("email").String().IsEqual("e2e2@e2e.com")
	o.Value("lang").String().IsEqual("ja")
	o.Value("theme").String().IsEqual("default")
	o.Value("myWorkspaceId").String().IsEqual(wId2.String())
	o.Value("profilePictureUrl").String().IsEqual("")
}

func TestUserSearch(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)

	search := func(keyword string) *httpexpect.Array {
		jsonData, err := json.Marshal(GraphQLRequest{
			Query: fmt.Sprintf(` { userSearch(keyword: "%s"){ id name } }`, keyword),
		})
		assert.NoError(t, err)
		return e.POST("/api/graphql").
			WithHeader("authorization", "Bearer test").
			WithHeader("Content-Type", "application/json").
			WithHeader("X-Reearth-Debug-User", uId1.String()).
			WithBytes(jsonData).Expect().Status(http.StatusOK).JSON().Object().
			Value("data").Object().Value("userSearch").Array()
	}

	// name search: partial match on names
	ul := search("e2e")
	ul.Length().IsEqual(4)
	o := ul.Value(0).Object()
	o.Value("id").String().IsEqual(uId1.String())
	o.Value("name").String().IsEqual("e2e")

	ul = search("e2e2")
	ul.Length().IsEqual(1)
	o = ul.Value(0).Object()
	o.Value("id").String().IsEqual(uId2.String())
	o.Value("name").String().IsEqual("e2e2")

	// substrings of emails do not match
	search("e2e.com").IsEmpty()
	search("@e2e.com").IsEmpty()
	search("e2e2@e2e").IsEmpty()

	// an exact email matches only that user
	ul = search("e2e2@e2e.com")
	ul.Length().IsEqual(1)
	o = ul.Value(0).Object()
	o.Value("id").String().IsEqual(uId2.String())

	search("notfound").IsEmpty()
	search("notfound@e2e.com").IsEmpty()
}

func TestGraphQLRequiresUser(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	jsonData, err := json.Marshal(GraphQLRequest{Query: ` { userSearch(keyword: "e2e@e2e.com"){ id name } }`})
	assert.NoError(t, err)

	tests := []struct {
		name    string
		headers map[string]string
		status  int
	}{
		{name: "anonymous", status: http.StatusUnauthorized},
		{name: "integration token", headers: map[string]string{"authorization": "Bearer " + secret}, status: http.StatusUnauthorized},
		{name: "signed-in user", headers: map[string]string{"X-Reearth-Debug-User": uId.String()}, status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := e.POST("/api/graphql").WithHeader("Content-Type", "application/json")
			for k, v := range tt.headers {
				req = req.WithHeader(k, v)
			}
			res := req.WithBytes(jsonData).Expect().Status(tt.status)
			if tt.status != http.StatusOK {
				res.Body().NotContains("e2e@e2e.com")
				return
			}
			res.JSON().Object().Value("data").Object().Value("userSearch").Array()
		})
	}
}

func TestNode(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)
	query := fmt.Sprintf(` { node(id: "%s", type: USER){ id ... on User{ name } } }`, uId1.String())
	request := GraphQLRequest{
		Query: query,
	}
	jsonData, err := json.Marshal(request)
	if err != nil {
		assert.NoError(t, err)
	}
	o := e.POST("/api/graphql").
		WithHeader("authorization", "Bearer test").
		WithHeader("Content-Type", "application/json").
		WithHeader("X-Reearth-Debug-User", uId1.String()).
		WithBytes(jsonData).Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("node").Object()
	o.Value("id").String().IsEqual(uId1.String())
	o.Value("name").String().IsEqual("e2e")
}

func TestUserHasNoEmailField(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)
	jsonData, err := json.Marshal(GraphQLRequest{
		Query: fmt.Sprintf(` { node(id: "%s", type: USER){ id ... on User{ name email } } }`, uId1.String()),
	})
	assert.NoError(t, err)
	res := e.POST("/api/graphql").
		WithHeader("Content-Type", "application/json").
		WithHeader("X-Reearth-Debug-User", uId1.String()).
		WithBytes(jsonData).Expect()
	res.Body().NotContains("e2e@e2e.com")
	res.JSON().Object().Value("errors").Array().Value(0).Object().
		Value("message").String().Contains(`Cannot query field "email" on type "User"`)
}

func TestNodes(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)
	query := fmt.Sprintf(` { nodes(id: "%s", type: USER){ id } }`, uId1.String())
	request := GraphQLRequest{
		Query: query,
	}
	jsonData, err := json.Marshal(request)
	if err != nil {
		assert.NoError(t, err)
	}
	o := e.POST("/api/graphql").
		WithHeader("authorization", "Bearer test").
		WithHeader("Content-Type", "application/json").
		WithHeader("X-Reearth-Debug-User", uId1.String()).
		WithBytes(jsonData).Expect().Status(http.StatusOK).JSON().Object().Value("data").Object().Value("nodes")
	o.Array().ContainsAny(map[string]string{"id": uId1.String()})
}

// A user who is only a Reader in a shared workspace must still be able to
// delete their account: DeleteMe makes them leave that workspace and saves it.
// Runs on Mongo because the reearthx memory repo ignores workspace filters.
func TestDeleteMe_ReaderInSharedWorkspace(t *testing.T) {
	e, _, ar := StartServerWithRepos(t, &app.Config{}, true, baseSeederUser)
	ctx := context.Background()

	// seed: uId3 is a Reader in wId2 (not personal, owned by uId1)
	w, err := ar.FindWorkspaceByID(ctx, wId2)
	assert.NoError(t, err)
	assert.False(t, w.IsPersonal())
	assert.True(t, w.HasUser(uId3))

	query := fmt.Sprintf(`mutation { deleteMe(input: {userId: "%s"}){ userId }}`, uId3)
	jsonData, err := json.Marshal(GraphQLRequest{Query: query})
	assert.NoError(t, err)

	res := e.POST("/api/graphql").
		WithHeader("authorization", "Bearer test").
		WithHeader("Content-Type", "application/json").
		WithHeader("X-Reearth-Debug-User", uId3.String()).
		WithBytes(jsonData).Expect().Status(http.StatusOK).JSON().Object()

	res.NotContainsKey("errors")
	res.Value("data").Object().Value("deleteMe").Object().Value("userId").String().IsEqual(uId3.String())

	// the user is gone
	_, err = ar.FindUserByID(ctx, uId3)
	assert.ErrorIs(t, err, rerror.ErrNotFound)

	// the shared workspace stays, without the user, and its owner is kept
	w, err = ar.FindWorkspaceByID(ctx, wId2)
	assert.NoError(t, err)
	assert.False(t, w.HasUser(uId3))
	assert.True(t, w.HasUser(uId1))
}
