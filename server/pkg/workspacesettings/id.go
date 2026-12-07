package workspacesettings

import (
	"github.com/reearth/reearth-cms/server/pkg/id"
)

type ID = id.WorkspaceID
type ResourceID = id.ResourceID

var NewID = id.NewWorkspaceID
var NewResourceID = id.NewResourceID

var MustID = id.MustWorkspaceID
var MustResourceID = id.MustResourceID

var IDFrom = id.WorkspaceIDFrom
var ResourceIDFrom = id.ResourceIDFrom

var IDFromRef = id.WorkspaceIDFromRef
var ResourceIDFromRef = id.ResourceIDFromRef

var ErrInvalidID = id.ErrInvalidID
