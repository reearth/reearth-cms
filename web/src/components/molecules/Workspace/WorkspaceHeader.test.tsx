import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";

import WorkspaceHeader from "./WorkspaceHeader";

test("WorkspaceHeader renders with search input and sort select", () => {
  render(
    <WorkspaceHeader onProjectSearch={vi.fn()} onProjectSort={vi.fn()} projectSort="updatedat" />,
  );

  expect(screen.getByPlaceholderText("Search projects")).toBeVisible();
  expect(screen.getByText("Sort by")).toBeVisible();
  expect(screen.getByText("Last Modified")).toBeVisible();
});

test("keeps typed text until submit and follows searchTerm changes", async () => {
  const user = userEvent.setup();
  const onProjectSearch = vi.fn();
  const props = { onProjectSearch, onProjectSort: vi.fn(), projectSort: "updatedat" as const };

  const { rerender } = render(<WorkspaceHeader {...props} searchTerm="foo" />);
  const input = screen.getByPlaceholderText("Search projects");
  expect(input).toHaveValue("foo");

  await user.type(input, "bar");
  expect(input).toHaveValue("foobar");
  expect(onProjectSearch).not.toHaveBeenCalled();

  await user.keyboard("{Enter}");
  expect(onProjectSearch).toHaveBeenCalledWith("foobar", expect.anything(), expect.anything());

  rerender(<WorkspaceHeader {...props} searchTerm="" />);
  expect(input).toHaveValue("");
});
