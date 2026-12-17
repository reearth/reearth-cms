import WorkspaceSettingsWrapper from "@reearth-cms/components/molecules/WorkspaceSettings";

import useHooks from "./hooks";

const WorkspaceSettings: React.FC = () => {
  const {
    workspaceName,
    isPersonal,
    updateWorkspaceLoading,
    hasUpdateRight,
    hasDeleteRight,
    handleWorkspaceUpdate,
    handleWorkspaceDelete,
  } = useHooks();

  return (
    <WorkspaceSettingsWrapper
      workspaceName={workspaceName}
      isPersonal={isPersonal}
      updateWorkspaceLoading={updateWorkspaceLoading}
      hasUpdateRight={hasUpdateRight}
      hasDeleteRight={hasDeleteRight}
      onWorkspaceUpdate={handleWorkspaceUpdate}
      onWorkspaceDelete={handleWorkspaceDelete}
    />
  );
};

export default WorkspaceSettings;
