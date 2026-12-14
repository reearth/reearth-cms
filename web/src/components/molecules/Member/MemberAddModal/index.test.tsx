import { render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { expect, test, describe, vi } from "vitest";

import MemberAddModal from ".";

describe("Member add modal", () => {
  const user = userEvent.setup();

  const open = true;
  const searchLoading = false;
  const addLoading = false;
  const member = { id: "id", name: "name" };
  const onUserSearch = () => {
    return Promise.resolve([member]);
  };
  const onClose = () => {};
  const onUsersAddToWorkspace = () => {
    return Promise.resolve();
  };

  test("Searching and adding a member is successfully", async () => {
    const onUserSearchMock = vi.fn(onUserSearch);
    const onUsersAddToWorkspaceMock = vi.fn();

    render(
      <MemberAddModal
        open={open}
        searchLoading={searchLoading}
        addLoading={addLoading}
        onUserSearch={onUserSearchMock}
        onClose={onClose}
        onSubmit={onUsersAddToWorkspaceMock}
      />,
    );

    const searchInput = screen.getByLabelText("Search user");
    const addButton = screen.getByRole("button", { name: "Add to workspace" });
    expect(addButton).toBeDisabled();

    await user.click(searchInput);
    await user.type(searchInput, "te");
    await expect.poll(() => screen.getByText("No result")).toBeVisible();

    await user.type(searchInput, "st");
    await expect.poll(() => onUserSearchMock).toHaveBeenCalledWith("test");
    await expect.poll(() => screen.getByText(member.name)).toBeVisible();

    await user.click(screen.getByText(member.name));
    expect(screen.getByText(member.name)).toBeVisible();
    await user.click(screen.getByText("Reader"));
    await expect.poll(() => screen.getByText("Owner")).toBeVisible();
    expect(screen.getByText("Maintainer")).toBeVisible();
    expect(screen.getByText("Writer")).toBeVisible();

    await user.click(addButton);
    expect(onUsersAddToWorkspaceMock).toBeCalledWith([{ userId: member.id, role: "READER" }]);
  });

  test("An older search that resolves late does not overwrite newer results", async () => {
    const oldUser = { id: "old-id", name: "old-user" };
    const newUser = { id: "new-id", name: "new-user" };
    let resolveOldSearch: (users: (typeof member)[]) => void = () => {};
    const onUserSearchMock = vi.fn((value: string) =>
      value === "abc"
        ? new Promise<(typeof member)[]>(resolve => {
            resolveOldSearch = resolve;
          })
        : Promise.resolve([newUser]),
    );

    render(
      <MemberAddModal
        open={open}
        searchLoading={searchLoading}
        addLoading={addLoading}
        onUserSearch={onUserSearchMock}
        onClose={onClose}
        onSubmit={onUsersAddToWorkspace}
      />,
    );

    const searchInput = screen.getByLabelText("Search user");
    await user.click(searchInput);
    await user.type(searchInput, "abc");
    await expect.poll(() => onUserSearchMock).toHaveBeenCalledWith("abc");

    await user.type(searchInput, "d");
    await expect.poll(() => onUserSearchMock).toHaveBeenCalledWith("abcd");
    await expect.poll(() => screen.getByText(newUser.name)).toBeVisible();

    resolveOldSearch([oldUser]);
    await new Promise(resolve => setTimeout(resolve, 100));

    expect(screen.queryByText(oldUser.name)).not.toBeInTheDocument();
    expect(screen.getByText(newUser.name)).toBeVisible();
  });

  test("Selecting a user cancels a search that has not started yet", async () => {
    const onUserSearchMock = vi.fn(onUserSearch);

    render(
      <MemberAddModal
        open={open}
        searchLoading={searchLoading}
        addLoading={addLoading}
        onUserSearch={onUserSearchMock}
        onClose={onClose}
        onSubmit={onUsersAddToWorkspace}
      />,
    );

    const searchInput = screen.getByLabelText("Search user");
    await user.click(searchInput);
    await user.type(searchInput, "test");
    await expect.poll(() => screen.getByText(member.name)).toBeVisible();

    // Start a new search and pick a result before its 300ms delay has passed.
    await user.type(searchInput, "x");
    await user.click(screen.getByText(member.name));
    await new Promise(resolve => setTimeout(resolve, 600));

    expect(onUserSearchMock).not.toHaveBeenCalledWith("testx");
    expect(screen.getByText("Selected Members (1)")).toBeVisible();
    expect(screen.getAllByText(member.name)).toHaveLength(1);
  });

  test("Loadings are displayed successfully", async () => {
    render(
      <MemberAddModal
        open={open}
        searchLoading={true}
        addLoading={true}
        onUserSearch={onUserSearch}
        onClose={onClose}
        onSubmit={onUsersAddToWorkspace}
      />,
    );

    await expect.poll(() => screen.getByRole("button", { name: "loading" })).toBeVisible();
    expect(screen.getByRole("button", { name: "loadingAdd to workspace" })).toBeVisible();
  });
});
