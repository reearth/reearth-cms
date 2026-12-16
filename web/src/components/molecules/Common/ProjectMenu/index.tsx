import styled from "@emotion/styled";
import type { ItemType } from "antd/es/menu/interface";
import { useCallback, useState } from "react";

import Icon from "@reearth-cms/components/atoms/Icon";
import type { MenuInfo } from "@reearth-cms/components/atoms/Menu";
import Menu from "@reearth-cms/components/atoms/Menu";
import { useT } from "@reearth-cms/i18n";
import { DATA_TEST_ID } from "@reearth-cms/test/utils";

type Props = {
  inlineCollapsed: boolean;
  defaultSelectedKey?: string;
  onNavigate: (info: MenuInfo) => void;
};

const ProjectMenu: React.FC<Props> = ({ inlineCollapsed, defaultSelectedKey, onNavigate }) => {
  const t = useT();

  const topItems: ItemType[] = [
    { label: t("Projects"), key: "projects", icon: <Icon icon="appstore" /> },
    { label: t("Models"), key: "models", icon: <Icon icon="block" /> },
    { label: t("Schema"), key: "schema", icon: <Icon icon="unorderedList" /> },
    { label: t("Content"), key: "content", icon: <Icon icon="table" /> },
    { label: t("Asset"), key: "asset", icon: <Icon icon="file" /> },
    { label: t("Request"), key: "request", icon: <Icon icon="pullRequest" /> },
  ];
  const [selected, changeSelected] = useState([defaultSelectedKey ?? "models"]);

  // Keep the selection in sync with the route-driven key (adjust state during render)
  if (defaultSelectedKey && defaultSelectedKey !== selected[0]) {
    changeSelected([defaultSelectedKey]);
  }

  const items: ItemType[] = [
    {
      label: t("Public API"),
      key: "publicApi",
      icon: <Icon icon="send" />,
    },
    {
      label: t("README"),
      key: "readme",
      icon: <Icon icon="read" />,
    },
    {
      label: t("License"),
      key: "license",
      icon: <Icon icon="copyright" />,
    },
    {
      label: t("Project Settings"),
      key: "settings",
      "data-testid": DATA_TEST_ID.ProjectMenu__ProjectSettings,
      icon: <Icon icon="settings" />,
    },
  ];

  const onClick = useCallback(
    (info: MenuInfo) => {
      changeSelected([info.key]);
      onNavigate(info);
    },
    [onNavigate],
  );

  return (
    <>
      <StyledMenu
        onClick={onClick}
        selectedKeys={selected}
        inlineCollapsed={inlineCollapsed}
        mode="inline"
        items={topItems}
      />
      <StyledMenu
        onClick={onClick}
        selectedKeys={selected}
        inlineCollapsed={inlineCollapsed}
        mode="inline"
        items={items}
      />
    </>
  );
};

export default ProjectMenu;

const StyledMenu = styled(Menu)`
  border-right: none !important;
`;
