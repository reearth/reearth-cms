import { render, renderHook, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ModalFuncProps } from "antd";
import type { ArgsProps } from "antd/es/notification";
import type { ReactNode } from "react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";

import Notification from "@reearth-cms/components/atoms/Notification";
import { Constant } from "@reearth-cms/utils/constant";

import { useReplaceGuard } from "./useReplaceGuard";

const { DISABLE_GEOMETRY_WARNING } = Constant.LOCAL_STORAGE_KEY;

type SetupOptions = {
  multiple?: boolean;
  hasValue?: boolean;
};

const setup = ({ multiple = false, hasValue = true }: SetupOptions = {}) => {
  const confirm = vi.fn<(config: ModalFuncProps) => void>();
  const proceed = vi.fn();
  const { result } = renderHook(() => useReplaceGuard(multiple, hasValue, confirm));
  return { confirm, proceed, guard: result.current };
};

describe("useReplaceGuard", () => {
  beforeEach(() => {
    localStorage.clear();
  });
  afterEach(() => {
    vi.restoreAllMocks();
  });

  test.each<[string, SetupOptions, boolean]>([
    ["the field holds many geometries", { multiple: true }, false],
    ["the field has no value yet", { hasValue: false }, false],
    ["the warning has been turned off", {}, true],
  ])("replaces at once when %s", (_, options, warningOff) => {
    localStorage.setItem(DISABLE_GEOMETRY_WARNING, String(warningOff));
    const { guard, confirm, proceed } = setup(options);
    guard.confirmReplace(proceed);
    expect(proceed).toHaveBeenCalled();
    expect(confirm).not.toHaveBeenCalled();
  });

  test("otherwise asks first, and replaces only once confirmed", () => {
    const { guard, confirm, proceed } = setup();
    guard.confirmReplace(proceed);
    expect(proceed).not.toHaveBeenCalled();
    confirm.mock.calls[0][0].onOk?.();
    expect(proceed).toHaveBeenCalled();
  });

  test('"Do not show this again" turns the warning off, and back on', async () => {
    const user = userEvent.setup();
    const { guard, confirm, proceed } = setup();
    guard.confirmReplace(proceed);
    render(<>{confirm.mock.calls[0][0].content as ReactNode}</>);
    const checkbox = screen.getByRole("checkbox", { name: "Do not show this again" });

    await user.click(checkbox);
    expect(localStorage.getItem(DISABLE_GEOMETRY_WARNING)).toBe("true");
    await user.click(checkbox);
    expect(localStorage.getItem(DISABLE_GEOMETRY_WARNING)).toBeNull();
  });

  test("the replaced notice tells the user, without an Undo button", () => {
    const info = vi.spyOn(Notification, "info").mockImplementation(() => undefined);
    const { guard } = setup();

    guard.notifyReplaced();
    const notice = info.mock.calls[0][0] as ArgsProps;
    expect(notice.message).toBe("Replaced the previous geometry");
    expect(notice.description).toBe("This field holds one geometry.");
    expect(notice.actions).toBeUndefined();
  });
});
