import styled from "@emotion/styled";
import type { MenuProps } from "antd";
import { useMemo } from "react";

import { useAuth } from "@reearth-cms/auth";
import Header from "@reearth-cms/components/atoms/Header";
import Icon from "@reearth-cms/components/atoms/Icon";
import Tooltip from "@reearth-cms/components/atoms/Tooltip";
import UserAvatar from "@reearth-cms/components/atoms/UserAvatar";
import type { Project, Workspace } from "@reearth-cms/components/molecules/Workspace/types";
import { ProjectVisibility } from "@reearth-cms/gql/__generated__/graphql.generated";
import { useT } from "@reearth-cms/i18n";
import { parseConfigBoolean } from "@reearth-cms/utils/format";
import { AntdColor, AntdToken, CustomColor } from "@reearth-cms/utils/style";

import AppLauncher from "./AppLauncher";
import HeaderDropdown from "./Dropdown";

type Props = {
  username: string;
  email: string;
  profilePictureUrl?: string;
  personalWorkspace?: Workspace;
  currentWorkspace?: Workspace;
  workspaces?: Workspace[];
  currentProject?: Project;
  onWorkspaceModalOpen: () => void;
  onNavigateToSettings: () => void;
  onWorkspaceSettingsNavigate: () => void;
  onMembersNavigate: () => void;
  onWorkspaceNavigation: (id: string) => void;
  onHomeNavigation: () => void;
  logoUrl?: string;
};

const HeaderMolecule: React.FC<Props> = ({
  username,
  email,
  profilePictureUrl,
  personalWorkspace,
  currentWorkspace,
  workspaces,
  currentProject,
  onWorkspaceModalOpen,
  onNavigateToSettings,
  onWorkspaceSettingsNavigate,
  onMembersNavigate,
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

  const disableWorkspaceUi = parseConfigBoolean(window.REEARTH_CONFIG?.disableWorkspaceUi);
  const dashboardBaseUrl = window.REEARTH_CONFIG?.dashboardBaseUrl;

  const WorkspaceSwitchItems: MenuProps["items"] = useMemo(() => {
    const toItem = (workspace: Workspace, isPersonal: boolean) => ({
      label: (
        <Tooltip title={workspace.name} placement="right">
          <MenuText>{workspace.name}</MenuText>
        </Tooltip>
      ),
      key: workspace.id,
      icon: isPersonal ? (
        <UserAvatar profilePictureUrl={profilePictureUrl} username={workspace.name} size="small" />
      ) : (
        <UserAvatar username={workspace.name} size="small" shape="square" />
      ),
      extra: workspace.id === currentWorkspace?.id ? <CheckIcon icon="check" /> : undefined,
      onClick: () => onWorkspaceNavigation(workspace.id),
    });

    const res: MenuProps["items"] = [
      {
        label: t("Personal Account"),
        key: "personal-account",
        type: "group",
        children: workspaces
          ?.filter(workspace => workspace.id === personalWorkspace?.id)
          .map(workspace => toItem(workspace, true)),
      },
      {
        label: t("Team Workspace"),
        key: "team-workspaces",
        type: "group",
        children: workspaces
          ?.filter(workspace => workspace.id !== personalWorkspace?.id)
          .map(workspace => toItem(workspace, false)),
      },
    ];
    if (!disableWorkspaceUi) {
      res.push({
        label: t("New workspace"),
        key: "new-workspace",
        icon: <Icon icon="plus" />,
        className: "workspaceSwitchPopup__newWorkspace",
        style: { color: AntdColor.BLUE.BLUE_6 },
        onClick: onWorkspaceModalOpen,
      });
    }
    return res;
  }, [
    t,
    workspaces,
    profilePictureUrl,
    disableWorkspaceUi,
    personalWorkspace?.id,
    currentWorkspace?.id,
    onWorkspaceNavigation,
    onWorkspaceModalOpen,
  ]);

  const WorkspacesItems: MenuProps["items"] = useMemo(() => {
    const externalIcon = dashboardBaseUrl ? <Icon icon="arrowUpRight" /> : undefined;
    const res: MenuProps["items"] = [
      {
        label: t("Workspace"),
        key: "workspace",
        type: "group",
        children: [
          {
            label: (
              <Tooltip title={currentWorkspace?.name} placement="right">
                <MenuText>{currentWorkspace?.name}</MenuText>
              </Tooltip>
            ),
            key: "current-workspace",
            popupClassName: "workspaceSwitchPopup",
            icon: currentIsPersonal ? (
              <UserAvatar
                profilePictureUrl={profilePictureUrl}
                username={currentWorkspace?.name ?? ""}
                size="small"
              />
            ) : (
              <UserAvatar username={currentWorkspace?.name ?? ""} size="small" shape="square" />
            ),
            children: WorkspaceSwitchItems,
          },
        ],
      },
    ];
    // personal workspaces only have workspace settings on the Dashboard
    const showWorkspaceSettings = !currentIsPersonal || !!dashboardBaseUrl;
    if (showWorkspaceSettings) {
      res.push({ type: "divider" });
      res.push({
        label: t("Workspace Settings"),
        key: "workspace-settings",
        extra: externalIcon,
        onClick: onWorkspaceSettingsNavigate,
      });
    }
    if (!currentIsPersonal) {
      res.push({
        label: t("Members"),
        key: "members",
        extra: externalIcon,
        onClick: onMembersNavigate,
      });
    }
    return res;
  }, [
    t,
    dashboardBaseUrl,
    currentWorkspace?.name,
    currentIsPersonal,
    profilePictureUrl,
    WorkspaceSwitchItems,
    onWorkspaceSettingsNavigate,
    onMembersNavigate,
  ]);

  const AccountItems: MenuProps["items"] = useMemo(
    () => [
      {
        type: "group",
        key: "account-info",
        label: (
          <AccountInfo>
            <AccountName>{username}</AccountName>
            <AccountEmail>{email}</AccountEmail>
          </AccountInfo>
        ),
      },
      {
        type: "divider",
      },
      {
        label: t("Account Settings"),
        key: "account-settings",
        icon: <Icon icon="user" />,
        onClick: onNavigateToSettings,
      },
      {
        label: t("Logout"),
        key: "logout",
        icon: <Icon icon="logout" />,
        danger: true,
        onClick: logout,
      },
    ],
    [t, username, email, onNavigateToSettings, logout],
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

const CheckIcon = styled(Icon)`
  color: ${AntdColor.BLUE.BLUE_6};
`;

const MenuText = styled.p`
  margin: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 140px;
`;

const AccountInfo = styled.div`
  display: flex;
  flex-direction: column;
`;

const AccountName = styled.span`
  color: ${AntdColor.NEUTRAL.TEXT};
  font-size: ${AntdToken.FONT.SIZE}px;
  overflow-wrap: anywhere;
`;

const AccountEmail = styled.span`
  color: ${AntdColor.NEUTRAL.TEXT_TERTIARY};
  font-size: ${AntdToken.FONT.SIZE_SM}px;
  overflow-wrap: anywhere;
`;

export default HeaderMolecule;
