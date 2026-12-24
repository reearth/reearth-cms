import type { Meta, StoryObj } from "@storybook/react";

import RoleNotice from "./RoleNotice";
import { RoleNoticeType } from "./types";

const meta = {
  component: RoleNotice,
  argTypes: {
    notice: {
      control: { type: "select" },
      options: Object.values(RoleNoticeType),
    },
    role: {
      control: { type: "select" },
      options: ["OWNER", "MAINTAINER", "WRITER", "READER"],
    },
  },
} satisfies Meta<typeof RoleNotice>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WorkspaceProjectsReader: Story = {
  args: { notice: RoleNoticeType.WORKSPACE_PROJECTS, role: "READER" },
};

export const ProjectSettingsReader: Story = {
  args: { notice: RoleNoticeType.PROJECT_SETTINGS, role: "READER" },
};

export const ProjectSettingsWriter: Story = {
  args: { notice: RoleNoticeType.PROJECT_SETTINGS, role: "WRITER" },
};

export const WorkspaceSettingsReader: Story = {
  args: { notice: RoleNoticeType.WORKSPACE_SETTINGS, role: "READER" },
};

export const WorkspaceSettingsWriter: Story = {
  args: { notice: RoleNoticeType.WORKSPACE_SETTINGS, role: "WRITER" },
};

export const ItemCreatedByOthers: Story = {
  args: { notice: RoleNoticeType.ITEM_CREATED_BY_OTHERS, role: "WRITER" },
};
