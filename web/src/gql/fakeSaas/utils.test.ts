import { describe, expect, test } from "vitest";

import { Role } from "@reearth-cms/gql/__generated__/graphql.generated";
import type { GetMeQuery } from "@reearth-cms/gql/__generated__/user.generated";

import { FakeSaasUtils } from "./utils";
import type { FakeUser } from "./utils";

const REAL_WORKSPACE_ID = "01kcmswk500000000000000000";
const ME: FakeUser = { __typename: "User", id: "01kcmsadm00000000000000000", name: "Me" };
const WRITER_WORKSPACE = FakeSaasUtils.FAKE_WORKSPACES[2];
const COLLEAGUE = FakeSaasUtils.FAKE_COLLEAGUE;

const INTEGRATION_MEMBER = {
  __typename: "WorkspaceIntegrationMember",
  integrationId: "integration-1",
  role: Role.Writer,
  active: true,
  invitedById: ME.id,
  integration: null,
  invitedBy: null,
} as const;

const GET_ME: GetMeQuery = {
  me: {
    __typename: "Me",
    id: ME.id,
    name: ME.name,
    email: "me@example.com",
    lang: "en",
    profilePictureUrl: null,
    myWorkspace: { __typename: "Workspace", id: REAL_WORKSPACE_ID, name: "Mine", alias: null },
    workspaces: [
      {
        __typename: "Workspace",
        id: REAL_WORKSPACE_ID,
        name: "Mine",
        alias: null,
        members: [
          { __typename: "WorkspaceUserMember", userId: ME.id, role: Role.Owner, user: ME },
          INTEGRATION_MEMBER,
        ],
      },
    ],
    integrations: [],
  },
};

describe("FakeSaasUtils", () => {
  test.each([
    { pathname: `/workspace/${WRITER_WORKSPACE.id}/project/p1`, expected: WRITER_WORKSPACE.id },
    { pathname: `/workspace/${REAL_WORKSPACE_ID}`, expected: REAL_WORKSPACE_ID },
    { pathname: "/", expected: undefined },
  ])("workspaceIdFromPath($pathname) is $expected", ({ pathname, expected }) => {
    expect(FakeSaasUtils.workspaceIdFromPath(pathname)).toBe(expected);
  });

  test.each([
    { variables: { workspaceId: WRITER_WORKSPACE.id }, expected: true },
    { variables: { input: { ids: ["x", WRITER_WORKSPACE.id] } }, expected: true },
    { variables: { workspaceId: REAL_WORKSPACE_ID }, expected: false },
    { variables: {}, expected: false },
  ])("hasFakeWorkspaceId($variables) is $expected", ({ variables, expected }) => {
    expect(FakeSaasUtils.hasFakeWorkspaceId(variables)).toBe(expected);
  });

  test("toRealVariables replaces nested fake workspace IDs and keeps files and other values", () => {
    const file = new File(["a"], "a.txt");
    expect(
      FakeSaasUtils.toRealVariables(
        { workspaceId: WRITER_WORKSPACE.id, input: { ids: [WRITER_WORKSPACE.id, "x"], file } },
        REAL_WORKSPACE_ID,
      ),
    ).toEqual({ workspaceId: REAL_WORKSPACE_ID, input: { ids: [REAL_WORKSPACE_ID, "x"], file } });
  });

  test.each([
    { id: "01kitem0000000000000000000", expected: true },
    { id: "01kitem0000000000000000001", expected: false },
    { id: "01kitem000000000000000000b", expected: true },
    { id: "01kitem000000000000000000a", expected: false },
  ])("isCreatedByOthers($id) is $expected", ({ id, expected }) => {
    expect(FakeSaasUtils.isCreatedByOthers(id)).toBe(expected);
  });

  test.each([
    { role: Role.Owner, expected: [{ userId: ME.id, role: Role.Owner }] },
    {
      role: Role.Reader,
      expected: [
        { userId: ME.id, role: Role.Reader },
        { userId: COLLEAGUE.id, role: Role.Owner },
      ],
    },
  ])("fakeMembers gives me the $role role and keeps integration members", ({ role, expected }) => {
    const members = FakeSaasUtils.fakeMembers(GET_ME.me?.workspaces[0].members ?? [], ME, role);
    expect(
      members
        .filter(member => member.__typename === "WorkspaceUserMember")
        .map(member => ({ userId: member.userId, role: member.role })),
    ).toEqual(expected);
    expect(members).toContainEqual(INTEGRATION_MEMBER);
  });

  test("addFakeWorkspaces appends one workspace per role after the real one", () => {
    const workspaces = FakeSaasUtils.addFakeWorkspaces(GET_ME).me?.workspaces ?? [];
    expect(workspaces.map(workspace => workspace.id)).toEqual([
      REAL_WORKSPACE_ID,
      ...FakeSaasUtils.FAKE_WORKSPACES.map(workspace => workspace.id),
    ]);
    expect(
      workspaces.map(
        workspace =>
          workspace.members.find(
            member => member.__typename === "WorkspaceUserMember" && member.userId === ME.id,
          )?.role,
      ),
    ).toEqual([Role.Owner, Role.Owner, Role.Maintainer, Role.Writer, Role.Reader]);
  });

  test("toFakeResult maps the real workspace ID and overlays Workspace objects", () => {
    const result = FakeSaasUtils.toFakeResult(
      {
        project: { __typename: "Project", workspaceId: REAL_WORKSPACE_ID },
        workspace: {
          __typename: "Workspace",
          id: REAL_WORKSPACE_ID,
          name: "Mine",
          members: GET_ME.me?.workspaces[0].members,
        },
      },
      REAL_WORKSPACE_ID,
      WRITER_WORKSPACE,
      ME,
    );
    expect(result).toEqual({
      project: { __typename: "Project", workspaceId: WRITER_WORKSPACE.id },
      workspace: {
        __typename: "Workspace",
        id: WRITER_WORKSPACE.id,
        name: WRITER_WORKSPACE.name,
        members: FakeSaasUtils.fakeMembers([INTEGRATION_MEMBER], ME, Role.Writer),
      },
    });
  });

  test.each([
    {
      name: "even ID, created by me → colleague",
      record: { __typename: "Item", id: "item0", createdBy: ME, createdById: ME.id },
      expected: {
        __typename: "Item",
        id: "item0",
        createdBy: COLLEAGUE,
        createdById: COLLEAGUE.id,
      },
    },
    {
      name: "even ID, creator name only → colleague name",
      record: {
        __typename: "Asset",
        id: "asset0",
        createdBy: { __typename: "User", name: ME.name },
      },
      expected: {
        __typename: "Asset",
        id: "asset0",
        createdBy: { __typename: "User", name: COLLEAGUE.name },
      },
    },
    {
      name: "odd ID → unchanged",
      record: { __typename: "Request", id: "request1", createdBy: ME },
      expected: { __typename: "Request", id: "request1", createdBy: ME },
    },
    {
      name: "even ID, created by an integration → unchanged",
      record: {
        __typename: "Item",
        id: "item0",
        createdBy: { __typename: "Integration", id: "i1", name: "Bot" },
      },
      expected: {
        __typename: "Item",
        id: "item0",
        createdBy: { __typename: "Integration", id: "i1", name: "Bot" },
      },
    },
  ])("toFakeResult creator: $name", ({ record, expected }) => {
    expect(FakeSaasUtils.toFakeResult(record, REAL_WORKSPACE_ID, WRITER_WORKSPACE, ME)).toEqual(
      expected,
    );
  });
});
