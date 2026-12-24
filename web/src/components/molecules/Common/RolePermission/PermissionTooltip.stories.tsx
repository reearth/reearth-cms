import type { Meta, StoryObj } from "@storybook/react";
import { userEvent, within } from "storybook/test";

import Button from "@reearth-cms/components/atoms/Button";

import { usePermissionMessage } from "./hooks";
import PermissionTooltip from "./PermissionTooltip";
import { PermissionAction } from "./types";

const meta = {
  component: PermissionTooltip,
  args: {
    action: PermissionAction.CREATE_PROJECT,
    children: null,
  },
  parameters: {
    controls: { disable: true },
  },
  render: function Render({ role, action, placement }) {
    const message = usePermissionMessage(action, role);

    return (
      <PermissionTooltip role={role} action={action} placement={placement}>
        <Button type="primary" disabled={message !== undefined}>
          {action}
        </Button>
      </PermissionTooltip>
    );
  },
  // Hover so the tooltip shows without moving the mouse over it.
  play: async ({ canvasElement }) => {
    await userEvent.hover(within(canvasElement).getByRole("button"));
  },
} satisfies Meta<typeof PermissionTooltip>;

export default meta;
type Story = StoryObj<typeof meta>;

export const CreateProjectReader: Story = {
  args: { action: PermissionAction.CREATE_PROJECT, role: "READER" },
};

export const CreateModelReader: Story = {
  args: { action: PermissionAction.CREATE_MODEL, role: "READER" },
};

export const CreateViewWriter: Story = {
  args: { action: PermissionAction.CREATE_VIEW, role: "WRITER" },
};

export const CreateViewReader: Story = {
  args: { action: PermissionAction.CREATE_VIEW, role: "READER" },
};

export const CreateApiKeyWriter: Story = {
  args: { action: PermissionAction.CREATE_API_KEY, role: "WRITER" },
};

export const CreateApiKeyReader: Story = {
  args: { action: PermissionAction.CREATE_API_KEY, role: "READER" },
};

export const ConnectIntegrationWriter: Story = {
  args: { action: PermissionAction.CONNECT_INTEGRATION, role: "WRITER" },
};

export const ConnectIntegrationReader: Story = {
  args: { action: PermissionAction.CONNECT_INTEGRATION, role: "READER" },
};

export const Owner: Story = {
  args: { action: PermissionAction.CREATE_PROJECT, role: "OWNER" },
};
