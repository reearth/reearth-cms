import { useMutation, useQuery } from "@apollo/client/react";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useParams, useLocation, useNavigate } from "react-router-dom";

import type { MenuInfo } from "@reearth-cms/components/atoms/Menu";
import Notification from "@reearth-cms/components/atoms/Notification";
import type { FormValues as ProjectFormValues } from "@reearth-cms/components/molecules/Common/ProjectCreationModal";
import type { Project, UserMember } from "@reearth-cms/components/molecules/Workspace/types";
import { fromGraphQLProject } from "@reearth-cms/components/organisms/DataConverters/project";
import {
  fromGraphQLMember,
  fromGraphQLWorkspace,
} from "@reearth-cms/components/organisms/DataConverters/setting";
import { useProjectCreate } from "@reearth-cms/components/organisms/Project/hooks/useProjectCreate";
import type {
  WorkspaceMember,
  Workspace as GQLWorkspace,
  Project as GQLProject,
} from "@reearth-cms/gql/__generated__/graphql.generated";
import {
  GetProjectDocument,
  GetProjectsDocument,
} from "@reearth-cms/gql/__generated__/project.generated";
import { GetMeDocument } from "@reearth-cms/gql/__generated__/user.generated";
import { CreateWorkspaceDocument } from "@reearth-cms/gql/__generated__/workspace.generated";
import { useT } from "@reearth-cms/i18n";
import {
  useWorkspace,
  useProject,
  useUserId,
  useWorkspaceId,
  useUserRights,
  useCollapsedMainMenu,
} from "@reearth-cms/state";
import { joinPaths, splitPathname } from "@reearth-cms/utils/path";

import { userRightsGet } from "./utils";

// same window as Visualizer's navbar (MAX_PROJECTS_PAGINATION); the full list stays on the
// workspace home page
const PROJECT_SWITCHER_PAGE_SIZE = 100;

export default () => {
  const t = useT();
  const { projectId, workspaceId } = useParams();
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const logoUrl = window.REEARTH_CONFIG?.logoUrl;
  const dashboardBaseUrl = window.REEARTH_CONFIG?.dashboardBaseUrl;

  const [currentUserId, setCurrentUserId] = useUserId();
  const [currentWorkspace, setCurrentWorkspace] = useWorkspace();
  const [, setCurrentWorkspaceId] = useWorkspaceId();
  const [currentProject, setCurrentProject] = useProject();
  const [userRights, setUserRights] = useUserRights();
  const [workspaceModalShown, setWorkspaceModalShown] = useState(false);
  const [collapsedMainMenu, setCollapsedMainMenu] = useCollapsedMainMenu();

  const { data, refetch } = useQuery(GetMeDocument);

  const [, secondaryRoute, subRoute] = useMemo(() => splitPathname(pathname), [pathname]);

  const username = useMemo(() => data?.me?.name || "", [data?.me?.name]);
  const email = useMemo(() => data?.me?.email || "", [data?.me?.email]);

  const profilePictureUrl = useMemo(
    () => data?.me?.profilePictureUrl ?? undefined,
    [data?.me?.profilePictureUrl],
  );

  setCurrentUserId(data?.me?.id);

  const handleCollapse = useCallback(
    (collapse: boolean) => {
      setCollapsedMainMenu(collapse);
    },
    [setCollapsedMainMenu],
  );

  const workspaces = data?.me?.workspaces?.map(workspace =>
    fromGraphQLWorkspace(workspace as GQLWorkspace),
  );
  const workspace = workspaces?.find(workspace => workspace.id === workspaceId);
  const personalWorkspace = useMemo(() => {
    const foundWorkspace = workspaces?.find(
      workspace => workspace.id === data?.me?.myWorkspace?.id,
    );
    return foundWorkspace
      ? {
          id: foundWorkspace.id,
          name: foundWorkspace.name,
          alias: foundWorkspace.alias,
          personal: true,
          members: foundWorkspace.members?.map(member =>
            fromGraphQLMember(member as WorkspaceMember),
          ),
        }
      : undefined;
  }, [data?.me?.myWorkspace?.id, workspaces]);
  const personal = workspaceId === data?.me?.myWorkspace?.id;

  useEffect(() => {
    if (currentWorkspace || workspaceId || !data) return;
    setCurrentWorkspace(personalWorkspace ?? undefined);
    setCurrentWorkspaceId(personalWorkspace?.id);
    navigate(`/workspace/${data.me?.myWorkspace?.id}`);
  }, [
    data,
    navigate,
    setCurrentWorkspace,
    setCurrentWorkspaceId,
    currentWorkspace,
    workspaceId,
    personalWorkspace,
  ]);

  useEffect(() => {
    if (workspace?.id && workspace.id !== currentWorkspace?.id) {
      // GetMe doesn't select `personal`, so the spread would leave it undefined
      setCurrentWorkspace({ ...workspace, personal });
      setCurrentWorkspaceId(workspace.id);
    }
  }, [currentWorkspace, workspace, personal, setCurrentWorkspace, setCurrentWorkspaceId]);

  useEffect(() => {
    const userInfo = currentWorkspace?.members?.find(
      member => "userId" in member && member.userId === data?.me?.id,
    );
    if (userInfo) {
      setUserRights(userRightsGet((userInfo as UserMember).role));
    }
  }, [currentUserId, currentWorkspace, data?.me?.id, setUserRights]);

  const [createWorkspaceMutation] = useMutation(CreateWorkspaceDocument);
  const handleWorkspaceCreate = useCallback(
    async (data: { name: string }) => {
      const results = await createWorkspaceMutation({
        variables: { name: data.name },
      });
      if (results.data?.createWorkspace) {
        Notification.success({ message: t("Successfully created workspace!") });
        setCurrentWorkspace(
          fromGraphQLWorkspace(results.data.createWorkspace.workspace as GQLWorkspace),
        );
        navigate(`/workspace/${results.data.createWorkspace.workspace.id}`);
      }
      refetch();
    },
    [createWorkspaceMutation, setCurrentWorkspace, refetch, navigate, t],
  );

  const handleWorkspaceModalClose = useCallback(() => {
    setWorkspaceModalShown(false);
  }, []);

  const handleWorkspaceModalOpen = useCallback(() => setWorkspaceModalShown(true), []);

  const handleNavigateToSettings = useCallback(() => {
    if (dashboardBaseUrl) {
      window.open(joinPaths(dashboardBaseUrl, "settings/profile"), "_blank", "noopener,noreferrer");
    } else {
      navigate(`/workspace/${personalWorkspace?.id}/account`);
    }
  }, [dashboardBaseUrl, navigate, personalWorkspace?.id]);

  const { data: projectData } = useQuery(GetProjectDocument, {
    variables: { projectId: projectId ?? "" },
    skip: !projectId,
  });

  useEffect(() => {
    if (projectId) {
      const project = projectData?.node?.__typename === "Project" ? projectData.node : undefined;
      if (project) {
        setCurrentProject(fromGraphQLProject(project as GQLProject));
      }
    } else {
      setCurrentProject(undefined);
    }
  }, [projectId, projectData?.node, setCurrentProject]);

  const handleProjectMenuNavigate = useCallback(
    (info: MenuInfo) => {
      if (info.key === "projects") {
        navigate(`/workspace/${workspaceId}`);
      } else if (info.key === "models") {
        navigate(`/workspace/${workspaceId}/project/${projectId}`);
      } else {
        navigate(`/workspace/${workspaceId}/project/${projectId}/${info.key}`);
      }
    },
    [navigate, workspaceId, projectId],
  );

  const handleWorkspaceSettingsNavigate = useCallback(() => {
    if (dashboardBaseUrl) {
      window.open(
        joinPaths(dashboardBaseUrl, currentWorkspace?.alias ?? "", "settings/general"),
        "_blank",
        "noopener,noreferrer",
      );
    } else {
      navigate(`/workspace/${workspaceId}/workspaceSettings`);
    }
  }, [currentWorkspace?.alias, dashboardBaseUrl, navigate, workspaceId]);

  const handleMembersNavigate = useCallback(() => {
    if (dashboardBaseUrl) {
      window.open(
        joinPaths(dashboardBaseUrl, currentWorkspace?.alias ?? "", "members"),
        "_blank",
        "noopener,noreferrer",
      );
    } else {
      navigate(`/workspace/${workspaceId}/members`);
    }
  }, [currentWorkspace?.alias, dashboardBaseUrl, navigate, workspaceId]);

  const handleIntegrationsNavigate = useCallback(() => {
    navigate(`/workspace/${workspaceId}/integrations`);
  }, [navigate, workspaceId]);

  const handleMyIntegrationsNavigate = useCallback(() => {
    navigate(`/workspace/${workspaceId}/myIntegrations`);
  }, [navigate, workspaceId]);

  const handleGeneralSettingsNavigate = useCallback(() => {
    navigate(`/workspace/${workspaceId}/settings`);
  }, [navigate, workspaceId]);

  const { data: projectsData } = useQuery(GetProjectsDocument, {
    variables: {
      workspaceId: workspaceId ?? "",
      sort: { key: "updatedat", reverted: true },
      pagination: { first: PROJECT_SWITCHER_PAGE_SIZE },
    },
    skip: !workspaceId || !projectId,
  });

  const projects = useMemo<Project[]>(
    () =>
      projectsData?.projects.nodes
        .map(project => (project ? fromGraphQLProject(project as GQLProject) : undefined))
        .filter(project => !!project) ?? [],
    [projectsData?.projects.nodes],
  );

  const hasProjectCreateRight = useMemo<boolean>(
    () => !!userRights?.project.create,
    [userRights?.project.create],
  );

  const handleProjectNavigation = useCallback<(id: string) => void>(
    id => {
      navigate(`/workspace/${workspaceId}/project/${id}`);
    },
    [navigate, workspaceId],
  );

  const [projectModalShown, setProjectModalShown] = useState<boolean>(false);
  const handleProjectModalOpen = useCallback(() => setProjectModalShown(true), []);
  const handleProjectModalClose = useCallback(() => setProjectModalShown(false), []);

  const {
    privateProjectsAllowed,
    handleProjectCreate: createProject,
    handleProjectAliasCheck,
  } = useProjectCreate(workspaceId);

  const handleProjectCreate = useCallback<(data: ProjectFormValues) => Promise<void>>(
    async data => {
      const id = await createProject(data);
      handleProjectNavigation(id);
    },
    [createProject, handleProjectNavigation],
  );

  const handleWorkspaceNavigation = useCallback(
    (id: string) => {
      navigate(`/workspace/${id}`);
    },
    [navigate],
  );

  const handleHomeNavigation = useCallback(() => {
    navigate(`/workspace/${currentWorkspace?.id}`);
  }, [currentWorkspace?.id, navigate]);

  return {
    projects,
    hasProjectCreateRight,
    projectModalShown,
    privateProjectsAllowed,
    handleProjectNavigation,
    handleProjectModalOpen,
    handleProjectModalClose,
    handleProjectCreate,
    handleProjectAliasCheck,
    username,
    email,
    profilePictureUrl,
    personalWorkspace,
    workspaces,
    currentWorkspace,
    workspaceModalShown,
    currentProject,
    selectedKey: subRoute,
    secondaryRoute,
    collapsedMainMenu,
    handleCollapse,
    handleProjectMenuNavigate,
    handleWorkspaceModalClose,
    handleWorkspaceModalOpen,
    handleWorkspaceCreate,
    handleNavigateToSettings,
    handleWorkspaceSettingsNavigate,
    handleMembersNavigate,
    handleIntegrationsNavigate,
    handleMyIntegrationsNavigate,
    handleGeneralSettingsNavigate,
    handleWorkspaceNavigation,
    handleHomeNavigation,
    logoUrl,
  };
};
