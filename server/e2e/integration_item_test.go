package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gavv/httpexpect/v2"
	"github.com/google/uuid"
	"github.com/reearth/reearth-cms/server/internal/app"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/asset"
	"github.com/reearth/reearth-cms/server/pkg/file"
	"github.com/reearth/reearth-cms/server/pkg/group"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/integration"
	"github.com/reearth/reearth-cms/server/pkg/item"
	"github.com/reearth/reearth-cms/server/pkg/model"
	"github.com/reearth/reearth-cms/server/pkg/operator"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/schema"
	"github.com/reearth/reearth-cms/server/pkg/thread"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearth-cms/server/pkg/value"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/util"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

var (
	secret  = "secret_1234567890"
	wId0    = id.NewWorkspaceID()
	wId1    = id.NewWorkspaceID()
	uId     = id.NewUserID()
	uId_2   = id.NewUserID()
	iId     = id.NewIntegrationID()
	mId0    = id.NewModelID()
	mId1    = id.NewModelID()
	mId2    = id.NewModelID()
	mId3    = id.NewModelID()
	mId4    = id.NewModelID()
	mId5    = id.NewModelID()
	mId6    = id.NewModelID()
	gId1    = id.NewGroupID()
	gId2    = id.NewGroupID()
	dvmId   = id.NewModelID()
	aid1    = id.NewAssetID()
	aid2    = id.NewAssetID()
	aid3    = id.NewAssetID() // no thread
	aid4    = id.NewAssetID() // private project (pid2)
	auuid1  = uuid.NewString()
	auuid2  = uuid.NewString()
	auuid3  = uuid.NewString()
	auuid4  = uuid.NewString()
	itmId1  = id.NewItemID()
	itmId2  = id.NewItemID()
	itmId3  = id.NewItemID()
	itmId4  = id.NewItemID()
	itmId5  = id.NewItemID()
	itmId6  = id.NewItemID()
	itmId7  = id.NewItemID() // no thread
	fId1    = id.NewFieldID()
	fId2    = id.NewFieldID()
	fId3    = id.NewFieldID()
	fId4    = id.NewFieldID()
	fId5    = id.NewFieldID()
	fId6    = id.NewFieldID()
	fId7    = id.NewFieldID()
	fId8    = id.NewFieldID()
	fId9    = id.NewFieldID()
	fId10   = id.NewFieldID()
	dvsfId  = id.NewFieldID()
	thId1   = id.NewThreadID()
	thId2   = id.NewThreadID()
	thId3   = id.NewThreadID()
	thId4   = id.NewThreadID()
	thId5   = id.NewThreadID()
	thId6   = id.NewThreadID()
	icId    = id.NewCommentID()
	ikey0   = id.RandomKey()
	ikey1   = id.RandomKey()
	ikey2   = id.RandomKey()
	ikey3   = id.RandomKey()
	ikey4   = id.RandomKey()
	ikey5   = id.RandomKey()
	ikey6   = id.RandomKey()
	pid     = id.NewProjectID()
	pid2    = id.NewProjectID()
	sid0    = id.NewSchemaID()
	sid1    = id.NewSchemaID()
	msid1   = id.NewSchemaID()
	sid2    = id.NewSchemaID()
	sid3    = id.NewSchemaID()
	sid4    = id.NewSchemaID()
	gsId    = id.NewSchemaID()
	palias  = "PROJECT_ALIAS"
	palias2 = "PROJECT_ALIAS_2"
	sfKey1  = id.RandomKey()
	sfKey2  = id.NewKey("asset")
	sfKey3  = id.RandomKey()
	sfKey4  = id.RandomKey()
	sfKey5  = id.NewKey("asset-key")
	sfKey6  = id.NewKey("group-key")
	sfKey7  = id.NewKey("geometry-key")
	sfKey8  = id.NewKey("geometry-editor-key")
	sfkey9  = id.NewKey("number-key")
	sfkey10 = id.NewKey("integer-key")
	gKey1   = id.RandomKey()
	gKey2   = id.RandomKey()
	igId1   = id.NewItemGroupID()
	igId2   = id.NewItemGroupID()
	igId3   = id.NewItemGroupID()

	now = time.Date(2022, time.January, 1, 0, 0, 0, 0, time.UTC)
)

func baseSeeder(ctx context.Context, r *repo.Container, g *gateway.Container) error {
	defer util.MockNow(now)()

	// region user & integration & workspace & project
	u := user.New().ID(uId).
		Name("e2e").
		Email("e2e@e2e.com").
		Workspace(wId0).
		MustBuild()
	if err := accounts(g).SaveUsers(ctx, u); err != nil {
		return err
	}

	u2 := user.New().ID(uId_2).
		Name("e2e2").
		Email("e2e2@e2e.com").
		Workspace(wId1).
		MustBuild()
	if err := accounts(g).SaveUsers(ctx, u2); err != nil {
		return err
	}

	i := integration.New().ID(iId).
		Type(integration.TypePublic).
		Name("i1").
		Description("i1 desc").
		LogoUrl(lo.Must(url.Parse("https://test.com"))).
		Token(secret).
		Developer(id.NewUserID()).
		MustBuild()
	if err := r.Integration.Save(ctx, i); err != nil {
		return err
	}

	iid, err := id.IntegrationIDFrom(i.ID().String())
	if err != nil {
		return err
	}

	w := workspace.New().
		ID(wId0).
		Name("e2e").
		Personal(false).
		Users(map[id.UserID]workspace.UserMember{uId: {Role: workspace.RoleOwner}}).
		Integrations(map[workspace.IntegrationID]workspace.IntegrationMember{iid: {Role: workspace.RoleOwner, InvitedBy: u.ID(), Active: true}}).
		MustBuild()
	if err := accounts(g).SaveWorkspaces(ctx, w); err != nil {
		return err
	}

	w2 := workspace.New().
		ID(wId1).
		Name("e2e").
		Personal(false).
		Users(map[id.UserID]workspace.UserMember{uId_2: {Role: workspace.RoleOwner}}).
		MustBuild()
	if err := accounts(g).SaveWorkspaces(ctx, w2); err != nil {
		return err
	}

	p := project.New().
		ID(pid).
		Name("p1").
		Description("p1 desc").
		ImageURL(lo.Must(url.Parse("https://test.com"))).
		Workspace(w.ID()).
		Alias(palias).
		Topics([]string{"topic1", "topic3"}).
		MustBuild()
	if err := r.Project.Save(ctx, p); err != nil {
		return err
	}

	p2 := project.New().
		ID(pid2).
		Name("p2").
		Description("p2 desc").
		ImageURL(lo.Must(url.Parse("https://test.com"))).
		Workspace(w.ID()).
		Alias(palias2).
		Topics([]string{"topic2"}).
		Accessibility(project.NewPrivateAccessibility(*project.NewPublicationSettings(id.ModelIDList{}, false), nil)).
		MustBuild()
	if err := r.Project.Save(ctx, p2); err != nil {
		return err
	}
	// endregion

	// region schema & model
	sf1 := schema.NewField(schema.NewText(nil).TypeProperty()).ID(fId1).Key(sfKey1).MustBuild()
	sf2 := schema.NewField(schema.NewAsset().TypeProperty()).ID(fId2).Key(sfKey2).MustBuild()
	sf3 := schema.NewField(schema.NewReference(mId1, sid1, nil, nil).TypeProperty()).ID(fId3).Key(sfKey3).MustBuild()
	sf4 := schema.NewField(schema.NewBool().TypeProperty()).ID(fId4).Key(sfKey4).MustBuild()

	s0 := schema.New().ID(sid0).Workspace(w.ID()).Project(p.ID()).Fields([]*schema.Field{}).MustBuild()
	if err := r.Schema.Save(ctx, s0); err != nil {
		return err
	}

	s1 := schema.New().ID(sid1).Workspace(w.ID()).Project(p.ID()).Fields([]*schema.Field{sf1, sf2}).TitleField(sf1.ID().Ref()).MustBuild()
	if err := r.Schema.Save(ctx, s1); err != nil {
		return err
	}
	ms1 := schema.New().ID(msid1).Workspace(w.ID()).Project(p.ID()).Fields([]*schema.Field{sf4}).MustBuild()
	if err := r.Schema.Save(ctx, ms1); err != nil {
		return err
	}

	s2 := schema.New().ID(sid2).Workspace(w.ID()).Project(p.ID()).Fields([]*schema.Field{sf3}).MustBuild()
	if err := r.Schema.Save(ctx, s2); err != nil {
		return err
	}

	s3 := schema.New().ID(sid3).Workspace(w.ID()).Project(p.ID()).Fields([]*schema.Field{sf4}).MustBuild()
	if err := r.Schema.Save(ctx, s3); err != nil {
		return err
	}

	m0 := model.New().
		ID(mId0).
		Name("m0").
		Description("m0 desc").
		Key(ikey0).
		Project(p.ID()).
		Schema(s0.ID()).
		UpdatedAt(now.Add(time.Second)).
		Order(0).
		MustBuild()
	if err := r.Model.Save(ctx, m0); err != nil {
		return err
	}

	m1 := model.New().
		ID(mId1).
		Name("m1").
		Description("m1 desc").
		Key(ikey1).
		Project(p.ID()).
		Schema(s1.ID()).
		Metadata(ms1.ID().Ref()).
		UpdatedAt(now.Add(2 * time.Second)).
		Order(1).
		MustBuild()
	if err := r.Model.Save(ctx, m1); err != nil {
		return err
	}

	m2 := model.New().
		ID(mId2).
		Name("m2").
		Description("m2 desc").
		Key(ikey2).
		Project(p.ID()).
		Schema(s2.ID()).
		UpdatedAt(now.Add(3 * time.Second)).
		Order(2).
		MustBuild()
	if err := r.Model.Save(ctx, m2); err != nil {
		return err
	}

	sf5 := schema.NewField(schema.NewAsset().TypeProperty()).ID(fId5).Key(sfKey5).Multiple(true).MustBuild()
	s4 := schema.New().ID(sid4).Workspace(w.ID()).Project(p.ID()).Fields([]*schema.Field{sf5}).MustBuild()
	if err := r.Schema.Save(ctx, s4); err != nil {
		return err
	}

	g0 := group.New().ID(gId1).Name("group").Project(p.ID()).Key(gKey1).Schema(s4.ID()).MustBuild()
	if err := r.Group.Save(ctx, g0); err != nil {
		return err
	}
	sf6 := schema.NewField(schema.NewGroup(g0.ID()).TypeProperty()).ID(fId6).Key(sfKey6).Multiple(true).MustBuild()
	s5 := schema.New().ID(id.NewSchemaID()).Workspace(w.ID()).Project(p.ID()).Fields([]*schema.Field{sf6}).MustBuild()
	if err := r.Schema.Save(ctx, s5); err != nil {
		return err
	}

	m3 := model.New().
		ID(mId3).
		Name("m3").
		Description("m3 desc").
		Key(ikey3).
		Project(p.ID()).
		Schema(s5.ID()).
		UpdatedAt(now.Add(4 * time.Second)).
		Order(3).
		MustBuild()
	if err := r.Model.Save(ctx, m3); err != nil {
		return err
	}

	gst := schema.GeometryObjectSupportedTypeList{schema.GeometryObjectSupportedTypePoint, schema.GeometryObjectSupportedTypeLineString}
	gest := schema.GeometryEditorSupportedTypeList{schema.GeometryEditorSupportedTypePoint, schema.GeometryEditorSupportedTypeLineString}
	sf7 := schema.NewField(schema.NewGeometryObject(gst).TypeProperty()).ID(fId7).Key(sfKey7).MustBuild()
	sf8 := schema.NewField(schema.NewGeometryEditor(gest).TypeProperty()).ID(fId8).Key(sfKey8).MustBuild()
	s7 := schema.New().ID(id.NewSchemaID()).Workspace(w.ID()).Project(p.ID()).Fields([]*schema.Field{sf7, sf8}).MustBuild()
	if err := r.Schema.Save(ctx, s7); err != nil {
		return err
	}
	m4 := model.New().
		ID(mId4).
		Name("m4").
		Description("m4 desc").
		Key(ikey4).
		Project(p.ID()).
		Schema(s7.ID()).
		UpdatedAt(now.Add(5 * time.Second)).
		Order(4).
		MustBuild()
	if err := r.Model.Save(ctx, m4); err != nil {
		return err
	}

	float1 := float64(1.2)
	float2 := float64(123.4)
	sn1, _ := schema.NewNumber(&float1, &float2)
	sf9 := schema.NewField(sn1.TypeProperty()).ID(fId9).Key(sfkey9).Type(sn1.TypeProperty()).MustBuild()
	sf10 := schema.NewField(lo.Must(schema.NewInteger(nil, nil)).TypeProperty()).ID(fId10).Key(sfkey10).MustBuild()
	s8 := schema.New().ID(id.NewSchemaID()).Workspace(w.ID()).Project(p.ID()).Fields([]*schema.Field{sf9, sf10}).MustBuild()
	if err := r.Schema.Save(ctx, s8); err != nil {
		return err
	}
	m5 := model.New().
		ID(mId5).
		Name("m5").
		Description("m5 desc").
		Key(ikey5).
		Project(p.ID()).
		Schema(s8.ID()).
		UpdatedAt(now.Add(6 * time.Second)).
		Order(5).
		MustBuild()
	if err := r.Model.Save(ctx, m5); err != nil {
		return err
	}

	s9 := schema.New().ID(id.NewSchemaID()).Workspace(w.ID()).Project(p2.ID()).Fields([]*schema.Field{}).MustBuild()
	if err := r.Schema.Save(ctx, s9); err != nil {
		return err
	}
	m6 := model.New().
		ID(mId6).
		Name("m6").
		Description("m6 desc").
		Key(ikey6).
		Project(p2.ID()).
		Schema(s9.ID()).
		MustBuild()
	if err := r.Model.Save(ctx, m6); err != nil {
		return err
	}

	// endregion

	// region items
	itm := item.New().ID(itmId1).
		Schema(s1.ID()).
		Model(m1.ID()).
		Project(p.ID()).
		User(uId).
		Thread(thId1.Ref()).
		Fields([]*item.Field{
			item.NewField(fId2, value.TypeAsset.Value(aid1).AsMultiple(), nil),
		}).
		MustBuild()
	if err := r.Item.Save(ctx, itm); err != nil {
		return err
	}

	itm2 := item.New().ID(itmId2).
		Schema(s2.ID()).
		Model(m2.ID()).
		Project(p.ID()).
		User(uId).
		Thread(thId2.Ref()).
		Fields([]*item.Field{
			item.NewField(fId3, value.TypeReference.Value(itmId1).AsMultiple(), nil),
		}).
		MustBuild()
	if err := r.Item.Save(ctx, itm2); err != nil {
		return err
	}

	itm3 := item.New().ID(itmId3).
		Schema(s3.ID()).
		Model(m1.ID()).
		Project(p.ID()).
		User(uId).
		Thread(thId3.Ref()).
		IsMetadata(true).
		Fields([]*item.Field{
			item.NewField(fId4, value.TypeBool.Value(true).AsMultiple(), nil),
		}).
		MustBuild()
	if err := r.Item.Save(ctx, itm3); err != nil {
		return err
	}

	itm4 := item.New().ID(itmId4).
		Schema(s5.ID()).
		Model(m3.ID()).
		Project(p.ID()).
		User(uId).
		Thread(thId4.Ref()).
		IsMetadata(false).
		Fields([]*item.Field{
			item.NewField(fId6, value.MultipleFrom(value.TypeGroup, []*value.Value{value.TypeGroup.Value(igId1), value.TypeGroup.Value(igId2)}), nil),
			item.NewField(fId5, value.MultipleFrom(value.TypeAsset, []*value.Value{value.TypeAsset.Value(aid1), value.TypeAsset.Value(aid2)}), igId1.Ref()),
			item.NewField(fId5, value.MultipleFrom(value.TypeAsset, []*value.Value{value.TypeAsset.Value(aid2), value.TypeAsset.Value(aid1)}), igId2.Ref()),
		}).
		MustBuild()
	if err := r.Item.Save(ctx, itm4); err != nil {
		return err
	}

	itm5 := item.New().ID(itmId5).
		Schema(s7.ID()).
		Model(m4.ID()).
		Project(p.ID()).
		User(uId).
		Thread(thId5.Ref()).
		IsMetadata(false).
		Fields([]*item.Field{
			item.NewField(fId7, value.MultipleFrom(value.TypeGeometryObject, []*value.Value{value.TypeGeometryObject.Value("{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}"), value.TypeGeometryObject.Value("{\n\"type\": \"Point\",\n\t\"coordinates\": [101.0, 1.5]\n}")}), nil),
			item.NewField(fId8, value.MultipleFrom(value.TypeGeometryEditor, []*value.Value{value.TypeGeometryEditor.Value("{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}"), value.TypeGeometryEditor.Value("{\n\"type\": \"Point\",\n\t\"coordinates\": [101.0, 1.5]\n}")}), nil),
		}).
		MustBuild()
	if err := r.Item.Save(ctx, itm5); err != nil {
		return err
	}

	itm6 := item.New().ID(itmId6).
		Schema(s8.ID()).
		Model(m5.ID()).
		Project(p.ID()).
		User(uId).
		Thread(thId6.Ref()).
		IsMetadata(false).
		Fields([]*item.Field{
			item.NewField(fId9, value.MultipleFrom(value.TypeNumber, []*value.Value{value.TypeNumber.Value(21.2)}), nil),
			item.NewField(fId10, value.MultipleFrom(value.TypeInteger, []*value.Value{value.TypeInteger.Value(123)}), nil),
		}).
		MustBuild()
	if err := r.Item.Save(ctx, itm6); err != nil {
		return err
	}

	itm7 := item.New().ID(itmId7).
		Schema(id.NewSchemaID()).
		Model(id.NewModelID()).
		Project(p.ID()).
		User(uId).
		MustBuild()
	if err := r.Item.Save(ctx, itm7); err != nil {
		return err
	}
	// endregion

	// region thread & comment
	cmt := thread.NewComment(icId, operator.OperatorFromUser(u.ID()), "test comment")
	th := thread.New().ID(thId1).Workspace(w.ID()).Comments([]*thread.Comment{cmt}).MustBuild()
	if err := r.Thread.Save(ctx, th); err != nil {
		return err
	}
	// endregion

	// region asset
	f1 := asset.NewFile().Name("aaa.jpg").Size(1000).ContentType("image/jpg").Build()
	f2 := asset.NewFile().Name("bbb.jpg").Size(1000).ContentType("image/jpg").Build()
	f3 := asset.NewFile().Name("ccc.jpg").Size(1000).ContentType("image/jpg").Build()
	a1 := asset.New().ID(aid1).
		Project(p.ID()).
		CreatedByUser(u.ID()).
		FileName("aaa.jpg").
		Size(1000).
		UUID(auuid1).
		Thread(thId1.Ref()).
		MustBuild()
	a2 := asset.New().ID(aid2).
		Project(p.ID()).
		CreatedByUser(u.ID()).
		FileName("bbb.jpg").
		Size(1000).
		UUID(auuid2).
		Thread(thId2.Ref()).
		MustBuild()
	a3 := asset.New().ID(aid3).
		Project(p.ID()).
		CreatedByUser(u.ID()).
		FileName("ccc.jpg").
		Size(1000).
		UUID(auuid3).
		MustBuild()
	a4 := asset.New().ID(aid4).
		Project(p2.ID()).
		CreatedByUser(u.ID()).
		FileName("ddd.jpg").
		Size(1000).
		UUID(auuid4).
		MustBuild()

	if err := r.Asset.Save(ctx, a1); err != nil {
		return err
	}
	if err := r.Asset.Save(ctx, a2); err != nil {
		return err
	}
	if err := r.Asset.Save(ctx, a3); err != nil {
		return err
	}
	if err := r.Asset.Save(ctx, a4); err != nil {
		return err
	}
	if err := r.AssetFile.Save(ctx, a1.ID(), f1); err != nil {
		return err
	}
	if err := r.AssetFile.Save(ctx, a2.ID(), f2); err != nil {
		return err
	}
	if err := r.AssetFile.Save(ctx, a3.ID(), f3); err != nil {
		return err
	}

	ff1 := file.File{
		Name:        "aaa.jpg",
		Size:        1000,
		ContentType: "image/jpg",
		Content:     io.NopCloser(strings.NewReader(strings.Repeat("a", 1000))),
	}
	if _, err := g.File.Upload(ctx, &ff1, "assets/"+auuid1[:2]+"/"+auuid1[2:]+"/"+a1.FileName()); err != nil {
		return err
	}
	ff2 := file.File{
		Name:        "bbb.jpg",
		Size:        1000,
		ContentType: "image/jpg",
		Content:     io.NopCloser(strings.NewReader(strings.Repeat("b", 1000))),
	}
	if _, err := g.File.Upload(ctx, &ff2, "assets/"+auuid2[:2]+"/"+auuid2[2:]+"/"+a2.FileName()); err != nil {
		return err
	}
	ff3 := file.File{
		Name:        "ccc.jpg",
		Size:        1000,
		ContentType: "image/jpg",
		Content:     io.NopCloser(strings.NewReader(strings.Repeat("c", 1000))),
	}
	if _, err := g.File.Upload(ctx, &ff3, "assets/"+auuid3[:2]+"/"+auuid3[2:]+"/"+a3.FileName()); err != nil {
		return err
	}
	// endregion

	// Default value
	msf1 := schema.NewField(schema.NewBool().TypeProperty()).NewID().Key(id.RandomKey()).DefaultValue(schema.NewBool().TypeProperty().Type().Value(true).AsMultiple()).MustBuild()
	sm := schema.New().NewID().Workspace(w.ID()).Project(pid).Fields([]*schema.Field{msf1}).MustBuild()
	if err := r.Schema.Save(ctx, sm); err != nil {
		return err
	}
	gsf := schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.RandomKey()).DefaultValue(schema.NewText(nil).TypeProperty().Type().Value("default group").AsMultiple()).MustBuild()
	gs := schema.New().ID(gsId).Workspace(w.ID()).Project(pid).Fields([]*schema.Field{gsf}).MustBuild()
	if err := r.Schema.Save(ctx, gs); err != nil {
		return err
	}
	gp := group.New().ID(gId2).Name("group2").Project(pid).Key(gKey2).Schema(gs.ID()).MustBuild()
	if err := r.Group.Save(ctx, gp); err != nil {
		return err
	}
	dvsf1 := schema.NewField(schema.NewText(nil).TypeProperty()).ID(dvsfId).Key(id.NewKey("dvsf1")).MustBuild()
	dvsf2 := schema.NewField(schema.NewText(nil).TypeProperty()).NewID().Key(id.NewKey("dvsf2")).DefaultValue(schema.NewText(nil).TypeProperty().Type().Value("default").AsMultiple()).MustBuild()
	dvsf3 := schema.NewField(schema.NewGroup(gp.ID()).TypeProperty()).NewID().Key(id.NewKey("dvsf3")).MustBuild()

	gst2 := schema.GeometryObjectSupportedTypeList{schema.GeometryObjectSupportedTypePoint, schema.GeometryObjectSupportedTypeLineString}
	gest2 := schema.GeometryEditorSupportedTypeList{schema.GeometryEditorSupportedTypePoint, schema.GeometryEditorSupportedTypeLineString}
	dvsf4 := schema.NewField(schema.NewGeometryObject(gst2).TypeProperty()).NewID().Key(id.NewKey("dvsf4")).MustBuild()
	dvsf5 := schema.NewField(schema.NewGeometryEditor(gest2).TypeProperty()).NewID().Key(id.NewKey("dvsf5")).MustBuild()

	dvs1 := schema.New().NewID().Workspace(w.ID()).Project(pid).Fields([]*schema.Field{dvsf1, dvsf2, dvsf3, dvsf4, dvsf5}).MustBuild()
	if err := r.Schema.Save(ctx, dvs1); err != nil {
		return err
	}
	dvm := model.New().
		ID(dvmId).
		Name("dvm").
		Description("dvm desc").
		Key(id.RandomKey()).
		Project(pid).
		Schema(dvs1.ID()).
		Metadata(sm.ID().Ref()).
		UpdatedAt(now.Add(7 * time.Second)).
		Order(6).
		MustBuild()

	if err := r.Model.Save(ctx, dvm); err != nil {
		return err
	}

	return nil
}

func IntegrationSearchItem(e *httpexpect.Expect, workspaceId, projectId, userId, mId string, page, perPage int, keyword string, sort, sortDir string, filter map[string]any) *httpexpect.Value {
	res := iAPIItemFilterPost(e, workspaceId, projectId, mId).
		WithHeader("Origin", "https://example.com").
		WithHeader("X-Reearth-Debug-User", userId).
		WithHeader("Content-Type", "application/json").
		WithQuery("page", page).
		WithQuery("perPage", perPage).
		WithQuery("sort", sort).
		WithQuery("dir", sortDir).
		WithQuery("keyword", keyword).
		WithJSON(map[string]any{
			"filter": filter,
		}).
		Expect().
		Status(http.StatusOK).
		JSON()

	return res
}

func IntegrationItemsAsGeoJSON(e *httpexpect.Expect, t *testing.T, workspaceId, projectId, userId, mId string, page, perPage int) *httpexpect.Value {
	res := iAPIItemsAsGeoJSON(e, workspaceId, projectId, mId).
		WithHeader("Origin", "https://example.com").
		WithHeader("X-Reearth-Debug-User", userId).
		WithHeader("Content-Type", "application/octet-stream").
		WithQuery("page", page).
		WithQuery("perPage", perPage).
		Expect()
	raw := res.Status(http.StatusOK).
		Body().Raw()

	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("bad JSON: %v; body=%q", err, raw)
	}

	return httpexpect.NewValue(t, v)
}

func IntegrationItemsWithProjectAsGeoJSON(e *httpexpect.Expect, t *testing.T, workspaceId, projectId, userId, mId string, page, perPage int) *httpexpect.Value {
	res := iAPIItemsAsGeoJSON(e, workspaceId, projectId, mId).
		WithHeader("Origin", "https://example.com").
		WithHeader("X-Reearth-Debug-User", userId).
		WithHeader("Content-Type", "application/octet-stream").
		WithQuery("page", page).
		WithQuery("perPage", perPage).
		Expect()
	raw := res.Status(http.StatusOK).
		Body().Raw()

	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("bad JSON: %v; body=%q", err, raw)
	}

	return httpexpect.NewValue(t, v)
}

func IntegrationItemsAsCSV(e *httpexpect.Expect, workspaceId, projectId, userId, mId string, page, perPage int) *httpexpect.String {
	res := iAPIItemsAsCSV(e, workspaceId, projectId, mId).
		WithHeader("Origin", "https://example.com").
		WithHeader("X-Reearth-Debug-User", userId).
		WithHeader("Content-Type", "text/csv").
		WithQuery("page", page).
		WithQuery("perPage", perPage).
		Expect().
		Status(http.StatusOK).
		Body()

	return res
}

func IntegrationItemsWithProjectAsCSV(e *httpexpect.Expect, workspaceId, projectId, userId, mId string, page, perPage int) *httpexpect.String {
	res := iAPIItemsAsCSV(e, workspaceId, projectId, mId).
		WithHeader("Origin", "https://example.com").
		WithHeader("X-Reearth-Debug-User", userId).
		WithHeader("Content-Type", "text/csv").
		WithQuery("page", page).
		WithQuery("perPage", perPage).
		Expect().
		Status(http.StatusOK).
		Body()

	return res
}

func iAPIItemFilter(e *httpexpect.Expect, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items"
	return e.GET(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey)
}

func iAPIItemCreate(e *httpexpect.Expect, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items"
	return e.POST(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey)
}

func iAPIItemGet(e *httpexpect.Expect, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey any, itemId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items/{itemId}"
	return e.GET(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey, itemId)
}

func iAPIItemUpdate(e *httpexpect.Expect, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey any, itemId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items/{itemId}"
	return e.PATCH(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey, itemId)
}

func iAPIItemDelete(e *httpexpect.Expect, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey any, itemId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items/{itemId}"
	return e.DELETE(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey, itemId)
}

func iAPIItemPublish(e *httpexpect.Expect, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey any, itemId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items/{itemId}/publish"
	return e.POST(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey, itemId)
}

func iAPIItemUnpublish(e *httpexpect.Expect, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey any, itemId any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items/{itemId}/unpublish"
	return e.POST(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey, itemId)
}

func iAPIItemsAsGeoJSON(e *httpexpect.Expect, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items.geojson"
	return e.GET(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey)
}

func iAPIItemsAsCSV(e *httpexpect.Expect, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items.csv"
	return e.GET(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey)
}

// GET /models/{modelId}/items

// GET /models/{modelId}/items
func TestIntegrationSearchItem(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)

	// region init
	pId, _ := createProject(e, wId.String(), "test", "test", "test-1")

	mId, _ := createModel(e, pId, "test", "test", "test-1")

	fids := createFieldOfEachType(t, e, mId)
	mfids := createMetaFieldOfEachType(t, e, mId)

	sId, msID, res := getModel(e, mId)
	tagIds := res.Path("$.data.node.metadataSchema.fields[:].typeProperty.tags[:].id").Raw().([]any)

	mi1Id, _ := createItem(e, mId, msID, nil, []map[string]any{
		{"schemaFieldId": mfids.tagFId, "value": tagIds[0], "type": "Tag"},
		{"schemaFieldId": mfids.boolFId, "value": true, "type": "Bool"},
		{"schemaFieldId": mfids.checkboxFId, "value": true, "type": "Checkbox"},
		{"schemaFieldId": mfids.textFId, "value": "test1", "type": "Text"},
		{"schemaFieldId": mfids.urlFId, "value": "https://www.test1.com", "type": "URL"},
		{"schemaFieldId": mfids.dateFId, "value": "2023-01-01T00:00:00.000Z", "type": "Date"},
	})

	i1Id, r1 := createItem(e, mId, sId, &mi1Id, []map[string]any{
		{"schemaFieldId": fids.textFId, "value": "test1", "type": "Text"},
		{"schemaFieldId": fids.textAreaFId, "value": "test1", "type": "TextArea"},
		{"schemaFieldId": fids.markdownFId, "value": "test1", "type": "MarkdownText"},
		// {"schemaFieldId": fids.assetFId, "value": nil, "type": "Asset"},
		{"schemaFieldId": fids.boolFId, "value": true, "type": "Bool"},
		{"schemaFieldId": fids.selectFId, "value": "s1", "type": "Select"},
		{"schemaFieldId": fids.integerFId, "value": 1, "type": "Integer"},
		{"schemaFieldId": fids.urlFId, "value": "https://www.test1.com", "type": "URL"},
		{"schemaFieldId": fids.dateFId, "value": "2023-01-01T00:00:00.000Z", "type": "Date"},
	})
	r1.Path("$.data.createItem.item.isMetadata").IsEqual(false)

	i1ver, _ := getItem(e, i1Id)
	updateItem(e, i1Id, i1ver, []map[string]any{
		{"schemaFieldId": fids.textFId, "value": "test1 updated", "type": "Text"},
	})

	mi2Id, r2 := createItem(e, mId, msID, nil, []map[string]any{
		{"schemaFieldId": mfids.tagFId, "value": tagIds[2], "type": "Tag"},
		{"schemaFieldId": mfids.boolFId, "value": true, "type": "Bool"},
		{"schemaFieldId": mfids.checkboxFId, "value": true, "type": "Checkbox"},
		{"schemaFieldId": mfids.textFId, "value": "test2", "type": "Text"},
		{"schemaFieldId": mfids.urlFId, "value": "https://www.test2.com", "type": "URL"},
		{"schemaFieldId": mfids.dateFId, "value": "2023-01-02T00:00:00.000Z", "type": "Date"},
	})
	r2.Path("$.data.createItem.item.isMetadata").IsEqual(true)
	i2Id, _ := createItem(e, mId, sId, &mi2Id, []map[string]any{
		{"schemaFieldId": fids.textFId, "value": "test2", "type": "Text"},
		{"schemaFieldId": fids.textAreaFId, "value": "test2", "type": "TextArea"},
		{"schemaFieldId": fids.markdownFId, "value": "test2", "type": "MarkdownText"},
		// {"schemaFieldId": fids.assetFId, "value": nil, "type": "Asset"},
		{"schemaFieldId": fids.boolFId, "value": false, "type": "Bool"},
		{"schemaFieldId": fids.selectFId, "value": "s2", "type": "Select"},
		{"schemaFieldId": fids.integerFId, "value": 2, "type": "Integer"},
		{"schemaFieldId": fids.urlFId, "value": "https://www.test2.com", "type": "URL"},
		{"schemaFieldId": fids.dateFId, "value": "2023-01-02T00:00:00.000Z", "type": "Date"},
	})
	// endregion

	// region search by id
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 10, i1Id, "", "", nil)

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 10, i2Id, "", "", nil)

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i2Id})
	// endregion

	//// region fetch by schema with sort
	//res = IntegrationSearchItem(e, map[string]any{
	//	"project": pId,
	//	"model":   mId,
	//	"schema":  sId,
	//}, map[string]any{
	//	"field": map[string]any{
	//		"id":   nil,
	//		"type": "ID",
	//	},
	//	"direction": "DESC",
	//}, nil, map[string]any{
	//	"first": 2,
	//},
	//)
	//
	//res.Path("$.totalCount").Number().IsEqual(2)
	//res.Path("$.items[:].id").Array().IsEqual([]string{i2Id, i1Id})
	//
	//// fetch by schema with sort
	//res = IntegrationSearchItem(e, map[string]any{
	//	"project": pId,
	//	"model":   mId,
	//	"schema":  sId,
	//}, map[string]any{
	//	"field": map[string]any{
	//		"id":   fids.textFId,
	//		"type": "FIELD",
	//	},
	//	"direction": "DESC",
	//}, nil, map[string]any{
	//	"first": 2,
	//})
	//
	//res.Path("$.totalCount").Number().IsEqual(2)
	//res.Path("$.items[:].id").Array().IsEqual([]string{i2Id, i1Id})
	//// endregion

	// region fetch by model
	// res = IntegrationSearchItem(e, map[string]any{
	// 	"project": pId,
	// 	"model":   mId1,
	// }, nil, nil, map[string]any{
	// 	"first": 2,
	// })
	//
	// res.Path("$.totalCount").Number().IsEqual(3)
	// res.Path("$.items[:].id").Array().IsEqual([]string{i1Id, mi1Id, i2Id})

	// fetch by model with search
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "updated", "", "", nil)

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id})
	// endregion

	// region filter basic
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"basic": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.textFId,
					"type":    "field",
				},
				"operator": "equals",
				"value":    "test1 updated",
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"basic": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.textFId,
					"type":    "field",
				},
				"operator": "notEquals",
				"value":    "test1 updated",
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i2Id})

	// user
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"basic": map[string]any{
				"fieldId": map[string]any{
					"fieldId": nil,
					"type":    "creationUser",
				},
				"operator": "equals",
				"value":    uId1.String(),
			},
		})

	res.Path("$.totalCount").Number().IsEqual(2)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id, i2Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"basic": map[string]any{
				"fieldId": map[string]any{
					"fieldId": nil,
					"type":    "creationUser",
				},
				"operator": "notEquals",
				"value":    uId1.String(),
			},
		})

	res.Path("$.totalCount").Number().IsEqual(0)
	res.Path("$.items").IsNull()

	// date
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"basic": map[string]any{
				"fieldId": map[string]any{
					"fieldId": nil,
					"type":    "creationDate",
				},
				"operator": "equals",
				"value":    time.Now(),
			},
		})

	res.Path("$.totalCount").Number().IsEqual(2)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id, i2Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"basic": map[string]any{
				"fieldId": map[string]any{
					"fieldId": nil,
					"type":    "creationDate",
				},
				"operator": "notEquals",
				"value":    time.Now(),
			},
		})

	res.Path("$.totalCount").Number().IsEqual(0)
	res.Path("$.items").IsNull()
	// endregion

	// region filter nullable
	i1ver, _ = getItem(e, i1Id)
	updateItem(e, i1Id, i1ver, []map[string]any{
		{"schemaFieldId": fids.textFId, "value": "", "type": "Text"},
	})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"nullable": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.textFId,
					"type":    "field",
				},
				"operator": "empty",
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"nullable": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.textFId,
					"type":    "field",
				},
				"operator": "notEmpty",
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i2Id})

	i1ver, _ = getItem(e, i1Id)
	updateItem(e, i1Id, i1ver, []map[string]any{
		{"schemaFieldId": fids.textFId, "value": "test1 updated", "type": "Text"},
	})
	// endregion

	// region filters number
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"number": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.integerFId,
					"type":    "field",
				},
				"operator": "lessThan",
				"value":    2,
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"number": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.integerFId,
					"type":    "field",
				},
				"operator": "lessThanOrEqualTo",
				"value":    2,
			},
		})

	res.Path("$.totalCount").Number().IsEqual(2)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id, i2Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"number": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.integerFId,
					"type":    "field",
				},
				"operator": "greaterThan",
				"value":    1,
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i2Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"number": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.integerFId,
					"type":    "field",
				},
				"operator": "greaterThanOrEqualTo",
				"value":    1,
			},
		})

	res.Path("$.totalCount").Number().IsEqual(2)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id, i2Id})
	// endregion

	// region filters text
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"string": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.textFId,
					"type":    "field",
				},
				"operator": "contains",
				"value":    "updated",
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"string": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.textFId,
					"type":    "field",
				},
				"operator": "notContains",
				"value":    "updated",
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i2Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"string": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.textFId,
					"type":    "field",
				},
				"operator": "startsWith",
				"value":    "test",
			},
		})

	res.Path("$.totalCount").Number().IsEqual(2)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id, i2Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"string": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.textFId,
					"type":    "field",
				},
				"operator": "notStartsWith",
				"value":    "test",
			},
		})

	res.Path("$.totalCount").Number().IsEqual(0)
	res.Path("$.items").IsNull()

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"string": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.textFId,
					"type":    "field",
				},
				"operator": "endsWith",
				"value":    "updated",
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"string": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.textFId,
					"type":    "field",
				},
				"operator": "notEndsWith",
				"value":    "updated",
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i2Id})
	// endregion

	// region filters boolean
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"bool": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.boolFId,
					"type":    "field",
				},
				"operator": "equals",
				"value":    false,
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i2Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"bool": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.boolFId,
					"type":    "field",
				},
				"operator": "notEquals",
				"value":    false,
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id})
	// endregion

	// region filters select
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"multiple": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.selectFId,
					"type":    "field",
				},
				"operator": "includesAny",
				"value":    []string{"s1", "s2", "s3"},
			},
		})

	res.Path("$.totalCount").Number().IsEqual(2)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id, i2Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"multiple": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.selectFId,
					"type":    "field",
				},
				"operator": "includesAny",
				"value":    []string{"s1", "s3"},
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"multiple": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.selectFId,
					"type":    "field",
				},
				"operator": "notIncludesAny",
				"value":    []string{"s1", "s2", "s3"},
			},
		})

	res.Path("$.totalCount").Number().IsEqual(0)
	res.Path("$.items").IsNull()
	// endregion

	// region filters and
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"and": []map[string]any{
				{
					"string": map[string]any{
						"fieldId": map[string]any{
							"fieldId": fids.textFId,
							"type":    "field",
						},
						"operator": "startsWith",
						"value":    "test",
					},
				},
				{
					"string": map[string]any{
						"fieldId": map[string]any{
							"fieldId": fids.textFId,
							"type":    "field",
						},
						"operator": "endsWith",
						"value":    "updated",
					},
				},
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id})
	// endregion

	// region filters or
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"or": []map[string]any{
				{
					"string": map[string]any{
						"fieldId": map[string]any{
							"fieldId": fids.textFId,
							"type":    "field",
						},
						"operator": "startsWith",
						"value":    "test1",
					},
				},
				{
					"string": map[string]any{
						"fieldId": map[string]any{
							"fieldId": fids.textFId,
							"type":    "field",
						},
						"operator": "startsWith",
						"value":    "test2",
					},
				},
			},
		})

	res.Path("$.totalCount").Number().IsEqual(2)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id, i2Id})
	// endregion

	// region filters date
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"time": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.dateFId,
					"type":    "field",
				},
				"operator": "after",
				"value":    "2023-01-01T00:00:00.000Z",
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i2Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"basic": map[string]any{
				"fieldId": map[string]any{
					"fieldId": fids.dateFId,
					"type":    "field",
				},
				"operator": "equals",
				"value":    "2023-01-01T00:00:00.000Z",
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id})

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"time": map[string]any{
				"fieldId": map[string]any{
					"fieldId": nil,
					"type":    "creationDate",
				},
				"operator": "after",
				"value":    time.Now().Format(time.RFC3339),
			},
		})

	res.Path("$.totalCount").Number().IsEqual(0)
	res.Path("$.items").IsNull()

	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"time": map[string]any{
				"fieldId": map[string]any{
					"fieldId": nil,
					"type":    "creationDate",
				},
				"operator": "after",
				"value":    time.Now().AddDate(0, 0, -1).Format(time.RFC3339),
			},
		})

	res.Path("$.totalCount").Number().IsEqual(2)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id, i2Id})
	// endregion

	// region filters Metadata tags
	res = IntegrationSearchItem(e, wId.String(), pId, uId1.String(), mId, 1, 2, "", "", "",
		map[string]any{
			"basic": map[string]any{
				"fieldId": map[string]any{
					"fieldId": mfids.tagFId,
					"type":    "metaField",
				},
				"operator": "equals",
				"value":    tagIds[0],
			},
		})

	res.Path("$.totalCount").Number().IsEqual(1)
	res.Path("$.items[:].id").Array().IsEqual([]string{i1Id})
	// endregion
}

// GET /models/{modelId}/items.geojson
func TestIntegrationItemsAsGeoJSON(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)

	pId, _ := createProject(e, wId.String(), "test", "test", "test-1")
	mId, _ := createModel(e, pId, "test", "test", "test-1")
	fids := createFieldOfEachType(t, e, mId)
	sId, _, _ := getModel(e, mId)
	i1Id, _ := createItem(e, mId, sId, nil, []map[string]any{
		{"schemaFieldId": fids.textFId, "value": "test1", "type": "Text"},
		{"schemaFieldId": fids.numberFId, "value": 1, "type": "Number"},
		{"schemaFieldId": fids.geometryObjectFid, "value": "{\"coordinates\":[139.28179282584915,36.58570985749664],\"type\":\"Point\"}", "type": "GeometryObject"},
	})

	res := IntegrationItemsAsGeoJSON(e, t, wId.String(), pId, uId1.String(), mId, 1, 10)
	res.Object().Value("type").String().IsEqual("FeatureCollection")
	features := res.Object().Value("features").Array()
	features.Length().IsEqual(1)
	f := features.Value(0).Object()
	f.Value("id").String().IsEqual(i1Id)
	f.Value("type").String().IsEqual("Feature")
	f.Value("properties").Object().IsEqual(map[string]any{
		"number": 1,
		"text":   "test1",
	})
	g := f.Value("geometry").Object()
	g.Value("type").String().IsEqual("Point")
	g.Value("coordinates").Array().IsEqual([]float64{139.28179282584915, 36.58570985749664})
}

// GET /projects/{projectIdOrAlias}/models/{modelIdOrKey}/items.geojson
func TestIntegrationItemsWithProjectAsGeoJSON(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)

	pId, _ := createProject(e, wId.String(), "test", "test", "test-1")
	mId, _ := createModel(e, pId, "test", "test", "test-1")
	fids := createFieldOfEachType(t, e, mId)
	sId, _, _ := getModel(e, mId)
	i1Id, _ := createItem(e, mId, sId, nil, []map[string]any{
		{"schemaFieldId": fids.textFId, "value": "test1", "type": "Text"},
		{"schemaFieldId": fids.integerFId, "value": 30, "type": "Integer"},
		{"schemaFieldId": fids.geometryObjectFid, "value": "{\"coordinates\":[[139.65439725962517,36.34793305387103],[139.61688622815393,35.910803456352724]],\"type\":\"LineString\"}", "type": "GeometryObject"},
		{"schemaFieldId": fids.geometryEditorFid, "value": "{\"coordinates\": [[[138.90306434425662,36.11737907906834],[138.90306434425662,36.33622175736386],[138.67187898370287,36.33622175736386],[138.67187898370287,36.11737907906834],[138.90306434425662,36.11737907906834]]],\"type\": \"Polygon\"}", "type": "GeometryEditor"},
	})

	res := IntegrationItemsWithProjectAsGeoJSON(e, t, wId.String(), pId, uId1.String(), mId, 1, 10)
	res.Object().Value("type").String().IsEqual("FeatureCollection")
	features := res.Object().Value("features").Array()
	features.Length().IsEqual(1)
	f := features.Value(0).Object()
	f.Value("id").String().IsEqual(i1Id)
	f.Value("type").String().IsEqual("Feature")
	f.Value("properties").Object().Value("text").String().IsEqual("test1")
	f.Value("properties").Object().Value("integer").Number().IsEqual(30)
	g := f.Value("geometry").Object()
	g.Value("type").String().IsEqual("LineString")
	g.Value("coordinates").Array().IsEqual([][]float64{{139.65439725962517, 36.34793305387103}, {139.61688622815393, 35.910803456352724}})
}

// GET /models/{modelId}/items.csv
func TestIntegrationItemsAsCSV(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)

	pId, _ := createProject(e, wId.String(), "test", "test", "test-1")
	mId, _ := createModel(e, pId, "test", "test", "test-1")
	fids := createFieldOfEachType(t, e, mId)
	sId, _, _ := getModel(e, mId)
	i1Id, _ := createItem(e, mId, sId, nil, []map[string]any{
		{"schemaFieldId": fids.textFId, "value": "test1", "type": "Text"},
		{"schemaFieldId": fids.geometryObjectFid, "value": "{\"coordinates\":[139.28179282584915,36.58570985749664],\"type\":\"Point\"}", "type": "GeometryObject"},
	})

	res := IntegrationItemsAsCSV(e, wId.String(), pId, uId1.String(), mId, 1, 10)
	expected := fmt.Sprintf("id,text,textArea,markdown,bool,select,integer,number,url,date,m_tag,m_checkbox\n%s,test1,,,,,,,,,,\n", i1Id)
	res.IsEqual(expected)
}

// GET /projects/{projectIdOrAlias}/models/{modelIdOrKey}/items.csv
func TestIntegrationItemsWithProjectAsCSV(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederUser)

	pId, _ := createProject(e, wId.String(), "test", "test", "test-1")
	mId, _ := createModel(e, pId, "test", "test", "test-1")
	fids := createFieldOfEachType(t, e, mId)
	sId, _, _ := getModel(e, mId)
	i1Id, _ := createItem(e, mId, sId, nil, []map[string]any{
		{"schemaFieldId": fids.textFId, "value": "test1", "type": "Text"},
		{"schemaFieldId": fids.integerFId, "value": 30, "type": "Integer"},
		{"schemaFieldId": fids.geometryObjectFid, "value": "{\"coordinates\":[[139.65439725962517,36.34793305387103],[139.61688622815393,35.910803456352724]],\"type\":\"LineString\"}", "type": "GeometryObject"},
		{"schemaFieldId": fids.geometryEditorFid, "value": "{\"coordinates\":[139.28179282584915,36.58570985749664],\"type\":\"Point\"}", "type": "GeometryEditor"},
	})

	res := IntegrationItemsWithProjectAsCSV(e, wId.String(), pId, uId1.String(), mId, 1, 10)
	expected := fmt.Sprintf("id,text,textArea,markdown,bool,select,integer,number,url,date,m_tag,m_checkbox\n%s,test1,,,,,30,,,,,\n", i1Id)
	res.IsEqual(expected)
}

// POST /models/{modelId}/items
func TestIntegrationCreateItemAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIItemCreate(e, wId0, pid, id.NewModelID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCreate(e, wId0, pid, id.NewModelID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCreate(e, wId0, pid, id.NewModelID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemCreate(e, wId0, pid, id.NewModelID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	iAPIItemCreate(e, wId0, pid, id.RandomKey()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	r := iAPIItemCreate(e, wId0, pid, mId1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]string{
					"id":    fId1.String(),
					"value": "test value",
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()
	r.Keys().
		ContainsAll("id", "modelId", "fields", "createdAt", "isMetadata", "updatedAt", "version", "parents", "refs")
	r.Value("fields").IsEqual([]any{
		map[string]string{
			"id":    fId1.String(),
			"type":  "text",
			"value": "test value",
			"key":   sfKey1.String(),
		},
	})
	r.Value("modelId").IsEqual(mId1.String())
	r.Value("refs").IsEqual([]string{"latest"})
	r.Value("isMetadata").IsEqual(false)
	r.Value("status").IsEqual("draft")

	obj := iAPIItemCreate(e, wId0, pid, mId1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]string{
					"key":   sfKey1.String(),
					"value": "test value 2",
				},
			},
			"metadataFields": []any{
				map[string]string{
					"key":   sfKey4.String(),
					"value": "true",
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()
	obj.
		Value("fields").
		IsEqual([]any{
			map[string]string{
				"id":    fId1.String(),
				"type":  "text",
				"value": "test value 2",
				"key":   sfKey1.String(),
			},
		})
	obj.
		Value("metadataFields").
		IsEqual([]any{
			map[string]any{
				"id":    fId4.String(),
				"type":  "bool",
				"value": true,
				"key":   sfKey4.String(),
			},
		})
	r2 := iAPIItemCreate(e, wId0, pid, mId2).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]string{
					"key":   sfKey3.String(),
					"type":  "reference",
					"value": itmId1.String(),
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	r2.
		Value("fields").
		IsEqual([]any{
			map[string]string{
				"id":    fId3.String(),
				"type":  "reference",
				"value": itmId1.String(),
				"key":   sfKey3.String(),
			},
		})
	r2.Value("referencedItems").Array().Value(0).Object().Keys().
		ContainsAll("id", "modelId", "fields", "createdAt", "updatedAt", "version", "parents", "refs")
	raw := r2.Value("referencedItems").Array().Value(0).Object().Raw()
	raw["id"] = itmId1.String()
	raw["modelId"] = mId1.String()

	obj2 := iAPIItemCreate(e, wId0, pid, mId4).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]string{
					"key":   sfKey7.String(),
					"value": "{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}",
				},
				map[string]string{
					"key":   sfKey8.String(),
					"value": "{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}",
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()
	obj2.
		Value("fields").
		IsEqual([]any{
			map[string]string{
				"id":    fId7.String(),
				"type":  "geometryObject",
				"value": "{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}",
				"key":   sfKey7.String(),
			},
			map[string]string{
				"id":    fId8.String(),
				"type":  "geometryEditor",
				"value": "{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}",
				"key":   sfKey8.String(),
			},
		})

}

func TestIntegrationCreateItemAPIWithDefaultValues(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	r := iAPIItemCreate(e, wId0, pid, dvmId).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]string{
					"id":    dvsfId.String(),
					"value": "test value",
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()
	r.Keys().
		ContainsAll("id", "modelId", "fields", "createdAt", "metadataFields", "isMetadata", "updatedAt", "version", "parents", "refs")
	r.Path("$.fields[:]").Array().Length().IsEqual(4)
	raw := r.Path("$.fields[:].value").Array().Raw()
	assert.True(t, slices.Contains(raw, any("default")))
	assert.True(t, slices.Contains(raw, any("default group")))
	assert.True(t, slices.Contains(raw, any("test value")))
	r.Path("$.metadataFields[:]").Array().Length().IsEqual(1)
	raw2 := r.Path("$.metadataFields[:].value").Array().Raw()
	assert.True(t, slices.Contains(raw2, true))
}

// A field the adapter fills on create (a default, a group instance) must not
// count as set twice when the client sets it too.
func TestIntegrationCreateItemAPIWithFieldsTheAdapterFills(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	fieldValue := func(r *httpexpect.Object, key string) any {
		for _, f := range r.Path("$.fields").Array().Iter() {
			if f.Object().Value("key").String().Raw() == key {
				return f.Object().Value("value").Raw()
			}
		}
		return nil
	}

	t.Run("defaulted field named by key only", func(t *testing.T) {
		r := iAPIItemCreate(e, wId0, pid, dvmId).
			WithHeader("authorization", "Bearer "+secret).
			WithJSON(map[string]any{
				"fields": []any{
					map[string]string{"key": "dvsf2", "value": "custom"},
				},
			}).
			Expect().
			Status(http.StatusOK).
			JSON().
			Object()
		assert.Equal(t, "custom", fieldValue(r, "dvsf2"))
	})

	t.Run("group field set by the client", func(t *testing.T) {
		igID := id.NewItemGroupID()
		r := iAPIItemCreate(e, wId0, pid, dvmId).
			WithHeader("authorization", "Bearer "+secret).
			WithJSON(map[string]any{
				"fields": []any{
					map[string]string{"key": "dvsf3", "type": "group", "value": igID.String()},
				},
			}).
			Expect().
			Status(http.StatusOK).
			JSON().
			Object()
		assert.Equal(t, igID.String(), fieldValue(r, "dvsf3"))
	})
}

// PATCH /items/{itemId}
func TestIntegrationUpdateItemAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIItemUpdate(e, wId0, pid, mId1, id.NewItemID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemUpdate(e, wId0, pid, mId1, id.NewItemID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemUpdate(e, wId0, pid, mId1, id.NewItemID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	r := iAPIItemUpdate(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]string{
					"id":    fId1.String(),
					"value": "test value",
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()
	r.Keys().
		ContainsAll("id", "modelId", "fields", "createdAt", "updatedAt", "version", "parents", "refs")
	r.Value("fields").IsEqual([]any{
		map[string]string{
			"id":    fId2.String(),
			"key":   "asset",
			"type":  "asset",
			"value": aid1.String(),
		},
		map[string]string{
			"id":    fId1.String(),
			"type":  "text",
			"value": "test value",
			"key":   sfKey1.String(),
		},
	})
	r.Value("modelId").IsEqual(mId1.String())
	r.Value("refs").IsEqual([]string{"latest"})

	iAPIItemUpdate(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]string{
					"id":    fId2.String(),
					"key":   "asset",
					"type":  "asset",
					"value": aid1.String(),
				},
				map[string]string{
					"key":   sfKey1.String(),
					"value": "test value 2",
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("fields").
		IsEqual([]any{
			map[string]string{
				"id":    fId2.String(),
				"key":   "asset",
				"type":  "asset",
				"value": aid1.String(),
			},
			map[string]string{
				"id":    fId1.String(),
				"type":  "text",
				"value": "test value 2",
				"key":   sfKey1.String(),
			},
		})

	r2 := iAPIItemUpdate(e, wId0, pid, mId2, itmId2).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]string{
					"key":   sfKey3.String(),
					"type":  "reference",
					"value": itmId1.String(),
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	r2.Value("fields").
		IsEqual([]any{
			map[string]string{
				"id":    fId3.String(),
				"type":  "reference",
				"value": itmId1.String(),
				"key":   sfKey3.String(),
			},
		})
	r2.Value("referencedItems").Array().Value(0).Object().Keys().
		ContainsAll("id", "modelId", "fields", "createdAt", "updatedAt", "version", "parents", "refs")
	raw := r2.Value("referencedItems").Array().Value(0).Object().Raw()
	raw["id"] = itmId1.String()
	raw["modelId"] = mId1.String()

	r = iAPIItemUpdate(e, wId0, pid, mId3, itmId4).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]any{
					"group": igId1.String(),
					"id":    fId5.String(),
					"type":  "asset",
					"value": []string{aid1.String()},
					"key":   sfKey5.String(),
				},
				// map[string]any{
				// 	"id":    fId6.String(),
				// 	"type":  "group",
				// 	"value": []string{gId1.String(), gId2.String()},
				// 	"key":   sfKey6.String(),
				// },
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	r.Value("fields").
		Array().
		IsEqualUnordered([]any{
			map[string]any{
				"group": igId1.String(),
				"id":    fId5.String(),
				"type":  "asset",
				"value": []string{aid1.String()},
				"key":   sfKey5.String(),
			},
			map[string]any{
				"group": igId2.String(),
				"id":    fId5.String(),
				"type":  "asset",
				"value": []string{aid2.String(), aid1.String()},
				"key":   sfKey5.String(),
			},
			map[string]any{
				"id":    fId6.String(),
				"type":  "group",
				"value": []string{igId1.String(), igId2.String()},
				"key":   sfKey6.String(),
			},
		})

	r = iAPIItemUpdate(e, wId0, pid, mId3, itmId4).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]any{
					"group": igId3.String(),
					"id":    fId5.String(),
					"type":  "asset",
					"value": []string{aid2.String()},
					"key":   sfKey5.String(),
				},
				map[string]any{
					"id":    fId6.String(),
					"type":  "group",
					"value": []string{igId1.String(), igId2.String(), igId3.String()},
					"key":   sfKey6.String(),
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	r.Value("fields").
		Array().
		IsEqualUnordered([]any{
			map[string]any{
				"group": igId1.String(),
				"id":    fId5.String(),
				"type":  "asset",
				"value": []string{aid1.String()},
				"key":   sfKey5.String(),
			},
			map[string]any{
				"group": igId2.String(),
				"id":    fId5.String(),
				"type":  "asset",
				"value": []string{aid2.String(), aid1.String()},
				"key":   sfKey5.String(),
			},
			map[string]any{
				"group": igId3.String(),
				"id":    fId5.String(),
				"type":  "asset",
				"value": []string{aid2.String()},
				"key":   sfKey5.String(),
			},
			map[string]any{
				"id":    fId6.String(),
				"type":  "group",
				"value": []string{igId1.String(), igId2.String(), igId3.String()},
				"key":   sfKey6.String(),
			},
		})

	r = iAPIItemUpdate(e, wId0, pid, mId3, itmId4).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]any{
					"id":    fId6.String(),
					"type":  "group",
					"value": []string{},
					"key":   sfKey6.String(),
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	r.Value("fields").
		IsEqual([]any{
			map[string]any{
				"id":    fId6.String(),
				"type":  "group",
				"value": []string{},
				"key":   sfKey6.String(),
			},
		})

	iAPIItemUpdate(e, wId0, pid, mId4, itmId5).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]string{
					"id":    fId7.String(),
					"key":   sfKey7.String(),
					"type":  "geometryObject",
					"value": "{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}",
				},
				map[string]string{
					"id":    fId8.String(),
					"key":   sfKey8.String(),
					"type":  "geometryEditor",
					"value": "{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}",
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("fields").
		IsEqual([]any{
			map[string]string{
				"id":    fId7.String(),
				"key":   sfKey7.String(),
				"type":  "geometryObject",
				"value": "{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}",
			},
			map[string]string{
				"id":    fId8.String(),
				"key":   sfKey8.String(),
				"type":  "geometryEditor",
				"value": "{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}",
			},
		})
}

// PATCH /items/{itemId} with version (optimistic concurrency control)
func TestIntegrationUpdateItemAPIVersion(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	get := func() *httpexpect.Object {
		return iAPIItemGet(e, wId0, pid, mId1, itmId1).
			WithHeader("authorization", "Bearer "+secret).
			Expect().
			Status(http.StatusOK).
			JSON().
			Object()
	}
	update := func(body map[string]any) *httpexpect.Response {
		return iAPIItemUpdate(e, wId0, pid, mId1, itmId1).
			WithHeader("authorization", "Bearer "+secret).
			WithJSON(body).
			Expect()
	}
	text := func(v string) []any {
		return []any{map[string]string{"id": fId1.String(), "value": v}}
	}
	meta := func(v bool) []any {
		return []any{map[string]any{"id": fId4.String(), "value": v}}
	}
	textOf := func(o *httpexpect.Object) *httpexpect.Value {
		return o.Value("fields").Array().
			Filter(func(_ int, f *httpexpect.Value) bool {
				return f.Object().Value("id").Raw() == fId1.String()
			}).
			Value(0).Object().Value("value")
	}
	metaOf := func(o *httpexpect.Object) *httpexpect.Value {
		return o.Value("metadataFields").Array().Value(0).Object().Value("value")
	}
	assertConflict := func(r *httpexpect.Response) {
		r.Status(http.StatusConflict).
			JSON().
			IsEqual(map[string]string{"error": "item has been changed before you change it"})
	}

	v0 := get().Value("version").String().NotEmpty().Raw()

	// without version: updated regardless of the current version, as before
	r := update(map[string]any{"fields": text("no version")}).
		Status(http.StatusOK).JSON().Object()
	v1 := r.Value("version").String().NotEqual(v0).Raw()
	textOf(r).IsEqual("no version")

	// stale version, when the item has no metadata item yet: nothing changes
	// and the item gets no metadata
	assertConflict(update(map[string]any{
		"fields":         text("stale"),
		"metadataFields": meta(true),
		"version":        v0,
	}))
	g := get()
	g.Value("version").IsEqual(v1)
	textOf(g).IsEqual("no version")
	g.NotContainsKey("metadataItemId")
	g.NotContainsKey("metadataFields")

	// matching version: the item and its metadata are updated
	r = update(map[string]any{
		"fields":         text("matching"),
		"metadataFields": meta(true),
		"version":        v1,
	}).Status(http.StatusOK).JSON().Object()
	v2 := r.Value("version").String().NotEqual(v1).Raw()
	textOf(r).IsEqual("matching")
	metaOf(r).IsEqual(true)

	// stale version, when the item has a metadata item: neither changes
	assertConflict(update(map[string]any{
		"fields":         text("stale"),
		"metadataFields": meta(false),
		"version":        v1,
	}))
	g = get()
	g.Value("version").IsEqual(v2)
	textOf(g).IsEqual("matching")
	metaOf(g).IsEqual(true)

	// stale version with metadataFields only: the metadata does not change
	assertConflict(update(map[string]any{
		"metadataFields": meta(false),
		"version":        v1,
	}))
	g = get()
	g.Value("version").IsEqual(v2)
	metaOf(g).IsEqual(true)

	// stale version with fields only: the item does not change
	assertConflict(update(map[string]any{
		"fields":  text("stale"),
		"version": v1,
	}))
	g = get()
	g.Value("version").IsEqual(v2)
	textOf(g).IsEqual("matching")

	// matching version with metadataFields only: the metadata is updated, and
	// the version of the item stays the same
	update(map[string]any{
		"metadataFields": meta(false),
		"version":        v2,
	}).Status(http.StatusOK)
	g = get()
	g.Value("version").IsEqual(v2)
	metaOf(g).IsEqual(false)

	// without version, with metadataFields: updated as before
	r = update(map[string]any{
		"fields":         text("no version 2"),
		"metadataFields": meta(true),
	}).Status(http.StatusOK).JSON().Object()
	r.Value("version").String().NotEqual(v2)
	textOf(r).IsEqual("no version 2")
	metaOf(r).IsEqual(true)

	// version is not a UUID
	update(map[string]any{
		"fields":  text("invalid"),
		"version": "invalid",
	}).Status(http.StatusBadRequest)
	textOf(get()).IsEqual("no version 2")
}

// GET /items/{itemId}
func TestIntegrationGetItemAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIItemGet(e, wId0, pid, mId1, id.NewItemID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemGet(e, wId0, pid, mId1, id.NewItemID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemGet(e, wId0, pid, mId1, id.NewItemID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemGet(e, wId0, pid, mId1, id.NewItemID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)

	iAPIItemGet(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().Keys().
		ContainsAll("id", "modelId", "fields", "createdAt", "updatedAt", "version", "parents", "refs")

	r2 := iAPIItemCreate(e, wId0, pid, mId2).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]string{
					"key":   sfKey3.String(),
					"type":  "reference",
					"value": itmId1.String(),
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	r2.
		Value("fields").
		IsEqual([]any{
			map[string]string{
				"id":    fId3.String(),
				"type":  "reference",
				"value": itmId1.String(),
				"key":   sfKey3.String(),
			},
		})
	r2.Value("referencedItems").Array().Value(0).Object().Keys().
		ContainsAll("id", "modelId", "fields", "createdAt", "updatedAt", "version", "parents", "refs")
	refItem1 := r2.Value("referencedItems").Array().Value(0).Object()
	refItem1.Value("id").String().IsEqual(itmId1.String())
	refItem1.Value("modelId").String().IsEqual(mId1.String())
	refItem1.Value("status").IsEqual("draft")
	refItem1Field1 := refItem1.Value("fields").Array().Value(0).Object()
	refItem1Field1.Value("id").String().IsEqual(fId2.String())
	refItem1Field1.Value("type").IsEqual("asset")
	refItem1Field1.Value("key").String().IsEqual("asset")

	refItem1Field1Value := refItem1Field1.Value("value").Object()
	refItem1Field1Value.Value("id").IsEqual(aid1)
	refItem1Field1Value.Value("projectId").IsEqual(pid)
	refItem1Field1Value.Value("previewType").IsEqual("unknown")
	refItem1Field1Value.Value("public").IsEqual(false)
	refItem1Field1Value.Value("totalSize").IsEqual(1000)
	refItem1Field1Value.Value("url").String().IsEqual(fmt.Sprintf("https://example.com/assets/%s/%s/aaa.jpg", auuid1[0:2], auuid1[2:]))

	//	get Metadata Item
	rm := iAPIItemGet(e, wId0, pid, mId1, itmId3).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()
	rm.
		Value("isMetadata").
		IsEqual(true)

	rm.Value("fields").
		IsEqual([]any{
			map[string]any{
				"id":    fId4.String(),
				"type":  "bool",
				"value": true,
				"key":   sfKey4.String(),
			},
		})

	r := iAPIItemGet(e, wId0, pid, mId3, itmId4).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	r.Value("fields").
		Array().
		IsEqualUnordered([]any{
			map[string]any{
				"group": igId1.String(),
				"id":    fId5.String(),
				"type":  "asset",
				"value": []string{aid1.String(), aid2.String()},
				"key":   sfKey5.String(),
			},
			map[string]any{
				"group": igId2.String(),
				"id":    fId5.String(),
				"type":  "asset",
				"value": []string{aid2.String(), aid1.String()},
				"key":   sfKey5.String(),
			},
			map[string]any{
				"id":    fId6.String(),
				"type":  "group",
				"value": []string{igId1.String(), igId2.String()},
				"key":   sfKey6.String(),
			},
		})

	r3 := iAPIItemGet(e, wId0, pid, mId4, itmId5).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	r3.Value("fields").
		IsEqual([]any{
			map[string]any{
				"id":    fId7.String(),
				"type":  "geometryObject",
				"value": "{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}",
				"key":   sfKey7.String(),
			},
			map[string]any{
				"id":    fId8.String(),
				"type":  "geometryEditor",
				"value": "{\n\"type\": \"Point\",\n\t\"coordinates\": [102.0, 0.5]\n}",
				"key":   sfKey8.String(),
			},
		})
}

// GET /items/{itemId}?ref=public vs ref=latest
func TestIntegrationGetItemAPIRef(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	// itmId1 has never been published: ref=public must not find it, ref=latest/default must.
	iAPIItemGet(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("ref", "public").
		Expect().
		Status(http.StatusNotFound)

	rDraft := iAPIItemGet(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("ref", "latest").
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()
	rDraft.Value("status").IsEqual("draft")
	rDraft.Value("fields").
		IsEqual([]any{
			map[string]string{
				"id":    fId2.String(),
				"key":   "asset",
				"type":  "asset",
				"value": aid1.String(),
			},
		})

	// Publish the current version, then diverge the draft from it.
	rPublished := iAPIItemPublish(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()
	rPublished.Value("refs").Array().ContainsAny("public")
	rPublished.Value("status").IsEqual("public")

	// refs alone can't tell a published-then-edited item from a draft; status can.
	iAPIItemUpdate(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"fields": []any{
				map[string]string{
					"id":    fId1.String(),
					"value": "draft-only value",
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("status").
		IsEqual("publicDraft")

	// ref=public must still return the published version, unaffected by the later draft edit.
	rPublic := iAPIItemGet(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("ref", "public").
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()
	rPublic.Value("refs").IsEqual([]string{"public"})
	// status describes the item, not the requested version
	rPublic.Value("status").IsEqual("publicDraft")
	rPublic.Value("fields").IsEqual([]any{
		map[string]string{
			"id":    fId2.String(),
			"key":   "asset",
			"type":  "asset",
			"value": aid1.String(),
		},
	})

	// ref=latest (and the default, no ref) must return the draft, including the new field.
	for _, q := range []map[string]any{{"ref": "latest"}, {}} {
		req := iAPIItemGet(e, wId0, pid, mId1, itmId1).
			WithHeader("authorization", "Bearer "+secret)
		for k, v := range q {
			req = req.WithQuery(k, v)
		}
		rLatest := req.
			Expect().
			Status(http.StatusOK).
			JSON().
			Object()
		rLatest.Value("refs").IsEqual([]string{"latest"})
		rLatest.Value("status").IsEqual("publicDraft")
		rLatest.Value("fields").IsEqual([]any{
			map[string]string{
				"id":    fId2.String(),
				"key":   "asset",
				"type":  "asset",
				"value": aid1.String(),
			},
			map[string]string{
				"id":    fId1.String(),
				"type":  "text",
				"value": "draft-only value",
				"key":   sfKey1.String(),
			},
		})
	}

	// A caller without read permission still gets rejected regardless of ref.
	iAPIItemGet(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer secret_abc").
		WithQuery("ref", "public").
		Expect().
		Status(http.StatusUnauthorized)
}

// DELETE /items/{itemId}
func TestIntegrationDeleteItemAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIItemDelete(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemGet(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().Keys().
		ContainsAll("id", "modelId", "fields", "createdAt", "updatedAt", "version", "parents", "refs")

	iAPIItemDelete(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().Keys().
		ContainsAll("id")

	iAPIItemGet(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound)
}

// POST /items/{itemId}/publish
func TestIntegrationPublishItemAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIItemPublish(e, wId0, pid, mId0, id.NewItemID()).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemPublish(e, wId0, pid, mId0, id.NewItemID()).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemPublish(e, wId0, pid, mId0, id.NewItemID()).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemPublish(e, wId0, pid, mId0, id.NewItemID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound).
		JSON().
		IsEqual(map[string]any{"error": "not found"})

	iAPIItemPublish(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("refs").
		Array().
		ContainsAny("public")

	iAPIItemGet(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("refs").
		Array().
		ContainsAny("public")
}

// POST /items/{itemId}/unpublish
func TestIntegrationUnpublishItemAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeeder)

	iAPIItemUnpublish(e, wId0, pid, mId1, itmId1).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemUnpublish(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemUnpublish(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	// unknown item
	iAPIItemUnpublish(e, wId0, pid, mId1, id.NewItemID()).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound).
		JSON().
		IsEqual(map[string]any{"error": "not found"})

	// item of another model
	iAPIItemUnpublish(e, wId0, pid, mId0, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusNotFound).
		JSON().
		IsEqual(map[string]any{"error": "not found"})

	// an item that was never published is returned as is
	iAPIItemUnpublish(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("refs").
		Array().
		NotContainsAny("public")

	iAPIItemPublish(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("refs").
		Array().
		ContainsAny("public")

	rUnpublished := iAPIItemUnpublish(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		HasValue("id", itmId1.String())
	rUnpublished.Value("refs").Array().NotContainsAny("public")
	rUnpublished.Value("status").IsEqual("draft")

	iAPIItemGet(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object().
		Value("refs").
		Array().
		NotContainsAny("public")

	// the public ref is gone: ref=public no longer finds the item
	iAPIItemGet(e, wId0, pid, mId1, itmId1).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("ref", "public").
		Expect().
		Status(http.StatusNotFound)
}

func assertItem(v *httpexpect.Value, assetEmbeded bool) {
	o := v.Object()
	o.Value("id").IsEqual(itmId1.String())
	if assetEmbeded {
		a := o.Value("fields").Array()
		a.Length().IsEqual(1)
		a.Value(0).Object().Value("value").Object().
			HasValue("id", aid1.String()).
			NotContainsKey("contentType").
			NotContainsKey("file").
			NotContainsKey("name").
			HasValue("previewType", "unknown").
			HasValue("projectId", pid.String()).
			HasValue("totalSize", 1000).
			HasValue("url", fmt.Sprintf("https://example.com/assets/%s/%s/aaa.jpg", auuid1[0:2], auuid1[2:]))
	} else {
		o.Value("fields").IsEqual([]map[string]any{
			{
				"id":    fId2.String(),
				"key":   "asset",
				"type":  "asset",
				"value": aid1.String(),
			},
		})
	}
	o.Value("parents").IsEqual([]any{})
	o.Value("refs").IsEqual([]string{"latest"})
	o.Value("status").IsEqual("draft")
}

func baseSeederWithTextItem(ctx context.Context, r *repo.Container, gr *gateway.Container) error {
	// First run the base seeder
	if err := baseSeeder(ctx, r, gr); err != nil {
		return err
	}

	// Add an item with text field for filtering
	itmWithText := item.New().NewID().
		Schema(id.SchemaID(sid1)).
		Model(id.ModelID(mId1)).
		Project(id.ProjectID(pid)).
		User(uId).
		Thread(id.NewThreadID().Ref()).
		Fields([]*item.Field{
			item.NewField(fId1, value.TypeText.Value("this is a test value").AsMultiple(), nil),
		}).
		MustBuild()
	if err := r.Item.Save(ctx, itmWithText); err != nil {
		return err
	}

	return nil
}

// POST /items/filter - Complex filtering with request body
func TestIntegrationItemFilterPostAPI(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederWithTextItem)

	// Unauthorized tests
	iAPIItemFilterPost(e, wId0, pid, mId1).
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemFilterPost(e, wId0, pid, mId1).
		WithHeader("authorization", "secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	iAPIItemFilterPost(e, wId0, pid, mId1).
		WithHeader("authorization", "Bearer secret_abc").
		Expect().
		Status(http.StatusUnauthorized)

	// Not found test
	iAPIItemFilterPost(e, wId0, pid, id.NewModelID()).
		WithHeader("authorization", "Bearer "+secret).
		WithJSON(map[string]any{
			"filter": map[string]any{
				"string": map[string]any{
					"fieldId": map[string]any{
						"type":    "field",
						"fieldId": fId1.String(),
					},
					"operator": "contains",
					"value":    "test",
				},
			},
		}).
		Expect().
		Status(http.StatusNotFound)

	// Basic functionality test with complex filter
	r := iAPIItemFilterPost(e, wId0, pid, mId1).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 1).
		WithQuery("perPage", 5).
		WithQuery("sort", "createdAt").
		WithQuery("dir", "desc").
		WithQuery("ref", "latest").
		WithQuery("asset", "all").
		WithJSON(map[string]any{
			"filter": map[string]any{
				"string": map[string]any{
					"fieldId": map[string]any{
						"type":    "field",
						"fieldId": fId1.String(),
					},
					"operator": "contains",
					"value":    "test",
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	r.HasValue("page", 1)
	r.HasValue("perPage", 5)
	r.Value("items").Array().Length().IsEqual(1)
	r.Value("items").Array().Value(0).Object().Keys().
		ContainsAll("id", "modelId", "fields", "createdAt", "updatedAt", "version", "parents", "refs")

	// Test with AND condition
	r2 := iAPIItemFilterPost(e, wId0, pid, mId1).
		WithHeader("authorization", "Bearer "+secret).
		WithQuery("page", 1).
		WithQuery("perPage", 10).
		WithJSON(map[string]any{
			"filter": map[string]any{
				"and": []any{
					map[string]any{
						"string": map[string]any{
							"fieldId": map[string]any{
								"type":    "field",
								"fieldId": fId1.String(),
							},
							"operator": "contains",
							"value":    "test",
						},
					},
					map[string]any{
						"nullable": map[string]any{
							"fieldId": map[string]any{
								"type":    "field",
								"fieldId": fId1.String(),
							},
							"operator": "notEmpty",
						},
					},
				},
			},
		}).
		Expect().
		Status(http.StatusOK).
		JSON().
		Object()

	r2.Value("items").Array().Length().IsEqual(1)
	r2.HasValue("totalCount", 1)
}

// Helper functions for new API endpoints
func iAPIItemFilterPost(e *httpexpect.Expect, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey any) *httpexpect.Request {
	endpoint := "/api/{workspaceIdOrAlias}/projects/{projectIdOrAlias}/models/{modelIdOrKey}/items/filter"
	return e.POST(endpoint, workspaceIdOrAlias, projectIdOrAlias, modelIdOrKey)
}

var (
	tagMId     = id.NewModelID()
	tagSId     = id.NewSchemaID()
	tagMSId    = id.NewSchemaID()
	tagTextFId = id.NewFieldID()
	tagFId     = id.NewFieldID()
	tagsFId    = id.NewFieldID()
	tagKey     = id.NewKey("m-tag")
	tagsKey    = id.NewKey("m-tags")
	tagA       = schema.NewTag("tag-a", schema.TagColorVolcano)
	tagB       = schema.NewTag("タグB", schema.TagColorOrange)
)

// baseSeederWithTagFields adds a model whose metadata schema has a single and a multiple tag field.
func baseSeederWithTagFields(ctx context.Context, r *repo.Container, gr *gateway.Container) error {
	if err := baseSeeder(ctx, r, gr); err != nil {
		return err
	}

	text := schema.NewField(schema.NewText(nil).TypeProperty()).ID(tagTextFId).Key(id.NewKey("tag-model-text")).MustBuild()
	s := schema.New().ID(tagSId).Workspace(wId0).Project(pid).Fields([]*schema.Field{text}).MustBuild()
	if err := r.Schema.Save(ctx, s); err != nil {
		return err
	}

	tf := lo.Must(schema.NewFieldTag(schema.TagList{tagA, tagB}))
	tag := schema.NewField(tf.TypeProperty()).ID(tagFId).Key(tagKey).MustBuild()
	tags := schema.NewField(tf.TypeProperty()).ID(tagsFId).Key(tagsKey).Multiple(true).MustBuild()
	ms := schema.New().ID(tagMSId).Workspace(wId0).Project(pid).Fields([]*schema.Field{tag, tags}).MustBuild()
	if err := r.Schema.Save(ctx, ms); err != nil {
		return err
	}

	m := model.New().
		ID(tagMId).
		Name("tag model").
		Key(id.NewKey("tag-model")).
		Project(pid).
		Schema(s.ID()).
		Metadata(ms.ID().Ref()).
		Order(10).
		MustBuild()
	return r.Model.Save(ctx, m)
}

// tagJSON is how the integration API returns a tag field value.
func tagJSON(t *schema.Tag) map[string]any {
	return map[string]any{"id": t.ID().String(), "name": t.Name(), "color": string(t.Color())}
}

// Tag values are sent as tag names. Malformed values must return a field validation error, not panic.
func TestIntegrationItemAPITagFields(t *testing.T) {
	e := StartServer(t, &app.Config{}, true, baseSeederWithTagFields)

	create := func(metadataFields ...any) *httpexpect.Response {
		return iAPIItemCreate(e, wId0, pid, tagMId).
			WithHeader("authorization", "Bearer "+secret).
			WithJSON(map[string]any{
				"fields":         []any{map[string]any{"key": "tag-model-text", "value": "v"}},
				"metadataFields": metadataFields,
			}).
			Expect()
	}
	assertFieldError := func(res *httpexpect.Response, field, code string) {
		details := res.Status(http.StatusBadRequest).JSON().Object().Value("details").Array()
		details.Length().IsEqual(1)
		details.Value(0).Object().Value("field").IsEqual(field)
		details.Value(0).Object().Value("code").IsEqual(code)
	}

	t.Run("create with tag names", func(t *testing.T) {
		create(
			map[string]any{"key": tagKey.String(), "value": "タグB"},
			map[string]any{"key": tagsKey.String(), "value": []any{"tag-a", "タグB"}},
		).
			Status(http.StatusOK).
			JSON().Object().
			Value("metadataFields").
			IsEqual([]any{
				map[string]any{"id": tagFId.String(), "type": "tag", "value": tagJSON(tagB), "key": tagKey.String()},
				map[string]any{"id": tagsFId.String(), "type": "tag", "value": []any{tagJSON(tagA), tagJSON(tagB)}, "key": tagsKey.String()},
			})
	})

	t.Run("update a multiple tag field with tag names", func(t *testing.T) {
		itemID := create(map[string]any{"key": tagsKey.String(), "value": []any{"tag-a"}}).
			Status(http.StatusOK).
			JSON().Object().Value("id").String().Raw()

		iAPIItemUpdate(e, wId0, pid, tagMId, itemID).
			WithHeader("authorization", "Bearer "+secret).
			WithJSON(map[string]any{
				"metadataFields": []any{map[string]any{"key": tagsKey.String(), "value": []any{"タグB", "tag-a"}}},
			}).
			Expect().
			Status(http.StatusOK).
			JSON().Object().
			Value("metadataFields").
			IsEqual([]any{
				map[string]any{"id": tagsFId.String(), "type": "tag", "value": []any{tagJSON(tagB), tagJSON(tagA)}, "key": tagsKey.String()},
			})
	})

	t.Run("unknown tag name in a single tag field", func(t *testing.T) {
		assertFieldError(create(map[string]any{"key": tagKey.String(), "value": "unknown"}), tagKey.String(), "CONSTRAINT_VIOLATION")
	})

	t.Run("unknown tag name in a multiple tag field", func(t *testing.T) {
		assertFieldError(create(map[string]any{"key": tagsKey.String(), "value": []any{"tag-a", "unknown"}}), tagsKey.String()+"[1]", "CONSTRAINT_VIOLATION")
	})

	t.Run("object value in a single tag field", func(t *testing.T) {
		assertFieldError(create(map[string]any{"key": tagKey.String(), "value": map[string]any{"name": "tag-a"}}), tagKey.String(), "TYPE_MISMATCH")
	})

	t.Run("object in a multiple tag field", func(t *testing.T) {
		assertFieldError(create(map[string]any{"key": tagsKey.String(), "value": []any{"tag-a", map[string]any{}}}), tagsKey.String()+"[1]", "TYPE_MISMATCH")
	})

	t.Run("list in a single tag field", func(t *testing.T) {
		assertFieldError(create(map[string]any{"key": tagKey.String(), "value": []any{"tag-a"}}), tagKey.String(), "TYPE_MISMATCH")
	})
}
