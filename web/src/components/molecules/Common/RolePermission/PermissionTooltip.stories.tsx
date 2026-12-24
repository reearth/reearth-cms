import type { Meta, StoryObj } from "@storybook/react";
import { userEvent, within } from "storybook/test";

import Button from "@reearth-cms/components/atoms/Button";

import PermissionTooltip from "./PermissionTooltip";
import { PermissionAction } from "./types";

const meta = {
  component: PermissionTooltip,
  args: {
    allowed: false,
    action: PermissionAction.CREATE_PROJECT,
    children: null,
  },
  parameters: {
    controls: { disable: true },
  },
  render: ({ allowed, action, placement }) => (
    <PermissionTooltip allowed={allowed} action={action} placement={placement}>
      <Button type="primary" disabled={!allowed}>
        {action}
      </Button>
    </PermissionTooltip>
  ),
  // Hover so the tooltip shows without moving the mouse over it.
  play: async ({ canvasElement }) => {
    await userEvent.hover(within(canvasElement).getByRole("button"));
  },
} satisfies Meta<typeof PermissionTooltip>;

export default meta;
type Story = StoryObj<typeof meta>;

export const CreateProject: Story = {
  args: { action: PermissionAction.CREATE_PROJECT },
};

export const CreateModel: Story = {
  args: { action: PermissionAction.CREATE_MODEL },
};

export const CreateView: Story = {
  args: { action: PermissionAction.CREATE_VIEW },
};

export const CreateApiKey: Story = {
  args: { action: PermissionAction.CREATE_API_KEY },
};

export const ConnectIntegration: Story = {
  args: { action: PermissionAction.CONNECT_INTEGRATION },
};

export const Allowed: Story = {
  args: { allowed: true },
};
