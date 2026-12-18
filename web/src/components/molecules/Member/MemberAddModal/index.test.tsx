import { act, fireEvent, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";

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

  describe("with a controlled search delay", () => {
    // The component waits 300ms before searching. Fake timers let these tests decide exactly
    // when that delay passes instead of racing it in real time. They use fireEvent because
    // userEvent waits on timers between actions, which never fire while timers are faked.
    const SEARCH_DELAY = 300;
    const search = (input: HTMLElement, value: string) =>
      fireEvent.change(input, { target: { value } });
    const passTime = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

    beforeEach(() => {
      vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
    });

    afterEach(() => {
      vi.useRealTimers();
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
      search(searchInput, "abc");
      await passTime(SEARCH_DELAY);
      expect(onUserSearchMock).toHaveBeenCalledWith("abc");

      search(searchInput, "abcd");
      await passTime(SEARCH_DELAY);
      expect(onUserSearchMock).toHaveBeenCalledWith("abcd");
      expect(screen.getByText(newUser.name)).toBeInTheDocument();

      await act(async () => resolveOldSearch([oldUser]));
      await passTime(SEARCH_DELAY);

      expect(screen.queryByText(oldUser.name)).not.toBeInTheDocument();
      expect(screen.getByText(newUser.name)).toBeInTheDocument();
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
      search(searchInput, "test");
      await passTime(SEARCH_DELAY);
      expect(screen.getByText(member.name)).toBeInTheDocument();

      // Start a new search and pick a result while its delay is still pending.
      search(searchInput, "testx");
      fireEvent.click(screen.getByText(member.name));
      await passTime(SEARCH_DELAY * 2);

      expect(onUserSearchMock).not.toHaveBeenCalledWith("testx");
      expect(screen.getByText("Selected Members (1)")).toBeInTheDocument();
      expect(screen.getAllByText(member.name)).toHaveLength(1);
    });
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
