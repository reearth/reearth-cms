import styled from "@emotion/styled";
import type { MenuProps } from "antd";
import { useMemo } from "react";

import { useAuth } from "@reearth-cms/auth";
import Header from "@reearth-cms/components/atoms/Header";
import Icon from "@reearth-cms/components/atoms/Icon";
import Tooltip from "@reearth-cms/components/atoms/Tooltip";
import UserAvatar from "@reearth-cms/components/atoms/UserAvatar";
import type { Project, Workspace } from "@reearth-cms/components/molecules/Workspace/types";
import { WorkspaceUtils } from "@reearth-cms/components/molecules/Workspace/utils";
import { ProjectVisibility } from "@reearth-cms/gql/__generated__/graphql.generated";
import { useT } from "@reearth-cms/i18n";
import { DATA_TEST_ID } from "@reearth-cms/test/utils";
import { Constant } from "@reearth-cms/utils/constant";
import { AntdColor, AntdToken, CustomColor } from "@reearth-cms/utils/style";

import AppLauncher from "./AppLauncher";
import HeaderDropdown from "./Dropdown";

type Props = {
  username: string;
  currentUserId?: string;
  profilePictureUrl?: string;
  personalWorkspace?: Workspace;
  currentWorkspace?: Workspace;
  workspaces?: Workspace[];
  currentProject?: Project;
  hasDashboard: boolean;
  onNavigateToSettings: () => void;
  onWorkspaceNavigation: (id: string) => void;
  onHomeNavigation: () => void;
  logoUrl?: string;
};

const HeaderMolecule: React.FC<Props> = ({
  username,
  currentUserId,
  profilePictureUrl,
  personalWorkspace,
  currentWorkspace,
  workspaces,
  currentProject,
  hasDashboard,
  onNavigateToSettings,
  onWorkspaceNavigation,
  onHomeNavigation,
  logoUrl,
}) => {
  const t = useT();
  const { logout } = useAuth();
  const currentIsPersonal = useMemo(
    () => currentWorkspace?.id === personalWorkspace?.id,
    [currentWorkspace?.id, personalWorkspace?.id],
  );

  const cookiePolicyUrl = window.REEARTH_CONFIG?.cookiePolicyUrl;

  const WorkspacesItems: MenuProps["items"] = useMemo(() => {
    const toLabel = (workspace: Workspace) => {
      const role = WorkspaceUtils.findUserRole(workspace, currentUserId);
      return (
        <>
          <Tooltip title={workspace.name} placement="right">
            <MenuText>{workspace.name}</MenuText>
          </Tooltip>
          {role && <RoleText>{t(role)}</RoleText>}
        </>
      );
    };

    return [
      {
        label: t("Personal Account"),
        key: "personal-account",
        type: "group",
        children: workspaces
          ?.filter(workspace => workspace.id === personalWorkspace?.id)
          ?.map(workspace => ({
            label: toLabel(workspace),
            key: workspace.id,
            icon: (
              <UserAvatar
                profilePictureUrl={profilePictureUrl}
                username={workspace.name}
                size="small"
              />
            ),
            style: { paddingLeft: 0, paddingRight: 0 },
            onClick: () => onWorkspaceNavigation(workspace.id),
          })),
      },
      {
        type: "divider",
      },
      {
        label: t("Workspaces"),
        key: "workspaces",
        type: "group",
        children: workspaces
          ?.filter(workspace => workspace.id !== personalWorkspace?.id)
          ?.map(workspace => ({
            label: toLabel(workspace),
            key: workspace.id,
            icon: <UserAvatar username={workspace.name} size="small" shape="square" />,
            style: { paddingLeft: 0, paddingRight: 0 },
            onClick: () => onWorkspaceNavigation(workspace.id),
          })),
      },
    ];
  }, [
    t,
    workspaces,
    currentUserId,
    profilePictureUrl,
    personalWorkspace?.id,
    onWorkspaceNavigation,
  ]);

  const AccountItems: MenuProps["items"] = useMemo(
    () => [
      // Account settings live in the dashboard.
      ...(hasDashboard
        ? [
            {
              label: t("Account Settings"),
              key: "account-settings",
              icon: <Icon icon="user" />,
              onClick: onNavigateToSettings,
            },
          ]
        : []),
      {
        label: t("Share feedback"),
        key: "share-feedback",
        "data-testid": DATA_TEST_ID.Header__AccountMenu__ShareFeedback,
        icon: <Icon icon="feedback" />,
        extra: <Icon icon="arrowUpRight" />,
        onClick: () => window.open(Constant.FEEDBACK_URL, "_blank", "noopener,noreferrer"),
      },
      {
        label: t("Cookie Policy"),
        key: "cookie-policy",
        "data-testid": DATA_TEST_ID.Header__AccountMenu__CookiePolicy,
        icon: <Icon icon="fileText" />,
        extra: <Icon icon="arrowUpRight" />,
        disabled: !cookiePolicyUrl,
        onClick: () => {
          if (cookiePolicyUrl) window.open(cookiePolicyUrl, "_blank", "noopener,noreferrer");
        },
      },
      {
        label: t("Logout"),
        key: "logout",
        icon: <Icon icon="logout" />,
        onClick: logout,
      },
    ],
    [t, hasDashboard, cookiePolicyUrl, onNavigateToSettings, logout],
  );

  return (
    <MainHeader>
      {logoUrl ? (
        <LogoIcon src={logoUrl} onClick={onHomeNavigation} />
      ) : (
        <Logo src="/logo.svg" onClick={onHomeNavigation} />
      )}
      <AppLauncher onHomeNavigation={onHomeNavigation} />
      <WorkspaceDropdown
        name={currentWorkspace?.name}
        profilePictureUrl={profilePictureUrl}
        items={WorkspacesItems}
        personal={currentIsPersonal}
        showName={true}
        showArrow={true}
      />
      <CurrentProject>
        {currentProject?.name && (
          <>
            <Break>/</Break>
            <ProjectText>{currentProject.name}</ProjectText>
            {currentProject.accessibility?.visibility === ProjectVisibility.Private && (
              <StyledIcon icon="lock" />
            )}
          </>
        )}
      </CurrentProject>
      <AccountDropdown
        name={username}
        profilePictureUrl={profilePictureUrl}
        items={AccountItems}
        personal={true}
        showName={false}
        showArrow={false}
      />
    </MainHeader>
  );
};

const MainHeader = styled(Header)`
  display: flex;
  align-items: center;
  height: 48px;
  line-height: 41px;
  padding: 0;
  background-color: ${CustomColor.HEADER_BG};
  z-index: 20;

  .ant-space-item {
    color: ${CustomColor.HEADER_TEXT};
  }
`;

const Logo = styled.img`
  display: inline-block;
  color: ${CustomColor.LOGO_COLOR};
  font-weight: ${AntdToken.FONT_WEIGHT.MEDIUM};
  font-size: ${AntdToken.FONT.SIZE}px;
  line-height: 48px;
  cursor: pointer;
  margin: 0 ${AntdToken.SPACING.LG}px;
`;

const LogoIcon = styled.img`
  width: 100px;
  margin: 0 40px 0 ${AntdToken.SPACING.MD}px;
  cursor: pointer;
`;

const StyledIcon = styled(Icon)`
  margin-left: ${AntdToken.SPACING.XXS}px;
  color: ${CustomColor.HEADER_TEXT};
`;

const WorkspaceDropdown = styled(HeaderDropdown)`
  margin-left: ${AntdToken.SPACING.MD}px;
  padding-left: ${AntdToken.SPACING.MD}px;
`;

const AccountDropdown = styled(HeaderDropdown)`
  padding-right: ${AntdToken.SPACING.MD}px;
`;

const ProjectText = styled.p`
  margin: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: ${AntdToken.FONT_WEIGHT.BOLD};
`;

const Break = styled.p`
  margin: 0 10px 0 10px;
`;

const CurrentProject = styled.div`
  height: 100%;
  margin: 0;
  display: flex;
  align-items: center;
  color: ${CustomColor.HEADER_TEXT};
  flex: 1;
  min-width: 0;
`;

const RoleText = styled.p`
  margin: 0;
  font-size: ${AntdToken.FONT.SIZE_SM}px;
  line-height: 16px;
  color: ${AntdColor.NEUTRAL.TEXT_TERTIARY};
`;

const MenuText = styled.p`
  margin: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  width: 140px;
`;

export default HeaderMolecule;
