import { Outlet } from "react-router-dom";

import CMSWrapperMolecule from "@reearth-cms/components/molecules/CMSWrapper";
import MoleculeHeader from "@reearth-cms/components/molecules/Common/Header";
import ProjectMenu from "@reearth-cms/components/molecules/Common/ProjectMenu";
import WorkspaceMenu from "@reearth-cms/components/molecules/Common/WorkspaceMenu";
import useUploaderHooks from "@reearth-cms/components/molecules/Uploader/hooks";

import useHooks from "./hooks";

const CMSWrapper: React.FC = () => {
  const {
    username,
    currentUserId,
    profilePictureUrl,
    personalWorkspace,
    workspaces,
    currentWorkspace,
    currentProject,
    selectedKey,
    secondaryRoute,
    collapsedMainMenu,
    handleCollapse,
    handleProjectMenuNavigate,
    handleWorkspaceMenuNavigate,
    handleNavigateToSettings,
    handleWorkspaceNavigation,
    handleHomeNavigation,
    logoUrl,
    hasDashboard,
  } = useHooks();
  const { isShowUploader, shouldPreventReload, uploaderState } = useUploaderHooks();

  return (
    <CMSWrapperMolecule
      collapsedMainMenu={collapsedMainMenu}
      shouldPreventReload={shouldPreventReload}
      isShowUploader={isShowUploader}
      uploaderState={uploaderState}
      onCollapse={handleCollapse}
      headerComponent={
        <MoleculeHeader
          hasDashboard={hasDashboard}
          onNavigateToSettings={handleNavigateToSettings}
          onWorkspaceNavigation={handleWorkspaceNavigation}
          onHomeNavigation={handleHomeNavigation}
          personalWorkspace={personalWorkspace}
          workspaces={workspaces}
          currentWorkspace={currentWorkspace}
          currentProject={currentProject}
          username={username}
          currentUserId={currentUserId}
          profilePictureUrl={profilePictureUrl}
          logoUrl={logoUrl}
        />
      }
      sidebarComponent={
        secondaryRoute === "project" ? (
          <ProjectMenu
            defaultSelectedKey={selectedKey}
            inlineCollapsed={collapsedMainMenu}
            onNavigate={handleProjectMenuNavigate}
          />
        ) : (
          <WorkspaceMenu
            defaultSelectedKey={selectedKey}
            inlineCollapsed={collapsedMainMenu}
            isPersonalWorkspace={personalWorkspace?.id === currentWorkspace?.id}
            hasDashboard={hasDashboard}
            onNavigate={handleWorkspaceMenuNavigate}
          />
        )
      }
      contentComponent={<Outlet />}
    />
  );
};

export default CMSWrapper;
