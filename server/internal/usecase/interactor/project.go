package interactor

import (
	"context"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/project"
	"github.com/reearth/reearth-cms/server/pkg/rbac"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/rerror"
	"github.com/reearth/reearthx/usecasex"
	"github.com/reearth/reearthx/util"
	"github.com/samber/lo"
)

type Project struct {
	repos    *repo.Container
	gateways *gateway.Container
}

func NewProject(r *repo.Container, g *gateway.Container) interfaces.Project {
	return &Project{
		repos:    r,
		gateways: g,
	}
}

func (i *Project) authz() gateway.Authorization {
	if i.gateways == nil {
		return nil
	}
	return i.gateways.Authorization
}

func (i *Project) checkPermissions(ctx context.Context, projects project.List, action rbac.Action) error {
	return doCheckPermission(ctx, i.gateways, rbac.ResourceProject, action, lo.Uniq(projects.Workspaces())...)
}

func (i *Project) Fetch(ctx context.Context, ids []id.ProjectID, operator *usecase.Operator) (project.List, error) {
	return Run1(ctx, operator, i.repos, Usecase(), func(ctx context.Context) (project.List, error) {
		projects, err := i.repos.Project.FindByIDs(ctx, ids)
		if err != nil {
			return nil, err
		}
		if err := i.checkPermissions(ctx, projects, rbac.ActionList); err != nil {
			return nil, err
		}
		return projects, nil
	})
}

func (i *Project) FindByWorkspace(ctx context.Context, wid id.WorkspaceID, f *interfaces.ProjectFilter, operator *usecase.Operator) (project.List, *usecasex.PageInfo, error) {
	return Run2(ctx, operator, i.repos,
		Usecase().
			WithPermission(i.authz(), rbac.ResourceProject, rbac.ActionList, wid).
			Transaction(),
		func(ctx context.Context) (project.List, *usecasex.PageInfo, error) {
			if f == nil {
				f = &interfaces.ProjectFilter{}
			}
			if f.WorkspaceIds == nil {
				f.WorkspaceIds = &id.WorkspaceIDList{}
			}
			f.WorkspaceIds = new(append(*f.WorkspaceIds, wid))
			return i.repos.Project.Search(ctx, *f)
		})
}

func (i *Project) Search(ctx context.Context, f interfaces.ProjectFilter, operator *usecase.Operator) (project.List, *usecasex.PageInfo, error) {
	return Run2(ctx, operator, i.repos, Usecase(), func(ctx context.Context) (project.List, *usecasex.PageInfo, error) {
		publicOnly := f.WorkspaceIds == nil || len(*f.WorkspaceIds) == 0
		if publicOnly {
			f.Visibility = lo.ToPtr(project.VisibilityPublic)
		}
		projects, pageInfo, err := i.repos.Project.Search(ctx, f)
		if err != nil {
			return nil, nil, err
		}
		if publicOnly {
			return projects, pageInfo, nil
		}
		if err := i.checkPermissions(ctx, projects, rbac.ActionList); err != nil {
			return nil, nil, err
		}
		return projects, pageInfo, nil
	})
}

func (i *Project) FindByIDOrAlias(ctx context.Context, wsIdOrAlias id.WorkspaceIDOrAlias, idOrAlias project.IDOrAlias, operator *usecase.Operator) (*project.Project, error) {
	w, err := i.gateways.Accounts.FindWorkspaceByIDOrAlias(ctx, workspace.IDOrAlias(wsIdOrAlias))
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, rerror.ErrNotFound
	}
	return Run1(ctx, operator, i.repos,
		Usecase().WithPermission(i.authz(), rbac.ResourceProject, rbac.ActionRead, w.ID()),
		func(ctx context.Context) (*project.Project, error) {
			return i.repos.Project.FindByIDOrAlias(ctx, w.ID(), idOrAlias)
		})
}

func (i *Project) Create(ctx context.Context, param interfaces.CreateProjectParam, op *usecase.Operator) (_ *project.Project, err error) {
	if !op.IsUserOrIntegration() {
		return nil, interfaces.ErrInvalidOperator
	}

	visibility := project.VisibilityPublic
	if param.Accessibility != nil && param.Accessibility.Visibility != nil {
		visibility = *param.Accessibility.Visibility
	}

	if i.gateways != nil && i.gateways.PolicyChecker != nil {
		policyReq := gateway.PolicyCheckRequest{
			WorkspaceID: param.WorkspaceID,
			CheckType:   gateway.PolicyCheckGeneralOperationAllowed,
			Value:       1,
		}

		policyResp, err := i.gateways.PolicyChecker.CheckPolicy(ctx, policyReq)
		if err != nil {
			return nil, err
		}
		if !policyResp.Allowed {
			return nil, interfaces.ErrOperationDenied
		}

		var checkType gateway.PolicyCheckType
		if visibility == project.VisibilityPublic {
			checkType = gateway.PolicyCheckGeneralPublicProjectCreation
		} else {
			checkType = gateway.PolicyCheckGeneralPrivateProjectCreation
		}

		policyReq.CheckType = checkType
		policyResp, err = i.gateways.PolicyChecker.CheckPolicy(ctx, policyReq)
		if err != nil {
			return nil, err
		}
		if !policyResp.Allowed {
			return nil, interfaces.ErrProjectCreationLimitExceeded
		}
	}

	return Run1(ctx, op, i.repos,
		Usecase().
			WithWritableWorkspaces(param.WorkspaceID).
			WithPermission(i.authz(), rbac.ResourceProject, rbac.ActionCreate, param.WorkspaceID).
			Transaction(),
		func(ctx context.Context) (_ *project.Project, err error) {
			pid := id.NewProjectID()
			pb := project.New().
				ID(pid).
				Workspace(param.WorkspaceID)
			if param.Name != nil {
				pb = pb.Name(*param.Name)
			}
			if param.Description != nil {
				pb = pb.Description(*param.Description)
			}
			if param.License != nil {
				pb = pb.License(*param.License)
			}
			if param.Readme != nil {
				pb = pb.Readme(*param.Readme)
			}
			alias := lo.FromPtr(param.Alias)
			if alias == "" {
				alias = "p-" + pid.String()
			}
			ok, err := i.repos.Project.IsAliasAvailable(ctx, param.WorkspaceID, alias)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, interfaces.ErrProjectAliasAlreadyUsed
			}
			pb = pb.Alias(alias)
			if len(param.RequestRoles) > 0 {
				pb = pb.RequestRoles(param.RequestRoles)
			} else {
				pb = pb.RequestRoles([]workspace.Role{})
			}

			if param.Accessibility != nil && param.Accessibility.Visibility != nil {
				accessibility := project.NewAccessibility(*param.Accessibility.Visibility, nil, nil, nil)
				pb = pb.Accessibility(accessibility)
			}

			if param.Topics != nil {
				pb = pb.Topics(*param.Topics)
			}

			proj, err := pb.Build()
			if err != nil {
				return nil, err
			}

			err = i.repos.Project.Save(ctx, proj)
			if err != nil {
				return nil, err
			}
			return proj, nil
		})
}

func (i *Project) Update(ctx context.Context, param interfaces.UpdateProjectParam, op *usecase.Operator) (_ *project.Project, err error) {
	if !op.IsUserOrIntegration() {
		return nil, interfaces.ErrInvalidOperator
	}

	p, err := i.repos.Project.FindByID(ctx, param.ID)
	if err != nil {
		return nil, err
	}

	if i.gateways != nil && i.gateways.PolicyChecker != nil {
		policyReq := gateway.PolicyCheckRequest{
			WorkspaceID: p.Workspace(),
			CheckType:   gateway.PolicyCheckGeneralOperationAllowed,
			Value:       1,
		}

		policyResp, err := i.gateways.PolicyChecker.CheckPolicy(ctx, policyReq)
		if err != nil {
			return nil, err
		}
		if !policyResp.Allowed {
			return nil, interfaces.ErrOperationDenied
		}
	}

	if param.Accessibility != nil && param.Accessibility.Visibility != nil {
		newVisibility := *param.Accessibility.Visibility
		oldVisibility := project.VisibilityPublic
		if p.Accessibility() != nil {
			oldVisibility = p.Accessibility().Visibility()
		}

		if oldVisibility != newVisibility {
			checkType := gateway.PolicyCheckGeneralPublicProjectCreation
			if newVisibility == project.VisibilityPrivate {
				checkType = gateway.PolicyCheckGeneralPrivateProjectCreation
			}

			if err := i.ensurePolicy(ctx, p.Workspace(), checkType, 1); err != nil {
				return nil, err
			}
		}
	}

	return Run1(ctx, op, i.repos,
		Usecase().
			WithWritableWorkspaces(p.Workspace()).
			WithPermission(i.authz(), rbac.ResourceProject, rbac.ActionUpdate, p.Workspace()).
			Transaction(),
		func(ctx context.Context) (_ *project.Project, err error) {
			if param.Name != nil {
				p.UpdateName(*param.Name)
			}

			if param.Description != nil {
				p.UpdateDescription(*param.Description)
			}

			if param.License != nil {
				p.UpdateLicense(*param.License)
			}

			if param.Readme != nil {
				p.UpdateReadMe(*param.Readme)
			}

			if param.Alias != nil && *param.Alias != p.Alias() {
				ok, err := i.repos.Project.IsAliasAvailable(ctx, p.Workspace(), *param.Alias)
				if err != nil {
					return nil, err
				}
				if !ok {
					return nil, interfaces.ErrProjectAliasAlreadyUsed
				}

				if err := p.UpdateAlias(*param.Alias); err != nil {
					return nil, err
				}
			}

			if param.Accessibility != nil {
				if !op.IsMaintainingWorkspace(p.Workspace()) {
					return nil, interfaces.ErrOperationDenied
				}
				accessibility := p.Accessibility()
				if accessibility == nil {
					accessibility = project.NewPublicAccessibility()
				}

				if param.Accessibility.Visibility != nil {
					accessibility.SetVisibility(*param.Accessibility.Visibility)
				}
				if param.Accessibility.Publication != nil && accessibility.Visibility() == project.VisibilityPrivate {
					accessibility.SetPublication(project.NewPublicationSettings(param.Accessibility.Publication.PublicModels, param.Accessibility.Publication.PublicAssets))
				}
				if param.Accessibility.Posting != nil {
					ps, err := project.NewPostingSettings(accessibility.PostingEnabled(), param.Accessibility.Posting.AllowedOrigins)
					if err != nil {
						return nil, err
					}
					accessibility.SetPosting(ps)
				}
				p.SetAccessibility(*accessibility)
			}

			if param.RequestRoles != nil {
				p.SetRequestRoles(param.RequestRoles)
			}

			if param.Topics != nil {
				p.SetTopics(*param.Topics)
			}

			p.SetUpdatedAt(util.Now())
			if err := i.repos.Project.Save(ctx, p); err != nil {
				return nil, err
			}

			return p, nil
		})
}

func (i *Project) ensurePolicy(ctx context.Context, wID workspace.ID, checkType gateway.PolicyCheckType, value int64) error {
	if i.gateways == nil || i.gateways.PolicyChecker == nil {
		return nil
	}

	policyReq := gateway.PolicyCheckRequest{
		WorkspaceID: wID,
		CheckType:   checkType,
		Value:       value,
	}

	policyResp, err := i.gateways.PolicyChecker.CheckPolicy(ctx, policyReq)
	if err != nil {
		return err
	}
	if !policyResp.Allowed {
		return interfaces.ErrProjectCreationLimitExceeded
	}

	return nil
}

func (i *Project) CheckAlias(ctx context.Context, wId id.WorkspaceID, alias string) (bool, error) {
	return Run1(ctx, nil, i.repos, Usecase().Transaction(),
		func(ctx context.Context) (bool, error) {
			if !project.CheckAliasPattern(alias) {
				return false, project.ErrInvalidAlias
			}

			return i.repos.Project.IsAliasAvailable(ctx, wId, alias)
		})
}

func (i *Project) Delete(ctx context.Context, projectID id.ProjectID, op *usecase.Operator) (err error) {
	if !op.IsUserOrIntegration() {
		return interfaces.ErrInvalidOperator
	}
	proj, err := i.repos.Project.FindByID(ctx, projectID)
	if err != nil {
		return err
	}

	if i.gateways != nil && i.gateways.PolicyChecker != nil {
		policyReq := gateway.PolicyCheckRequest{
			WorkspaceID: proj.Workspace(),
			CheckType:   gateway.PolicyCheckGeneralOperationAllowed,
			Value:       1,
		}

		policyResp, err := i.gateways.PolicyChecker.CheckPolicy(ctx, policyReq)
		if err != nil {
			return err
		}
		if !policyResp.Allowed {
			return interfaces.ErrOperationDenied
		}
	}

	return Run0(ctx, op, i.repos,
		Usecase().
			WithWritableWorkspaces(proj.Workspace()).
			WithPermission(i.authz(), rbac.ResourceProject, rbac.ActionDelete, proj.Workspace()).
			Transaction(),
		func(ctx context.Context) error {
			// Deleting a project does not cascade to its data yet,
			// so reject deletion while the project still has models or groups.
			count, err := i.repos.Model.CountByProject(ctx, projectID)
			if err != nil {
				return err
			}
			if count > 0 {
				return interfaces.ErrProjectHasModels
			}
			groups, err := i.repos.Group.FindByProject(ctx, projectID)
			if err != nil {
				return err
			}
			if len(groups) > 0 {
				return interfaces.ErrProjectHasGroups
			}
			return i.repos.Project.Remove(ctx, projectID)
		})
}

func (i *Project) CreateAPIKey(ctx context.Context, param interfaces.CreateAPITokenParam, op *usecase.Operator) (*project.Project, *project.APIKeyID, error) {
	p, err := i.repos.Project.FindByID(ctx, param.ProjectID)
	if err != nil {
		return nil, nil, err
	}

	return Run2(ctx, op, i.repos,
		Usecase().
			WithMaintainableWorkspaces(p.Workspace()).
			WithPermission(i.authz(), rbac.ResourceProject, rbac.ActionManageAPIKeys, p.Workspace()).
			Transaction(),
		func(ctx context.Context) (*project.Project, *project.APIKeyID, error) {
			if !op.IsMaintainingProject(p.ID()) {
				return nil, nil, interfaces.ErrOperationDenied
			}

			a := p.Accessibility()
			if a == nil || a.Visibility() != project.VisibilityPrivate {
				return nil, nil, interfaces.ErrInvalidProject
			}

			key := project.NewAPIKeyBuilder().
				NewID().
				Name(param.Name).
				Description(param.Description).
				Publication(project.NewPublicationSettings(param.Publication.PublicModels, param.Publication.PublicAssets)).
				GenerateKey().
				Build()

			a.AddAPIKey(*key)
			p.SetAccessibility(*a)

			if err := i.repos.Project.Save(ctx, p); err != nil {
				return nil, nil, err
			}

			return p, key.ID().Ref(), nil
		})
}

func (i *Project) UpdateAPIKey(ctx context.Context, param interfaces.UpdateAPITokenParam, op *usecase.Operator) (*project.Project, error) {
	p, err := i.repos.Project.FindByID(ctx, param.ProjectID)
	if err != nil {
		return nil, err
	}

	return Run1(ctx, op, i.repos,
		Usecase().
			WithMaintainableWorkspaces(p.Workspace()).
			WithPermission(i.authz(), rbac.ResourceProject, rbac.ActionManageAPIKeys, p.Workspace()).
			Transaction(),
		func(ctx context.Context) (*project.Project, error) {
			if !op.IsMaintainingProject(p.ID()) {
				return nil, interfaces.ErrOperationDenied
			}

			a := p.Accessibility()
			if a == nil || a.Visibility() != project.VisibilityPrivate {
				return nil, interfaces.ErrInvalidProject
			}

			key := a.APIKeyById(param.TokenId)
			if key == nil {
				return nil, rerror.ErrNotFound
			}

			if param.Name != nil {
				key.SetName(*param.Name)
			}
			if param.Description != nil {
				key.SetDescription(*param.Description)
			}
			if param.Publication != nil {
				key.SetPublication(*project.NewPublicationSettings(param.Publication.PublicModels, param.Publication.PublicAssets))
			}

			a.UpdateAPIKey(*key)
			p.SetAccessibility(*a)

			if err := i.repos.Project.Save(ctx, p); err != nil {
				return nil, err
			}

			return p, nil
		})
}

func (i *Project) DeleteAPIKey(ctx context.Context, pId id.ProjectID, kId id.APIKeyID, op *usecase.Operator) (*project.Project, error) {
	p, err := i.repos.Project.FindByID(ctx, pId)
	if err != nil {
		return nil, err
	}

	return Run1(ctx, op, i.repos,
		Usecase().
			WithMaintainableWorkspaces(p.Workspace()).
			WithPermission(i.authz(), rbac.ResourceProject, rbac.ActionManageAPIKeys, p.Workspace()).
			Transaction(),
		func(ctx context.Context) (*project.Project, error) {
			if !op.IsMaintainingProject(p.ID()) {
				return nil, interfaces.ErrOperationDenied
			}

			a := p.Accessibility()
			if a == nil || a.Visibility() != project.VisibilityPrivate {
				return nil, interfaces.ErrInvalidProject
			}

			if a.APIKeyById(kId) == nil {
				return nil, rerror.ErrNotFound
			}

			a.RemoveAPIKey(kId)
			p.SetAccessibility(*a)

			if err := i.repos.Project.Save(ctx, p); err != nil {
				return nil, err
			}

			return p, nil
		})
}

func (i *Project) RegenerateAPIKeyKey(ctx context.Context, param interfaces.RegenerateKeyParam, op *usecase.Operator) (*project.Project, error) {
	if op.AcOperator.User == nil {
		return nil, interfaces.ErrInvalidOperator
	}
	p, err := i.repos.Project.FindByID(ctx, param.ProjectId)
	if err != nil {
		return nil, err
	}

	return Run1(ctx, op, i.repos,
		Usecase().
			WithPermission(i.authz(), rbac.ResourceProject, rbac.ActionManageAPIKeys, p.Workspace()).
			Transaction(),
		func(ctx context.Context) (*project.Project, error) {
			if !op.IsOwningProject(p.ID()) {
				return nil, interfaces.ErrOperationDenied
			}

			if p.Accessibility().Visibility() != project.VisibilityPrivate {
				return nil, interfaces.ErrInvalidProject
			}

			key := p.Accessibility().APIKeyById(param.KeyId)
			key.GenerateKey()
			p.Accessibility().UpdateAPIKey(*key)
			if err := i.repos.Project.Save(ctx, p); err != nil {
				return nil, err
			}

			return p, nil
		})
}

func (i *Project) CheckProjectLimits(ctx context.Context, workspaceID id.WorkspaceID, op *usecase.Operator) (*interfaces.ProjectLimitsResult, error) {
	if !op.IsUserOrIntegration() {
		return nil, interfaces.ErrInvalidOperator
	}

	if !op.IsReadableWorkspace(workspaceID) {
		return nil, interfaces.ErrOperationDenied
	}

	if err := doCheckPermission(ctx, i.gateways, rbac.ResourceProject, rbac.ActionRead, workspaceID); err != nil {
		return nil, err
	}

	result := &interfaces.ProjectLimitsResult{
		PublicProjectsAllowed:  true,
		PrivateProjectsAllowed: true,
	}

	if i.gateways == nil || i.gateways.PolicyChecker == nil {
		return result, nil
	}

	type policyResult struct {
		isPublic bool
		allowed  bool
		err      error
	}

	resultCh := make(chan policyResult, 2)

	go func() {
		publicResp, err := i.gateways.PolicyChecker.CheckPolicy(ctx, gateway.PolicyCheckRequest{
			WorkspaceID: workspaceID,
			CheckType:   gateway.PolicyCheckGeneralPublicProjectCreation,
			Value:       1,
		})
		if err != nil {
			resultCh <- policyResult{isPublic: true, err: err}
			return
		}
		resultCh <- policyResult{isPublic: true, allowed: publicResp.Allowed}
	}()

	go func() {
		privateResp, err := i.gateways.PolicyChecker.CheckPolicy(ctx, gateway.PolicyCheckRequest{
			WorkspaceID: workspaceID,
			CheckType:   gateway.PolicyCheckGeneralPrivateProjectCreation,
			Value:       1,
		})
		if err != nil {
			resultCh <- policyResult{isPublic: false, err: err}
			return
		}
		resultCh <- policyResult{isPublic: false, allowed: privateResp.Allowed}
	}()

	for range 2 {
		res := <-resultCh
		if res.err != nil {
			return nil, res.err
		}

		if res.isPublic {
			result.PublicProjectsAllowed = res.allowed
		} else {
			result.PrivateProjectsAllowed = res.allowed
		}
	}

	return result, nil
}

func (i *Project) StarProject(ctx context.Context, wsIdOrAlias id.WorkspaceIDOrAlias, idOrAlias project.IDOrAlias, op *usecase.Operator) (_ *project.Project, err error) {
	userID := op.AcOperator.User
	if userID == nil {
		return nil, interfaces.ErrInvalidOperator
	}

	w, err := i.gateways.Accounts.FindWorkspaceByIDOrAlias(ctx, workspace.IDOrAlias(wsIdOrAlias))
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, rerror.ErrNotFound
	}

	p, err := i.repos.Project.FindByIDOrAlias(ctx, w.ID(), idOrAlias)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, rerror.ErrNotFound
	}

	return Run1(ctx, op, i.repos,
		Usecase().
			WithPermission(i.authz(), rbac.ResourceProject, rbac.ActionRead, p.Workspace()).
			Transaction(),
		func(ctx context.Context) (_ *project.Project, err error) {

			return i.repos.Project.Star(ctx, p.ID(), *userID)
		})
}
