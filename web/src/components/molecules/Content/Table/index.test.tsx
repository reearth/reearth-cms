import { render, screen, within } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { Provider as JotaiProvider } from "jotai";
import { useEffect } from "react";
import type { ReactNode } from "react";
import { describe, expect, test, vi } from "vitest";

import type { ConditionInput } from "@reearth-cms/components/molecules/View/types";
import { useWorkspace } from "@reearth-cms/state";

import type { ExtendedColumns } from "./types";

import type { Props } from ".";
import ContentTable from ".";

const DEFAULT_PROPS: Props = {
  totalCount: 20,
  currentView: {},
  searchTerm: "",
  page: 1,
  pageSize: 10,
  loading: false,
  deleteLoading: false,
  publishLoading: false,
  unpublishLoading: false,
  selectedItem: undefined,
  selectedItems: { selectedRows: [] },
  onPublish: vi.fn(),
  onUnpublish: vi.fn(),
  onSearchTerm: vi.fn(),
  onFilterChange: vi.fn(),
  onContentTableChange: vi.fn(),
  onSelect: vi.fn(),
  onItemSelect: vi.fn(),
  onItemsReload: vi.fn(),
  onItemEdit: vi.fn(),
  contentTableFields: undefined,
  contentTableColumns: undefined,
  onItemDelete: vi.fn(),
  requests: [],
  addItemToRequestModalShown: false,
  onAddItemToRequest: vi.fn(),
  onAddItemToRequestModalClose: vi.fn(),
  onAddItemToRequestModalOpen: vi.fn(),
  onRequestTableChange: vi.fn(),
  requestModalLoading: false,
  requestModalTotalCount: 0,
  requestModalPage: 0,
  requestModalPageSize: 0,
  setCurrentView: vi.fn(),
  modelKey: undefined,
  onRequestSearchTerm: vi.fn(),
  onRequestTableReload: vi.fn(),
  hasDeleteRight: true,
  hasPublishRight: true,
  hasCreateRight: true,
  hasRequestUpdateRight: false,
  showPublishAction: false,
  onImportModalOpen: vi.fn(),
  hasModelFields: false,
};

test("ContentTable renders with default column and order", () => {
  const fieldList = ["field-1", "field-2"];
  const metadataList = ["meta-1", "meta-2"];

  const fieldsColumns: ExtendedColumns[] = fieldList.map(field => ({
    title: field,
    dataIndex: ["fields", field],
    fieldType: "FIELD" as const,
    key: field,
    ellipsis: true,
    type: "Text",
    typeProperty: undefined,
    width: 128,
    minWidth: 128,
    multiple: false,
    required: true,
    sorter: true,
    sortOrder: null,
    render: vi.fn(),
  }));

  const metadataColumns: ExtendedColumns[] = metadataList.map(meta => ({
    title: <>{meta}</>,
    dataIndex: ["metadata", meta],
    fieldType: "META_FIELD" as const,
    key: meta,
    ellipsis: true,
    type: "Text",
    typeProperty: undefined,
    width: 128,
    minWidth: 128,
    multiple: false,
    required: true,
    sorter: true,
    sortOrder: null,
    render: vi.fn(),
  }));

  const overwrittenProps: Props = {
    ...DEFAULT_PROPS,
    contentTableColumns: [...fieldsColumns, ...metadataColumns],
  };

  render(<ContentTable {...overwrittenProps} />);

  const theadEl = screen.getByRole("rowgroup", {
    name: (_accessibleName, element) => element.classList.contains("ant-table-thead"),
  });
  const thEls = theadEl.querySelectorAll(".ant-table-cell");
  const thColumns = [...thEls].map(el => el.textContent);

  expect(thColumns).toEqual([
    "",
    "",
    "",
    "Status",
    ...fieldList,
    ...metadataList,
    "Created At",
    "Created By",
    "Updated At",
    "Updated By",
  ]);
});

describe("ContentTable filters", () => {
  const user = userEvent.setup();

  // Filter chips are only built when the current workspace has members.
  const WithWorkspace = ({ children }: { children: ReactNode }) => {
    const [workspace, setWorkspace] = useWorkspace();
    useEffect(() => {
      setWorkspace({ id: "workspace", name: "workspace", members: [] });
    }, [setWorkspace]);
    return workspace ? children : null;
  };

  const cityColumn: ExtendedColumns = {
    title: "city",
    dataIndex: ["fields", "city"],
    fieldType: "FIELD",
    key: "city",
    ellipsis: true,
    type: "Text",
    typeProperty: {},
    width: 128,
    minWidth: 128,
    multiple: false,
    required: false,
    sorter: true,
    sortOrder: null,
    render: vi.fn(),
  };

  const condition = (fieldId: string, value: string): ConditionInput => ({
    basic: { fieldId: { type: "FIELD", id: fieldId }, operator: "EQUALS", value },
  });
  // A condition on a field that has since been deleted: it has no column and no chip.
  const deletedFieldCondition = condition("deleted-field", "keep");

  const renderTable = (conditions: ConditionInput[]) => {
    const onFilterChange = vi.fn();
    render(
      <JotaiProvider>
        <WithWorkspace>
          <ContentTable
            {...DEFAULT_PROPS}
            contentTableColumns={[cityColumn]}
            currentView={{ filter: { and: { conditions } } }}
            onFilterChange={onFilterChange}
          />
        </WithWorkspace>
      </JotaiProvider>,
    );
    return { onFilterChange };
  };

  const chips = () => screen.queryAllByRole("button", { name: "city close" });
  const removeChip = (chip: HTMLElement) =>
    user.click(within(chip).getByRole("img", { name: "close" }));
  const openDropdowns = () => document.querySelectorAll(".ant-dropdown:not(.ant-dropdown-hidden)");

  test("Removing a filter removes its own condition when an earlier condition has no column", async () => {
    const { onFilterChange } = renderTable([deletedFieldCondition, condition("city", "Kyoto")]);
    await expect.poll(() => chips()).toHaveLength(1);

    await removeChip(chips()[0]);

    expect(onFilterChange).toHaveBeenCalledWith([deletedFieldCondition]);
  });

  test("Editing a filter updates its own condition when an earlier condition has no column", async () => {
    const { onFilterChange } = renderTable([deletedFieldCondition, condition("city", "Kyoto")]);
    await expect.poll(() => chips()).toHaveLength(1);

    await user.click(chips()[0]);
    const valueInput = await screen.findByPlaceholderText("Enter the value");
    await expect.poll(() => (valueInput as HTMLInputElement).value).toBe("Kyoto");
    await user.clear(valueInput);
    await user.type(valueInput, "Osaka");
    await user.click(screen.getByRole("button", { name: "Confirm" }));

    expect(onFilterChange).toHaveBeenCalledWith([
      deletedFieldCondition,
      condition("city", "Osaka"),
    ]);
  });

  test("Removing the first of two filters on the same field does not hand its open dropdown to the other", async () => {
    const { onFilterChange } = renderTable([
      condition("city", "Tokyo"),
      condition("city", "Kyoto"),
    ]);
    await expect.poll(() => chips()).toHaveLength(2);

    await user.click(chips()[0]);
    await expect.poll(() => openDropdowns()).toHaveLength(1);

    await removeChip(chips()[0]);

    expect(onFilterChange).toHaveBeenCalledWith([condition("city", "Kyoto")]);
    await expect.poll(() => chips()).toHaveLength(1);
    await expect.poll(() => openDropdowns()).toHaveLength(0);
  });
});
