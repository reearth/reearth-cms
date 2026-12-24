import { render, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";

import type { Role } from "@reearth-cms/components/molecules/Member/types";
import type { Project, SortBy } from "@reearth-cms/components/molecules/Workspace/types";

import WorkspaceWrapper from ".";

const coverImageUrl = undefined;
const projects: Project[] = [];
const loading = false;
const hasCreateRight = true;
const page = 1;
const pageSize = 10;
const projectSort: SortBy = "updatedat";
const totalCount = 0;

test("Workspace wrapper works successfully", () => {
  render(
    <WorkspaceWrapper
      coverImageUrl={coverImageUrl}
      projects={projects}
      loading={loading}
      hasCreateRight={hasCreateRight}
      page={page}
      pageSize={pageSize}
      projectSort={projectSort}
      totalCount={totalCount}
      onProjectSearch={vi.fn()}
      onProjectSort={vi.fn()}
      onProjectNavigation={vi.fn()}
      onProjectCreate={vi.fn()}
      onProjectAliasCheck={vi.fn()}
      onPageChange={vi.fn()}
    />,
  );
  expect(screen.getByText(/Welcome/)).toBeVisible();
  expect(screen.getByRole("searchbox")).toBeVisible();
  expect(screen.getByRole("link")).toBeVisible();
});

test.each<[Role, boolean]>([
  ["READER", true],
  ["WRITER", false],
  ["MAINTAINER", false],
  ["OWNER", false],
])("the read-only notice for a %s is shown: %s", (role, shown) => {
  render(
    <WorkspaceWrapper
      projects={projects}
      loading={loading}
      role={role}
      hasCreateRight={role !== "READER"}
      page={page}
      pageSize={pageSize}
      projectSort={projectSort}
      totalCount={totalCount}
      onProjectSearch={vi.fn()}
      onProjectSort={vi.fn()}
      onProjectNavigation={vi.fn()}
      onProjectCreate={vi.fn()}
      onProjectAliasCheck={vi.fn()}
      onPageChange={vi.fn()}
    />,
  );

  expect(
    screen.queryByText(
      "You're a Reader in this workspace. You can open projects but not edit them. Ask an Owner or Maintainer if you need to edit.",
    ) !== null,
  ).toBe(shown);
});
