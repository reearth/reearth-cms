package workspace

import (
	"github.com/reearth/reearth-cms/server/pkg/id"
)

type ID = id.WorkspaceID
type IDList = id.WorkspaceIDList
type UserID = id.UserID
type IntegrationID = id.IntegrationID
type IntegrationIDList = id.IntegrationIDList

var NewID = id.NewWorkspaceID
var MustID = id.MustWorkspaceID
var IDFrom = id.WorkspaceIDFrom
var IDFromRef = id.WorkspaceIDFromRef
var IDListFrom = id.WorkspaceIDListFrom
var IntegrationIDFrom = id.IntegrationIDFrom
var ErrInvalidID = id.ErrInvalidID

// IDOrAlias is a workspace ID or a workspace alias.
type IDOrAlias = id.WorkspaceIDOrAlias
