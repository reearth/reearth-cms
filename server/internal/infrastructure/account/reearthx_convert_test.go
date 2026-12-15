package account

import (
	"testing"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/account/accountdomain"
	xuser "github.com/reearth/reearthx/account/accountdomain/user"
	xworkspace "github.com/reearth/reearthx/account/accountdomain/workspace"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func TestXOperator(t *testing.T) {
	t.Parallel()

	assert.Nil(t, xOperator(nil))
	assert.Nil(t, xOperator(&usecase.Operator{}))

	uid := id.NewUserID()
	r, w, m, o := id.NewWorkspaceID(), id.NewWorkspaceID(), id.NewWorkspaceID(), id.NewWorkspaceID()
	got := xOperator(&usecase.Operator{AcOperator: &usecase.AccountOperator{
		User:                   &uid,
		ReadableWorkspaces:     id.WorkspaceIDList{r},
		WritableWorkspaces:     id.WorkspaceIDList{w},
		MaintainableWorkspaces: id.WorkspaceIDList{m},
		OwningWorkspaces:       id.WorkspaceIDList{o},
	}})
	assert.Equal(t, uid.String(), got.User.String())
	assert.Equal(t, []string{r.String()}, got.ReadableWorkspaces.Strings())
	assert.Equal(t, []string{w.String()}, got.WritableWorkspaces.Strings())
	assert.Equal(t, []string{m.String()}, got.MaintainableWorkspaces.Strings())
	assert.Equal(t, []string{o.String()}, got.OwningWorkspaces.Strings())
}

func TestToUser(t *testing.T) {
	t.Parallel()

	wid := accountdomain.NewWorkspaceID()
	md := xuser.NewMetadata()
	md.SetLang(language.Japanese)
	md.SetTheme(xuser.ThemeDark)
	md.SetPhotoURL("https://example.com/p.png")
	u := xuser.New().NewID().Name("u").Email("u@example.com").Workspace(wid).
		Auths([]xuser.Auth{{Provider: "auth0", Sub: "auth0|u"}}).Metadata(md).MustBuild().WithHost("host")

	got := ToUser(u)
	assert.Equal(t, u.ID().String(), got.ID().String())
	assert.Equal(t, "u", got.Name())
	assert.Equal(t, "u@example.com", got.Email())
	assert.Equal(t, "host", got.Host())
	assert.Equal(t, wid.String(), got.Workspace().String())
	assert.Equal(t, []string{"auth0"}, got.Auths())
	assert.Equal(t, language.Japanese, got.Lang())
	assert.Equal(t, user.ThemeDark, got.Theme())
	assert.Equal(t, "https://example.com/p.png", got.PhotoURL())
	assert.Nil(t, ToUser(nil))
}

func TestToWorkspace(t *testing.T) {
	t.Parallel()

	owner := accountdomain.NewUserID()
	iid := accountdomain.NewIntegrationID()
	w := xworkspace.New().NewID().Name("ws").Alias("ws-alias").Personal(true).
		Members(map[accountdomain.UserID]xworkspace.Member{owner: {Role: xworkspace.RoleOwner, Host: "h"}}).
		Integrations(map[accountdomain.IntegrationID]xworkspace.Member{iid: {Role: xworkspace.RoleWriter, InvitedBy: owner, Disabled: true}}).
		MustBuild()

	got := toWorkspace(w)
	assert.Equal(t, w.ID().String(), got.ID().String())
	assert.Equal(t, "ws", got.Name())
	assert.Equal(t, "ws-alias", got.Alias())
	assert.True(t, got.IsPersonal())
	assert.Equal(t, map[workspace.UserID]workspace.UserMember{
		convertID[id.User](owner): {Role: workspace.RoleOwner, Host: "h"},
	}, got.Users())
	assert.Equal(t, map[workspace.IntegrationID]workspace.IntegrationMember{
		convertID[id.Integration](iid): {Role: workspace.RoleWriter, InvitedBy: convertID[id.User](owner), Active: false},
	}, got.Integrations())
	assert.Nil(t, toWorkspace(nil))
}

func TestConvertID(t *testing.T) {
	t.Parallel()

	w := id.NewWorkspaceID()
	x := convertID[accountdomain.Workspace](w)
	assert.Equal(t, w.String(), x.String())
	assert.Equal(t, w, convertID[id.Workspace](x))
}

func TestConvertIDRef(t *testing.T) {
	t.Parallel()

	assert.Nil(t, convertIDRef[accountdomain.User, id.User](nil))
	u := id.NewUserID()
	assert.Equal(t, u.String(), convertIDRef[accountdomain.User](&u).String())
}

func TestConvertIDList(t *testing.T) {
	t.Parallel()

	assert.Nil(t, convertIDList[accountdomain.Integration, id.Integration](nil))
	l := id.IntegrationIDList{id.NewIntegrationID(), id.NewIntegrationID()}
	assert.Equal(t, l.Strings(), convertIDList[accountdomain.Integration](l).Strings())
}
