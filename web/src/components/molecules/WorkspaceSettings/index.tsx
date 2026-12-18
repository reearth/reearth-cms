import InnerContent from "@reearth-cms/components/atoms/InnerContents/basic";
import ContentSection from "@reearth-cms/components/atoms/InnerContents/ContentSection";
import DangerZone from "@reearth-cms/components/molecules/WorkspaceSettings/DangerZone";
import WorkspaceGeneralForm from "@reearth-cms/components/molecules/WorkspaceSettings/GeneralForm";
import { useT } from "@reearth-cms/i18n";

type Props = {
  workspaceName?: string;
  isPersonal?: boolean;
  updateWorkspaceLoading: boolean;
  hasUpdateRight: boolean;
  hasDeleteRight: boolean;
  onWorkspaceUpdate: (name: string) => Promise<void>;
  onWorkspaceDelete: () => Promise<void>;
};

const WorkspaceSettings: React.FC<Props> = ({
  workspaceName,
  isPersonal,
  updateWorkspaceLoading,
  hasUpdateRight,
  hasDeleteRight,
  onWorkspaceUpdate,
  onWorkspaceDelete,
}) => {
  const t = useT();

  return (
    <InnerContent title={t("Workspace Settings")}>
      <ContentSection title={t("General")}>
        <WorkspaceGeneralForm
          workspaceName={workspaceName}
          updateWorkspaceLoading={updateWorkspaceLoading}
          // as in Visualizer, a personal workspace can't be renamed or deleted
          hasUpdateRight={hasUpdateRight && !isPersonal}
          onWorkspaceUpdate={onWorkspaceUpdate}
        />
      </ContentSection>
      {!isPersonal && (
        <DangerZone hasDeleteRight={hasDeleteRight} onWorkspaceDelete={onWorkspaceDelete} />
      )}
    </InnerContent>
  );
};

export default WorkspaceSettings;
