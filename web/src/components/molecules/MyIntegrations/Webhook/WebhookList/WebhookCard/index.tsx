import styled from "@emotion/styled";
import { useCallback, useState } from "react";

import Button from "@reearth-cms/components/atoms/Button";
import Card from "@reearth-cms/components/atoms/Card";
import Icon from "@reearth-cms/components/atoms/Icon";
import Space from "@reearth-cms/components/atoms/Space";
import Switch from "@reearth-cms/components/atoms/Switch";
import type { Webhook } from "@reearth-cms/components/molecules/MyIntegrations/types";
import { useT } from "@reearth-cms/i18n";
import { DATA_TEST_ID } from "@reearth-cms/test/utils";
import { AntdToken } from "@reearth-cms/utils/style";

type Props = {
  webhook: Webhook;
  onWebhookDelete: (webhookId: string) => Promise<void>;
  onWebhookUpdate: (data: Webhook) => Promise<void>;
  onWebhookSelect: (webhookId: string) => void;
};

const WebhookCard: React.FC<Props> = ({
  webhook,
  onWebhookDelete,
  onWebhookUpdate,
  onWebhookSelect,
}) => {
  const t = useT();
  const [isLoading, setIsLoading] = useState(false);
  const [isUpdateLoading, setIsUpdateLoading] = useState(false);

  const handleWebhookDelete = useCallback(async () => {
    setIsLoading(true);
    try {
      await onWebhookDelete(webhook.id);
    } finally {
      setIsLoading(false);
    }
  }, [onWebhookDelete, webhook.id]);

  const handleWebhookUpdate = useCallback(
    async (active: boolean) => {
      setIsUpdateLoading(true);
      try {
        await onWebhookUpdate({ ...webhook, active });
      } finally {
        setIsUpdateLoading(false);
      }
    },
    [onWebhookUpdate, webhook],
  );

  return (
    <StyledCard
      title={
        <TitleWrapper>
          <WebhookTitle>{webhook.name}</WebhookTitle>
          <SwitchWrapper>
            <Switch
              checkedChildren={t("ON")}
              unCheckedChildren={t("OFF")}
              checked={webhook.active}
              onClick={handleWebhookUpdate}
              loading={isUpdateLoading}
            />
          </SwitchWrapper>
        </TitleWrapper>
      }
      extra={
        <Space size={AntdToken.SPACING.XXS}>
          <Button
            type="text"
            shape="circle"
            size="small"
            onClick={() => onWebhookSelect(webhook.id)}
            data-testid={DATA_TEST_ID.MyIntegrations__Webhook__Card__SettingsButton}
            icon={<Icon icon="settings" size={AntdToken.FONT.SIZE_LG} />}
          />
          <Button
            type="text"
            shape="circle"
            size="small"
            onClick={handleWebhookDelete}
            data-testid={DATA_TEST_ID.MyIntegrations__Webhook__Card__DeleteButton}
            loading={isLoading}
            icon={<Icon icon="delete" size={AntdToken.FONT.SIZE_LG} />}
          />
        </Space>
      }>
      <Content>{webhook.url}</Content>
    </StyledCard>
  );
};

const TitleWrapper = styled.div`
  display: flex;
  gap: ${AntdToken.SPACING.XS}px;
  align-items: center;
  padding-right: ${AntdToken.SPACING.XXS}px;
`;

const WebhookTitle = styled.span`
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
`;

const SwitchWrapper = styled.div`
  display: inline-flex;
`;

const StyledCard = styled(Card)`
  margin-top: ${AntdToken.SPACING.BASE}px;
`;

const Content = styled.div`
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
`;

export default WebhookCard;
