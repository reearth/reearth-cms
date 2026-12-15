import styled from "@emotion/styled";
import type { ChangeEventHandler } from "react";
import { useMemo } from "react";
import ReactMarkdown from "react-markdown";

import Button from "@reearth-cms/components/atoms/Button";
import type { MenuProps } from "@reearth-cms/components/atoms/Dropdown";
import Dropdown from "@reearth-cms/components/atoms/Dropdown";
import Icon from "@reearth-cms/components/atoms/Icon";
import Tabs from "@reearth-cms/components/atoms/Tabs";
import TextArea from "@reearth-cms/components/atoms/TextArea";
import LicenseOptionItem from "@reearth-cms/components/molecules/Common/LicenseOptionItem";
import { getGroupedLicenseOptions, getLicenseContent } from "@reearth-cms/data/license";
import { useT } from "@reearth-cms/i18n";
import { AntdColor, AntdToken, CustomColor } from "@reearth-cms/utils/style";

type Props = {
  needsTemplate?: boolean;
  activeTab?: string;
  setActiveTab?: (key: string) => void;
  value?: string;
  onMarkdownChange?: ChangeEventHandler<HTMLTextAreaElement>;
  onChooseLicenseTemplate?: (value: string) => void;
};

const LICENSE_MENU_MAX_WIDTH = 400;
const LICENSE_MENU_MAX_HEIGHT = 400;

const MarkdownComponent: React.FC<Props> = ({
  needsTemplate,
  activeTab,
  setActiveTab,
  value,
  onMarkdownChange,
  onChooseLicenseTemplate,
}) => {
  const t = useT();

  const items: MenuProps["items"] = useMemo(() => {
    return getGroupedLicenseOptions().map(group => ({
      key: group.label,
      type: "group",
      label: t(group.label),
      children: group.options.map(option => ({
        key: option.value,
        label: (
          <LicenseOptionItem
            label={option.label}
            description={t(option.description)}
            url={option.url}
          />
        ),
        onClick: () => {
          const value = getLicenseContent(option.value) ?? "";
          onChooseLicenseTemplate?.(value);
        },
      })),
    }));
  }, [onChooseLicenseTemplate, t]);

  const tabBarExtraContent = useMemo(() => {
    return needsTemplate ? (
      <Dropdown
        menu={{ items, style: { maxHeight: LICENSE_MENU_MAX_HEIGHT, overflowY: "auto" } }}
        placement="bottomLeft"
        trigger={["click"]}
        overlayStyle={{ maxWidth: LICENSE_MENU_MAX_WIDTH }}>
        <Button type="link" icon={<Icon icon="copyright" />}>
          {t("Choose a license template")}
        </Button>
      </Dropdown>
    ) : undefined;
  }, [items, needsTemplate, t]);

  return (
    <StyledTabs
      activeKey={activeTab}
      tabBarExtraContent={tabBarExtraContent}
      onChange={setActiveTab}>
      <Tabs.TabPane tab="Edit" key="edit">
        <TextArea
          rows={30}
          value={value}
          onChange={onMarkdownChange}
          style={{ fontFamily: "monospace" }}
        />
      </Tabs.TabPane>
      <Tabs.TabPane tab="Preview" key="preview">
        <StyledContainer>
          <ReactMarkdown>{value}</ReactMarkdown>
        </StyledContainer>
      </Tabs.TabPane>
    </StyledTabs>
  );
};

export default MarkdownComponent;

const StyledTabs = styled(Tabs)`
  background-color: ${AntdColor.NEUTRAL.BG_ELEVATED};
  border-left: 1px solid ${AntdColor.NEUTRAL.BORDER_SECONDARY};
  .ant-tabs-nav {
    margin-bottom: 0;
    padding: 0 ${AntdToken.SPACING.MD}px;
    background-color: ${AntdColor.NEUTRAL.BG_WHITE};
  }
  .ant-tabs-content-holder {
    overflow-y: auto;
  }
`;

const StyledContainer = styled.div`
  padding: 1rem;
  border: 1px solid ${CustomColor.BORDER_LIGHT};
  border-radius: ${AntdToken.RADIUS.SM}px;
  height: 700px;
  overflow-y: auto;
  font-family: inherit !important;

  h1,
  h2,
  h3,
  h4,
  h5,
  h6,
  p,
  ul,
  ol,
  li,
  blockquote,
  table,
  thead,
  tbody,
  pre,
  code,
  tr,
  td,
  th,
  em,
  strong,
  a,
  del {
    font-family: inherit !important;
  }
`;
