import styled from "@emotion/styled";
import { useCallback, useMemo, useState } from "react";

import Button from "@reearth-cms/components/atoms/Button";
import Switch from "@reearth-cms/components/atoms/Switch";
import type { TableColumnsType } from "@reearth-cms/components/atoms/Table";
import Table from "@reearth-cms/components/atoms/Table";
import type { Role } from "@reearth-cms/components/molecules/Member/types";
import { useT } from "@reearth-cms/i18n";
import { AntdColor, AntdToken } from "@reearth-cms/utils/style";

type RequestOptionsData = {
  role: string;
  needRequest: Role;
};

type Props = {
  initialRequestRoles: Role[];
  hasUpdateRight: boolean;
  onProjectRequestRolesUpdate: (role: Role[]) => Promise<void>;
};

const RequestOptions: React.FC<Props> = ({
  initialRequestRoles,
  hasUpdateRight,
  onProjectRequestRolesUpdate,
}) => {
  const t = useT();
  const [requestRoles, setRequestRoles] = useState<Role[]>(initialRequestRoles);
  const [prevInitialRequestRoles, setPrevInitialRequestRoles] = useState(initialRequestRoles);
  const [isLoading, setIsLoading] = useState(false);
  const [isDisabled, setIsDisabled] = useState(true);

  if (prevInitialRequestRoles !== initialRequestRoles) {
    setPrevInitialRequestRoles(initialRequestRoles);
    setRequestRoles(initialRequestRoles);
  }

  const handleChange = useCallback(
    (isChecked: boolean, role: Role) => {
      const newRequestRoles = isChecked
        ? [...requestRoles, role]
        : requestRoles.filter(p => p !== role);
      setRequestRoles(newRequestRoles);
      setIsDisabled(
        newRequestRoles.length === initialRequestRoles.length &&
          newRequestRoles.every(r => initialRequestRoles.includes(r)),
      );
    },
    [initialRequestRoles, requestRoles],
  );

  const columns: TableColumnsType<RequestOptionsData> = useMemo(
    () => [
      {
        title: t("Role"),
        dataIndex: "role",
      },
      {
        title: t("Need request"),
        dataIndex: "needRequest",
        align: "right",
        render: role => (
          <Switch
            checked={requestRoles.includes(role)}
            onChange={(value: boolean) => {
              handleChange(value, role);
            }}
            disabled={!hasUpdateRight || role === "READER"}
          />
        ),
      },
    ],
    [handleChange, hasUpdateRight, requestRoles, t],
  );

  const dataSource: RequestOptionsData[] = useMemo(
    () => [
      {
        role: t("OWNER"),
        needRequest: "OWNER",
      },
      {
        role: t("MAINTAINER"),
        needRequest: "MAINTAINER",
      },
      {
        role: t("WRITER"),
        needRequest: "WRITER",
      },
      {
        role: t("READER"),
        needRequest: "READER",
      },
    ],
    [t],
  );

  const handleSave = useCallback(async () => {
    setIsLoading(true);
    setIsDisabled(true);
    try {
      await onProjectRequestRolesUpdate(requestRoles);
    } catch (_) {
      setIsDisabled(false);
    } finally {
      setIsLoading(false);
    }
  }, [onProjectRequestRolesUpdate, requestRoles]);

  return (
    <>
      <SecondaryText>
        {t("If this option is chosen, all new model within the project will default follow it.")}
      </SecondaryText>
      <TableWrapper>
        <Table dataSource={dataSource} columns={columns} pagination={false} />
      </TableWrapper>
      <StyledButton type="primary" disabled={isDisabled} onClick={handleSave} loading={isLoading}>
        {t("Save Changes")}
      </StyledButton>
    </>
  );
};

export default RequestOptions;

const SecondaryText = styled.div`
  color: ${AntdColor.NEUTRAL.TEXT_TERTIARY};
`;

const TableWrapper = styled.div`
  margin: ${AntdToken.SPACING.LG}px 0;
  max-width: 400px;
`;

const StyledButton = styled(Button)`
  width: fit-content;
`;
