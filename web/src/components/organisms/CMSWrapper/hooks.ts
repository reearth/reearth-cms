import { useQuery } from "@apollo/client/react";
import { useCallback, useEffect, useMemo } from "react";
import { useParams, useLocation, useNavigate } from "react-router-dom";

import type { MenuInfo } from "@reearth-cms/components/atoms/Menu";
import type { UserMember } from "@reearth-cms/components/molecules/Workspace/types";
import { fromGraphQLProject } from "@reearth-cms/components/organisms/DataConverters/project";
import {
  fromGraphQLMember,
  fromGraphQLWorkspace,
} from "@reearth-cms/components/organisms/DataConverters/setting";
import type {
  WorkspaceMember,
  Workspace as GQLWorkspace,
  Project as GQLProject,
} from "@reearth-cms/gql/__generated__/graphql.generated";
import { GetProjectDocument } from "@reearth-cms/gql/__generated__/project.generated";
import { GetMeDocument } from "@reearth-cms/gql/__generated__/user.generated";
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

export default () => {
  const { projectId, workspaceId } = useParams();
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const logoUrl = window.REEARTH_CONFIG?.logoUrl;
  const dashboardBaseUrl = window.REEARTH_CONFIG?.dashboardBaseUrl;

  const [currentUserId, setCurrentUserId] = useUserId();
  const [currentWorkspace, setCurrentWorkspace] = useWorkspace();
  const [, setCurrentWorkspaceId] = useWorkspaceId();
  const [currentProject, setCurrentProject] = useProject();
  const [, setUserRights] = useUserRights();
  const [collapsedMainMenu, setCollapsedMainMenu] = useCollapsedMainMenu();

  const { data } = useQuery(GetMeDocument);

  const [, secondaryRoute, subRoute] = useMemo(() => splitPathname(pathname), [pathname]);

  const username = useMemo(() => data?.me?.name || "", [data?.me?.name]);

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
      setCurrentWorkspace({
        personal,
        ...workspace,
      });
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

  // Account and workspace management lives in the dashboard: without one, CMS
  // has no such pages.
  const openInDashboard = useCallback(
    (...paths: string[]) => {
      if (!dashboardBaseUrl) return;
      window.open(joinPaths(dashboardBaseUrl, ...paths), "_blank", "noopener,noreferrer");
    },
    [dashboardBaseUrl],
  );

  const handleNavigateToSettings = useCallback(
    () => openInDashboard("settings/profile"),
    [openInDashboard],
  );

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
      if (info.key === "home") {
        navigate(`/workspace/${workspaceId}`);
      } else if (info.key === "models") {
        navigate(`/workspace/${workspaceId}/project/${projectId}`);
      } else {
        navigate(`/workspace/${workspaceId}/project/${projectId}/${info.key}`);
      }
    },
    [navigate, workspaceId, projectId],
  );

  const handleWorkspaceMenuNavigate = useCallback(
    (info: MenuInfo) => {
      if (info.key === "home") {
        navigate(`/workspace/${workspaceId}`);
      } else if (info.key === "members") {
        openInDashboard(currentWorkspace?.alias ?? "", "members");
      } else if (info.key === "workspaceSettings") {
        openInDashboard(currentWorkspace?.alias ?? "", "settings/general");
      } else if (info.key === "account") {
        openInDashboard("settings/profile");
      } else {
        navigate(`/workspace/${workspaceId}/${info.key}`);
      }
    },
    [currentWorkspace?.alias, navigate, openInDashboard, workspaceId],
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
    username,
    currentUserId,
    profilePictureUrl,
    personalWorkspace,
    workspaces,
    currentWorkspace,
    currentProject,
    selectedKey: subRoute,
    secondaryRoute,
    collapsedMainMenu,
    handleCollapse,
    handleProjectMenuNavigate,
    handleWorkspaceMenuNavigate,
    handleNavigateToSettings,
    handleWorkspaceNavigation,
    handleHomeNavigation,
    logoUrl,
    hasDashboard: !!dashboardBaseUrl,
  };
};
