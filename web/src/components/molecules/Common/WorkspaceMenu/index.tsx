import styled from "@emotion/styled";
import type { ItemType } from "antd/es/menu/interface";
import { useCallback, useMemo, useState } from "react";

import Icon from "@reearth-cms/components/atoms/Icon";
import type { MenuInfo } from "@reearth-cms/components/atoms/Menu";
import Menu from "@reearth-cms/components/atoms/Menu";
import { useT } from "@reearth-cms/i18n";
import { AntdToken } from "@reearth-cms/utils/style";

type Props = {
  inlineCollapsed: boolean;
  isPersonalWorkspace: boolean;
  hasDashboard: boolean;
  defaultSelectedKey?: string;
  onNavigate: (info: MenuInfo) => void;
};

type MenuShowType = "personal" | "notPersonal" | "both";

// dashboard: the item opens a dashboard page, so it is shown only with a dashboard.
type WorkspaceItemType = ItemType & { show: MenuShowType; dashboard?: boolean };

const WorkspaceMenu: React.FC<Props> = ({
  inlineCollapsed,
  isPersonalWorkspace,
  hasDashboard,
  defaultSelectedKey,
  onNavigate,
}) => {
  const t = useT();
  const [selected, changeSelected] = useState([defaultSelectedKey ?? "home"]);
  const [prevDefaultSelectedKey, setPrevDefaultSelectedKey] = useState(defaultSelectedKey);

  // Reset the selection when the route-driven key changes (adjust state during render)
  if (defaultSelectedKey !== prevDefaultSelectedKey) {
    setPrevDefaultSelectedKey(defaultSelectedKey);
    changeSelected([defaultSelectedKey ?? "home"]);
  }

  const topItems: WorkspaceItemType[] = [
    { label: t("Home"), key: "home", icon: <Icon icon="home" />, show: "both" },
  ];

  const items: WorkspaceItemType[] = useMemo(() => {
    const res = [
      {
        label: t("Member"),
        key: "members",
        icon: <Icon icon="userGroupAdd" />,
        show: "notPersonal" as MenuShowType,
        dashboard: true,
      },
      {
        label: t("Integrations"),
        key: "integrations",
        icon: <Icon icon="api" />,
        show: "both" as MenuShowType,
      },
      {
        label: t("My Integrations"),
        key: "myIntegrations",
        icon: <Icon icon="myIntegrations" />,
        show: "personal" as MenuShowType,
      },
      {
        label: t("Settings"),
        key: "settings",
        icon: <Icon icon="settings" />,
        show: "both" as MenuShowType,
      },
      {
        label: t("Workspace Settings"),
        key: "workspaceSettings",
        icon: <Icon size={"1em"} icon="workspaceSettings" />,
        show: "notPersonal" as MenuShowType,
        dashboard: true,
      },
      {
        label: t("Account Settings"),
        key: "account",
        icon: <Icon icon="user" />,
        show: "personal" as MenuShowType,
        dashboard: true,
      },
    ];

    return res.filter(
      item =>
        (hasDashboard || !item.dashboard) &&
        ((isPersonalWorkspace && item.show === "personal") ||
          (!isPersonalWorkspace && item.show === "notPersonal") ||
          item.show === "both"),
    );
  }, [t, isPersonalWorkspace, hasDashboard]);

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

export default WorkspaceMenu;

const StyledMenu = styled(Menu)`
  li {
    padding-left: ${AntdToken.SPACING.BASE}px !important;
  }

  border-right: none !important;
`;
