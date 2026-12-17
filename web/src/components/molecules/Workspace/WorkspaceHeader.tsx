import styled from "@emotion/styled";
import { useMemo, useState } from "react";

import Search from "@reearth-cms/components/atoms/Search";
import Select from "@reearth-cms/components/atoms/Select";
import { useT } from "@reearth-cms/i18n";
import { DATA_TEST_ID } from "@reearth-cms/test/utils";
import { AntdColor, AntdToken } from "@reearth-cms/utils/style";

import type { SortBy, SortOption } from "./types";

type Props = {
  projectSort: SortBy;
  searchTerm?: string;
  onProjectSearch: (value: string) => void;
  onProjectSort: (sort: SortBy) => void;
};

const WorkspaceHeader: React.FC<Props> = ({
  onProjectSearch,
  onProjectSort,
  projectSort,
  searchTerm,
}) => {
  const t = useT();
  const [searchDraft, setSearchDraft] = useState<string>(searchTerm ?? "");
  const [syncedSearchTerm, setSyncedSearchTerm] = useState<string | undefined>(searchTerm);

  // the keyword lives in the URL, which can change (workspace switch, back/forward) without remounting
  if (syncedSearchTerm !== searchTerm) {
    setSyncedSearchTerm(searchTerm);
    setSearchDraft(searchTerm ?? "");
  }

  const projectSortOptions: SortOption[] = useMemo(
    () => [
      { key: "updatedat", label: t("Last Modified") },
      { key: "id", label: t("Created At") },
      { key: "name", label: t("Name") },
    ],
    [t],
  );

  return (
    <Container>
      <StyledSearch
        value={searchDraft}
        onChange={e => setSearchDraft(e.target.value)}
        onSearch={onProjectSearch}
        placeholder={t("Search projects")}
        allowClear
        type="text"
      />
      <Wrapper>
        <Label>{t("Sort by")}</Label>
        <StyledSelect
          data-testid={DATA_TEST_ID.WorkspaceHeader__ProjectSortSelect}
          value={projectSort}
          onChange={value => {
            onProjectSort(value as SortBy);
          }}>
          {projectSortOptions.map(option => (
            <Select.Option
              key={option.key}
              value={option.key}
              data-testid={`workspace-header-project-sort-option-${option.key}`}>
              {option.label}
            </Select.Option>
          ))}
        </StyledSelect>
      </Wrapper>
    </Container>
  );
};

const Container = styled.div`
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: ${AntdToken.SPACING.LG}px ${AntdToken.SPACING.LG}px 0 ${AntdToken.SPACING.LG}px;
`;

const Wrapper = styled.div`
  display: flex;
  align-items: center;
  gap: ${AntdToken.SPACING.XS}px;
`;

const Label = styled.span`
  color: ${AntdColor.NEUTRAL.TEXT_TERTIARY};
`;

const StyledSelect = styled(Select)`
  width: 160px;
`;

const StyledSearch = styled(Search)`
  width: 264px;
`;

export default WorkspaceHeader;
