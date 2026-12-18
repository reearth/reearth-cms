import styled from "@emotion/styled";
import type { MenuProps } from "antd";
import { useMemo } from "react";

import { useAuth } from "@reearth-cms/auth";
import Dropdown from "@reearth-cms/components/atoms/Dropdown";
import Header from "@reearth-cms/components/atoms/Header";
import Icon from "@reearth-cms/components/atoms/Icon";
import Tooltip from "@reearth-cms/components/atoms/Tooltip";
import UserAvatar from "@reearth-cms/components/atoms/UserAvatar";
import type { Project, Workspace } from "@reearth-cms/components/molecules/Workspace/types";
import { ProjectVisibility } from "@reearth-cms/gql/__generated__/graphql.generated";
import { isJapanese, useLang, useT } from "@reearth-cms/i18n";
import { DATA_TEST_ID } from "@reearth-cms/test/utils";
import { Constant } from "@reearth-cms/utils/constant";
import { parseConfigBoolean } from "@reearth-cms/utils/format";
import { AntdColor, AntdToken, CustomColor } from "@reearth-cms/utils/style";

import AppLauncher from "./AppLauncher";
import HeaderDropdown, { StyledDropdownMenu } from "./Dropdown";
import HeaderIconButton from "./HeaderIconButton";

type Props = {
  username: string;
  email: string;
  profilePictureUrl?: string;
  personalWorkspace?: Workspace;
  currentWorkspace?: Workspace;
  workspaces?: Workspace[];
  currentProject?: Project;
  projects?: Project[];
  hasProjectCreateRight?: boolean;
  onProjectNavigation: (id: string) => void;
  onProjectModalOpen: () => void;
  onWorkspaceModalOpen: () => void;
  onNavigateToSettings: () => void;
  onWorkspaceSettingsNavigate: () => void;
  onMembersNavigate: () => void;
  onIntegrationsNavigate: () => void;
  onMyIntegrationsNavigate: () => void;
  onGeneralSettingsNavigate: () => void;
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
  projects,
  hasProjectCreateRight,
  onProjectNavigation,
  onProjectModalOpen,
  onWorkspaceModalOpen,
  onNavigateToSettings,
  onWorkspaceSettingsNavigate,
  onMembersNavigate,
  onIntegrationsNavigate,
  onMyIntegrationsNavigate,
  onGeneralSettingsNavigate,
  onWorkspaceNavigation,
  onHomeNavigation,
  logoUrl,
}) => {
  const t = useT();
  const lang = useLang();
  const { logout } = useAuth();
  const currentIsPersonal = useMemo(
    () => currentWorkspace?.id === personalWorkspace?.id,
    [currentWorkspace?.id, personalWorkspace?.id],
  );

  const disableWorkspaceUi = parseConfigBoolean(window.REEARTH_CONFIG?.disableWorkspaceUi);
  const dashboardBaseUrl = window.REEARTH_CONFIG?.dashboardBaseUrl;
  const cookiePolicyUrl = window.REEARTH_CONFIG?.cookiePolicyUrl;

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
        "data-testid": DATA_TEST_ID.Header__WorkspaceMenu__NewWorkspace,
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
            "data-testid": DATA_TEST_ID.Header__WorkspaceMenu__CurrentWorkspace,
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
    res.push({ type: "divider" });
    res.push({
      label: t("Workspace Settings"),
      key: "workspace-settings",
      "data-testid": DATA_TEST_ID.Header__WorkspaceMenu__WorkspaceSettings,
      extra: externalIcon,
      onClick: onWorkspaceSettingsNavigate,
    });
    if (!currentIsPersonal) {
      res.push({
        label: t("Members"),
        key: "members",
        "data-testid": DATA_TEST_ID.Header__WorkspaceMenu__Members,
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

  const DocumentationItems: MenuProps["items"] = useMemo(() => {
    const locale = isJapanese(lang) ? "ja" : "en";
    const links = [
      {
        label: t("CMS User Guide"),
        key: "cms-user-guide",
        url: Constant.DOCUMENTATION.CMS_USER_GUIDE[locale],
      },
      {
        label: t("Developer Docs"),
        key: "developer-docs",
        url: Constant.DOCUMENTATION.DEVELOPER_DOCS[locale],
      },
    ];
    return [
      {
        label: t("Documentation"),
        key: "documentation",
        type: "group",
        children: links
          .filter(link => link.url)
          .map(link => ({
            label: link.label,
            key: link.key,
            extra: <Icon icon="arrowUpRight" />,
            onClick: () => window.open(link.url, "_blank", "noopener,noreferrer"),
          })),
      },
    ];
  }, [t, lang]);

  const IntegrationItems: MenuProps["items"] = useMemo(
    () => [
      {
        label: t("Integration"),
        key: "integration",
        type: "group",
        children: [
          {
            label: t("Integrations"),
            key: "integrations",
            "data-testid": DATA_TEST_ID.Header__IntegrationMenu__Integrations,
            onClick: onIntegrationsNavigate,
          },
          {
            label: t("My Integrations"),
            key: "my-integrations",
            "data-testid": DATA_TEST_ID.Header__IntegrationMenu__MyIntegrations,
            onClick: onMyIntegrationsNavigate,
          },
        ],
      },
    ],
    [t, onIntegrationsNavigate, onMyIntegrationsNavigate],
  );

  const ProjectItems: MenuProps["items"] = useMemo(() => {
    const res: MenuProps["items"] = [
      {
        label: t("Project"),
        key: "projects",
        type: "group",
        children: projects?.map(project => ({
          label: (
            <ProjectMenuLabel>
              <Tooltip title={project.name} placement="right">
                <MenuText>{project.name}</MenuText>
              </Tooltip>
              {project.accessibility?.visibility === ProjectVisibility.Private && (
                <Icon icon="lock" />
              )}
            </ProjectMenuLabel>
          ),
          key: project.id,
          onClick: () => onProjectNavigation(project.id),
        })),
      },
    ];
    if (hasProjectCreateRight) {
      res.push(
        { type: "divider" },
        {
          label: t("New Project"),
          key: "new-project",
          icon: <Icon icon="plus" />,
          style: { color: AntdColor.BLUE.BLUE_6 },
          onClick: onProjectModalOpen,
        },
      );
    }
    return res;
  }, [t, projects, hasProjectCreateRight, onProjectNavigation, onProjectModalOpen]);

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
        "data-testid": DATA_TEST_ID.Header__AccountMenu__AccountSettings,
        icon: <Icon icon="user" />,
        onClick: onNavigateToSettings,
      },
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
        "data-testid": DATA_TEST_ID.Header__AccountMenu__Logout,
        icon: <Icon icon="logout" />,
        danger: true,
        onClick: logout,
      },
    ],
    [t, username, email, cookiePolicyUrl, onNavigateToSettings, logout],
  );

  return (
    <MainHeader>
      {logoUrl ? (
        <LogoIcon
          src={logoUrl}
          onClick={onHomeNavigation}
          data-testid={DATA_TEST_ID.Header__Logo}
        />
      ) : (
        <Logo src="/logo.svg" onClick={onHomeNavigation} data-testid={DATA_TEST_ID.Header__Logo} />
      )}
      <AppLauncher onHomeNavigation={onHomeNavigation} />
      <WorkspaceDropdown
        name={currentWorkspace?.name}
        profilePictureUrl={profilePictureUrl}
        items={WorkspacesItems}
        personal={currentIsPersonal}
        showName={true}
        showArrow={true}
        testId={DATA_TEST_ID.Header__WorkspaceTrigger}
      />
      <CurrentProject>
        {currentProject?.name && (
          <>
            <Break>/</Break>
            <Dropdown
              menu={{ items: ProjectItems }}
              trigger={["click"]}
              popupRender={menu => <StyledDropdownMenu>{menu}</StyledDropdownMenu>}>
              <ProjectTrigger type="button" onClick={e => e.preventDefault()}>
                <ProjectText>{currentProject.name}</ProjectText>
                {currentProject.accessibility?.visibility === ProjectVisibility.Private && (
                  <StyledIcon icon="lock" />
                )}
                <StyledIcon icon="caretDown" />
              </ProjectTrigger>
            </Dropdown>
          </>
        )}
      </CurrentProject>
      <HeaderActions>
        <HeaderIconButton
          icon="read"
          title={t("Documentation")}
          items={DocumentationItems}
          testId={DATA_TEST_ID.Header__DocumentationButton}
        />
        <HeaderIconButton
          icon="api"
          title={t("Integration")}
          items={IntegrationItems}
          testId={DATA_TEST_ID.Header__IntegrationButton}
        />
        <HeaderIconButton
          icon="settings"
          title={t("Settings")}
          onClick={onGeneralSettingsNavigate}
          testId={DATA_TEST_ID.Header__SettingsButton}
        />
      </HeaderActions>
      <AccountDropdown
        name={username}
        profilePictureUrl={profilePictureUrl}
        items={AccountItems}
        personal={true}
        showName={false}
        showArrow={false}
        testId={DATA_TEST_ID.Header__AccountTrigger}
        ariaLabel={t("Current user")}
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

// 14px + StyledDropdown's 10px padding-left = Figma's 24px gap between the app launcher and the avatar
const WorkspaceDropdown = styled(HeaderDropdown)`
  margin-left: 14px;
`;

// with the buttons' own 4px padding, this leaves Figma's 12px between icons
const HeaderActions = styled.div`
  display: flex;
  align-items: center;
  gap: ${AntdToken.SPACING.XXS}px;
`;

const AccountDropdown = styled(HeaderDropdown)`
  padding-right: ${AntdToken.SPACING.MD}px;
`;

const ProjectText = styled.span`
  margin: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: ${AntdToken.FONT_WEIGHT.BOLD};
`;

const ProjectTrigger = styled.button`
  display: flex;
  align-items: center;
  min-width: 0;
  padding: 0;
  border: none;
  background: none;
  font: inherit;
  cursor: pointer;

  &,
  &:hover {
    color: ${CustomColor.HEADER_TEXT};
  }
`;

const ProjectMenuLabel = styled.span`
  display: flex;
  align-items: center;
  gap: ${AntdToken.SPACING.XXS}px;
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
