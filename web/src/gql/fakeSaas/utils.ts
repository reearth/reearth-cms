import { Role } from "@reearth-cms/gql/__generated__/graphql.generated";
import type { GetMeQuery } from "@reearth-cms/gql/__generated__/user.generated";

type GQLMe = NonNullable<GetMeQuery["me"]>;
type GQLWorkspace = GQLMe["workspaces"][number];
type GQLMember = GQLWorkspace["members"][number];
type JSONObject = Record<string, unknown>;

export type FakeWorkspace = {
  id: string;
  name: string;
  alias: string;
  role: Role;
};

export type FakeUser = {
  __typename: "User";
  id: string;
  name: string;
};

// The fake workspaces are views onto the one real workspace of the mock backend: requests go to
// the real workspace, and only the current user's role differs. The server still sees an Owner,
// so this tests what the UI shows, not what the server allows.
// eslint-disable-next-line @typescript-eslint/no-extraneous-class
export abstract class FakeSaasUtils {
  public static readonly FAKE_WORKSPACES: readonly FakeWorkspace[] = [
    {
      id: "01kfakews10000000000000000",
      name: "Fake Owner workspace",
      alias: "fake-owner",
      role: Role.Owner,
    },
    {
      id: "01kfakews20000000000000000",
      name: "Fake Maintainer workspace",
      alias: "fake-maintainer",
      role: Role.Maintainer,
    },
    {
      id: "01kfakews30000000000000000",
      name: "Fake Writer workspace",
      alias: "fake-writer",
      role: Role.Writer,
    },
    {
      id: "01kfakews40000000000000000",
      name: "Fake Reader workspace",
      alias: "fake-reader",
      role: Role.Reader,
    },
  ];

  public static readonly FAKE_COLLEAGUE: FakeUser = {
    __typename: "User",
    id: "01kfakecw00000000000000000",
    name: "Fake Colleague",
  };

  private static readonly WORKSPACE_PATH_REGEX = /^\/workspace\/([^/]+)/;

  public static findFakeWorkspace(id?: string): FakeWorkspace | undefined {
    return FakeSaasUtils.FAKE_WORKSPACES.find(workspace => workspace.id === id);
  }

  public static workspaceIdFromPath(pathname: string): string | undefined {
    return FakeSaasUtils.WORKSPACE_PATH_REGEX.exec(pathname)?.[1];
  }

  public static hasFakeWorkspaceId(value: unknown): boolean {
    if (typeof value === "string") return !!FakeSaasUtils.findFakeWorkspace(value);
    if (Array.isArray(value)) return value.some(item => FakeSaasUtils.hasFakeWorkspaceId(item));
    if (FakeSaasUtils.isObject(value)) {
      return Object.values(value).some(item => FakeSaasUtils.hasFakeWorkspaceId(item));
    }
    return false;
  }

  public static toRealVariables<T>(variables: T, realWorkspaceId: string): T {
    return FakeSaasUtils.mapStrings(variables, value =>
      FakeSaasUtils.findFakeWorkspace(value) ? realWorkspaceId : value,
    ) as T;
  }

  // Half of the records (by the last character of their ID) look created by someone else, so
  // both "created by me" and "created by others" show up in any project.
  public static isCreatedByOthers(id: string): boolean {
    return id.charCodeAt(id.length - 1) % 2 === 0;
  }

  public static fakeMembers(members: GQLMember[], me: FakeUser, role: Role): GQLMember[] {
    const userMembers: GQLMember[] = [
      { __typename: "WorkspaceUserMember", userId: me.id, role, user: me },
    ];
    if (role !== Role.Owner) {
      userMembers.push({
        __typename: "WorkspaceUserMember",
        userId: FakeSaasUtils.FAKE_COLLEAGUE.id,
        role: Role.Owner,
        user: FakeSaasUtils.FAKE_COLLEAGUE,
      });
    }
    const integrationMembers = members.filter(
      member => member.__typename === "WorkspaceIntegrationMember",
    );
    return [...userMembers, ...integrationMembers];
  }

  public static addFakeWorkspaces(data: GetMeQuery): GetMeQuery {
    const me = data.me;
    const realWorkspace = me?.workspaces.find(workspace => workspace.id === me.myWorkspace?.id);
    if (!me || !realWorkspace) return data;

    const user: FakeUser = { __typename: "User", id: me.id, name: me.name };
    const fakeWorkspaces: GQLWorkspace[] = FakeSaasUtils.FAKE_WORKSPACES.map(fakeWorkspace => ({
      ...realWorkspace,
      id: fakeWorkspace.id,
      name: fakeWorkspace.name,
      alias: fakeWorkspace.alias,
      members: FakeSaasUtils.fakeMembers(realWorkspace.members, user, fakeWorkspace.role),
    }));
    return { ...data, me: { ...me, workspaces: [...me.workspaces, ...fakeWorkspaces] } };
  }

  public static toFakeResult(
    value: unknown,
    realWorkspaceId: string,
    fakeWorkspace: FakeWorkspace,
    me: FakeUser,
  ): unknown {
    if (typeof value === "string") return value === realWorkspaceId ? fakeWorkspace.id : value;
    if (Array.isArray(value)) {
      return value.map(item =>
        FakeSaasUtils.toFakeResult(item, realWorkspaceId, fakeWorkspace, me),
      );
    }
    if (!FakeSaasUtils.isObject(value)) return value;

    const result: JSONObject = Object.fromEntries(
      Object.entries(value).map(([key, item]) => [
        key,
        FakeSaasUtils.toFakeResult(item, realWorkspaceId, fakeWorkspace, me),
      ]),
    );
    switch (result.__typename) {
      case "Workspace":
        return FakeSaasUtils.fakeWorkspaceObject(result, fakeWorkspace, me);

      case "Item":
      case "Asset":
      case "Request":
        return FakeSaasUtils.fakeCreator(result, me);

      default:
        return result;
    }
  }

  private static fakeWorkspaceObject(
    workspace: JSONObject,
    fakeWorkspace: FakeWorkspace,
    me: FakeUser,
  ): JSONObject {
    const result: JSONObject = { ...workspace };
    if ("name" in result) result.name = fakeWorkspace.name;
    if ("alias" in result) result.alias = fakeWorkspace.alias;
    if (Array.isArray(result.members)) {
      result.members = FakeSaasUtils.fakeMembers(
        result.members as GQLMember[],
        me,
        fakeWorkspace.role,
      );
    }
    return result;
  }

  private static fakeCreator(record: JSONObject, me: FakeUser): JSONObject {
    if (typeof record.id !== "string" || !FakeSaasUtils.isCreatedByOthers(record.id)) {
      return record;
    }

    const result: JSONObject = { ...record };
    const createdBy = result.createdBy;
    // Some queries select only the creator's name; the mock backend has a single user, so a User
    // creator without an ID is the current user.
    if (
      FakeSaasUtils.isObject(createdBy) &&
      createdBy.__typename === "User" &&
      (createdBy.id ?? me.id) === me.id
    ) {
      const colleague: JSONObject = { ...createdBy, name: FakeSaasUtils.FAKE_COLLEAGUE.name };
      if ("id" in createdBy) colleague.id = FakeSaasUtils.FAKE_COLLEAGUE.id;
      result.createdBy = colleague;
    }
    if (result.createdById === me.id) result.createdById = FakeSaasUtils.FAKE_COLLEAGUE.id;
    return result;
  }

  private static mapStrings(value: unknown, mapper: (value: string) => string): unknown {
    if (typeof value === "string") return mapper(value);
    if (Array.isArray(value)) return value.map(item => FakeSaasUtils.mapStrings(item, mapper));
    if (!FakeSaasUtils.isObject(value)) return value;
    return Object.fromEntries(
      Object.entries(value).map(([key, item]) => [key, FakeSaasUtils.mapStrings(item, mapper)]),
    );
  }

  // Only plain JSON objects: variables can hold File uploads, which must pass through untouched.
  private static isObject(value: unknown): value is JSONObject {
    return Object.prototype.toString.call(value) === "[object Object]";
  }
}
