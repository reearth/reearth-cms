import styled from "@emotion/styled";
import { useMemo, useState } from "react";

import Badge from "@reearth-cms/components/atoms/Badge";
import Modal from "@reearth-cms/components/atoms/Modal";
import type { StretchColumn } from "@reearth-cms/components/atoms/ProTable";
import Radio from "@reearth-cms/components/atoms/Radio";
import Search from "@reearth-cms/components/atoms/Search";
import ResizableProTable from "@reearth-cms/components/molecules/Common/ResizableProTable";
import type { Request, RequestItem } from "@reearth-cms/components/molecules/Request/types";
import { badgeColors } from "@reearth-cms/components/molecules/Request/utils";
import { useT } from "@reearth-cms/i18n";
import { dateTimeFormat } from "@reearth-cms/utils/format";
import { AntdToken, CustomToken } from "@reearth-cms/utils/style";

import useHooks from "./hooks";

type Props = {
  items: RequestItem[];
  visible: boolean;
  onLinkItemRequestModalCancel: () => void;
  requestModalLoading: boolean;
  requestModalTotalCount: number;
  requestModalPage: number;
  requestModalPageSize: number;
  onRequestTableChange: (page: number, pageSize: number) => void;
  requestList: Request[];
  onChange: (value: Request, items: RequestItem[]) => Promise<void>;
  onRequestSearchTerm: (term: string) => void;
  onRequestTableReload: () => void;
};

const LinkItemRequestModal: React.FC<Props> = ({
  items,
  visible,
  onLinkItemRequestModalCancel,
  requestList,
  onRequestTableChange,
  requestModalLoading,
  requestModalTotalCount,
  requestModalPage,
  requestModalPageSize,
  onChange,
  onRequestSearchTerm,
  onRequestTableReload,
}) => {
  const t = useT();
  const [searchResetKey, setSearchResetKey] = useState(0);
  const { pagination, submit, selectedRequestId, select, isDisabled, isLoading } = useHooks(
    items,
    onLinkItemRequestModalCancel,
    requestList,
    requestModalTotalCount,
    requestModalPage,
    requestModalPageSize,
    onChange,
  );

  const columns: StretchColumn<Request>[] = useMemo(
    () => [
      {
        title: "",
        hideInSetting: true,
        fixed: "left",
        align: "center",
        width: 32,
        minWidth: 32,
        render: (_, request) => {
          return (
            <Radio.Group
              onChange={() => {
                select(request.id);
              }}
              value={selectedRequestId}>
              <Radio value={request.id} />
            </Radio.Group>
          );
        },
      },
      {
        title: t("Title"),
        dataIndex: "title",
        key: "title",
        ellipsis: true,
        width: 200,
        minWidth: 200,
      },
      {
        title: t("State"),
        dataIndex: "requestState",
        key: "requestState",
        ellipsis: true,
        width: 130,
        minWidth: 130,
        render: (_, request) => (
          <Badge color={badgeColors[request.state]} text={t(request.state)} />
        ),
      },
      {
        title: t("Created By"),
        dataIndex: ["createdBy", "name"],
        key: "createdBy",
        ellipsis: true,
        width: 100,
        minWidth: 100,
        render: (_, request) => request.createdBy?.name,
      },
      {
        title: t("Reviewers"),
        dataIndex: "reviewers.name",
        key: "reviewers",
        ellipsis: true,
        width: 130,
        minWidth: 130,
        render: (_, request) => request.reviewers.map(reviewer => reviewer.name).join(", "),
      },
      {
        title: t("Created At"),
        dataIndex: "createdAt",
        key: "createdAt",
        ellipsis: true,
        width: 130,
        minWidth: 130,
        render: (_text, record) => dateTimeFormat(record.createdAt),
      },
    ],
    [selectedRequestId, select, t],
  );

  const options = useMemo(
    () => ({
      reload: onRequestTableReload,
    }),
    [onRequestTableReload],
  );

  const toolbar = {
    search: (
      <Search
        allowClear
        placeholder={t("input search text")}
        onSearch={onRequestSearchTerm}
        key={searchResetKey}
      />
    ),
  };

  return (
    <StyledModal
      open={visible}
      title={t("Add to Request")}
      centered
      onOk={submit}
      onCancel={onLinkItemRequestModalCancel}
      width={CustomToken.MODAL.WIDTH_LG}
      styles={{
        body: {
          height: CustomToken.MODAL.HEIGHT_LG,
        },
      }}
      afterClose={() => {
        setSearchResetKey(prev => prev + 1);
      }}
      confirmLoading={isLoading}
      cancelButtonProps={{ disabled: isLoading }}
      okButtonProps={{ disabled: isDisabled }}>
      <ResizableProTable
        dataSource={requestList}
        columns={columns}
        search={false}
        pagination={pagination}
        loading={requestModalLoading}
        onChange={pagination => {
          onRequestTableChange(pagination.current ?? 1, pagination.pageSize ?? 10);
        }}
        options={options}
        toolbar={toolbar}
        heightOffset={0}
      />
    </StyledModal>
  );
};

export default LinkItemRequestModal;

const StyledModal = styled(Modal)`
  .ant-pro-card-body {
    padding: 0;

    .ant-pro-table-list-toolbar {
      padding-left: ${AntdToken.SPACING.SM}px;
    }
  }
`;
