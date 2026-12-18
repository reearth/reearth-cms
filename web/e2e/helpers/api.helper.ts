import fs from "node:fs";

import type { APIRequestContext } from "@playwright/test";

import { config, getAccessToken } from "@reearth-cms/e2e/config/config";
import { parseConfigBoolean } from "@reearth-cms/e2e/helpers/format.helper";
import { getId } from "@reearth-cms/e2e/helpers/mock.helper";

type SavedStorageState = {
  origins?: { origin: string; localStorage: { name: string; value: string }[] }[];
};

/** The project a test works in, created through the API. */
export type E2EProject = {
  workspaceId: string;
  projectId: string;
  projectName: string;
  /** Set when the project was created with a model. */
  modelId?: string;
  /** App paths, relative to the base URL. */
  paths: {
    overview: string;
    asset: string;
    schema: string;
    content: string;
  };
};

export type ProjectSetupOptions = {
  /**
   * Create the project in a new workspace, so tests never see each other's projects, or in the
   * account's personal workspace. Defaults to a new one unless the workspace UI is disabled.
   */
  workspace?: "new" | "personal";
  /** Name of the new workspace. Ignored for the personal workspace. */
  workspaceName?: string;
  /** Project name. Defaults to a random id, like the UI tests used. */
  projectName?: string;
  /** Create a model too: `true` for the default "e2e model name", or a name and key. */
  model?: boolean | { name: string; key?: string };
};

const DEFAULT_MODEL_NAME = "e2e model name";
const RATE_LIMIT_RETRIES = 5;

const sleep = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

/**
 * Reads the Auth0 access token that the login setup saved, so the API can be called
 * with the same user the browser tests run as.
 */
function readAccessToken(storageState: unknown): string {
  const fromEnv = getAccessToken();
  if (fromEnv) return fromEnv;

  const state: SavedStorageState =
    typeof storageState === "string"
      ? JSON.parse(fs.readFileSync(storageState, "utf8"))
      : ((storageState as SavedStorageState | undefined) ?? {});

  let expiredAt: Date | undefined;
  for (const origin of state.origins ?? []) {
    for (const entry of origin.localStorage) {
      if (!entry.name.startsWith("@@auth0spajs@@") || entry.name.endsWith("@@user@@")) continue;
      let parsed: { body?: { access_token?: unknown }; expiresAt?: unknown } | undefined;
      try {
        parsed = JSON.parse(entry.value);
      } catch {
        continue; // Not a token entry.
      }
      const token = parsed?.body?.access_token;
      if (typeof token !== "string" || !token) continue;
      // expiresAt is in seconds. Another entry may still hold a valid token, so keep looking.
      if (typeof parsed?.expiresAt === "number" && parsed.expiresAt * 1000 < Date.now()) {
        expiredAt = new Date(parsed.expiresAt * 1000);
        continue;
      }
      return token;
    }
  }
  // The login runs at the start of every run, so an expired token means the saved login is
  // stale or the run took longer than the token lives.
  if (expiredAt) {
    throw new Error(
      `The saved access token expired at ${expiredAt.toISOString()}. Run the \`setup\` project again.`,
    );
  }
  throw new Error(
    "No access token in the saved login state. The `setup` project must run before the tests. " +
      "The token is read from the Auth0 login; with another auth provider, set REEARTH_E2E_ACCESS_TOKEN.",
  );
}

let resolvedEndpoint: string | undefined;

/** The GraphQL endpoint the app talks to: REEARTH_CMS_API, else the app's own config. */
async function resolveEndpoint(request: APIRequestContext, baseURL: string): Promise<string> {
  const toGraphQL = (api: string) =>
    new URL(`${api.replace(/\/$/, "")}/graphql`, baseURL).toString();
  if (config.api) return toGraphQL(config.api);
  if (resolvedEndpoint) return resolvedEndpoint;
  try {
    const res = await request.get(new URL("/reearth_config.json", baseURL).toString());
    const api = res.ok() ? (await res.json())?.api : undefined;
    if (typeof api === "string" && api) {
      resolvedEndpoint = toGraphQL(api);
      return resolvedEndpoint;
    }
  } catch {
    // Fall back to the app's default below, without caching it, so the next test retries.
  }
  return toGraphQL("/api");
}

/**
 * Creates test data through the GraphQL API, which is much faster and steadier than
 * clicking through the UI, and deletes everything it created when the test ends.
 */
export class E2EApi {
  private readonly cleanups: { label: string; run: () => Promise<void> }[] = [];

  private constructor(
    private readonly request: APIRequestContext,
    private readonly endpoint: string,
    private readonly token: string,
  ) {}

  static async create(
    request: APIRequestContext,
    baseURL: string,
    storageState: unknown,
  ): Promise<E2EApi> {
    return new E2EApi(
      request,
      await resolveEndpoint(request, baseURL),
      readAccessToken(storageState),
    );
  }

  async gql<T>(query: string, variables: Record<string, unknown> = {}): Promise<T> {
    const resp = await this.post(query, variables);
    const text = await resp.text();
    let body: { data?: T; errors?: unknown[] };
    try {
      body = JSON.parse(text);
    } catch {
      throw new Error(`GraphQL request failed (${resp.status()}): ${text.slice(0, 300)}`);
    }
    if (!resp.ok() || body.errors?.length || !body.data) {
      throw new Error(`GraphQL error: ${JSON.stringify(body.errors ?? body)}`);
    }
    return body.data;
  }

  /**
   * Posts a GraphQL request. The test environment's load balancer rate-limits with 429
   * responses, and setup and cleanup send requests in bursts, so a 429 is retried after the
   * Retry-After delay, or with backoff when there is none (about a minute in all).
   */
  private async post(query: string, variables: Record<string, unknown>) {
    for (let attempt = 0; ; attempt++) {
      const resp = await this.request.post(this.endpoint, {
        data: { query, variables },
        headers: { Authorization: `Bearer ${this.token}`, "Content-Type": "application/json" },
      });
      if (resp.status() !== 429 || attempt >= RATE_LIMIT_RETRIES) return resp;
      const retryAfter = Number(resp.headers()["retry-after"]);
      const delayMs =
        Number.isFinite(retryAfter) && retryAfter > 0
          ? retryAfter * 1000
          : Math.min(2_000 * 2 ** attempt, 20_000);
      await sleep(delayMs);
    }
  }

  async personalWorkspaceId(): Promise<string> {
    const { me } = await this.gql<{ me: { myWorkspaceId: string } }>(
      `query E2EMe { me { myWorkspaceId } }`,
    );
    return me.myWorkspaceId;
  }

  async createWorkspace(name = `e2e workspace ${getId()}`): Promise<string> {
    const { createWorkspace } = await this.gql<{ createWorkspace: { workspace: { id: string } } }>(
      `mutation E2ECreateWorkspace($name: String!) {
        createWorkspace(input: { name: $name }) { workspace { id } }
      }`,
      { name },
    );
    const id = createWorkspace.workspace.id;
    this.cleanups.push({ label: `workspace ${id}`, run: () => this.deleteWorkspace(id) });
    return id;
  }

  /** A workspace to create projects in through the UI, chosen as `setupProject` chooses one. */
  async setupWorkspace(): Promise<string> {
    return parseConfigBoolean(config.disableWorkspaceUi)
      ? this.personalWorkspaceId()
      : this.createWorkspace();
  }

  async createProject(workspaceId: string, name = getId()): Promise<string> {
    // The UI fills the alias with the name; a longer one avoids clashes with leftovers.
    // The name part is shortened, never the random suffix, so long names stay unique too.
    const slug = name
      .toLowerCase()
      .replace(/[^a-z0-9_-]/g, "-")
      .slice(0, 20);
    const alias = `e2e-${slug}-${getId()}`.slice(0, 32);
    const { createProject } = await this.gql<{ createProject: { project: { id: string } } }>(
      `mutation E2ECreateProject($workspaceId: ID!, $name: String!, $alias: String!) {
        createProject(input: {
          workspaceId: $workspaceId, name: $name, alias: $alias,
          description: "", license: "", visibility: PUBLIC
        }) { project { id } }
      }`,
      { workspaceId, name, alias },
    );
    const id = createProject.project.id;
    this.cleanups.push({ label: `project ${id}`, run: () => this.deleteProject(id) });
    return id;
  }

  async createModel(projectId: string, name = DEFAULT_MODEL_NAME, key?: string): Promise<string> {
    // Same key the UI derives from the name.
    const modelKey = key ?? name.replaceAll(" ", "-").toLowerCase();
    const { createModel } = await this.gql<{ createModel: { model: { id: string } } }>(
      `mutation E2ECreateModel($projectId: ID!, $name: String!, $key: String!) {
        createModel(input: { projectId: $projectId, name: $name, key: $key }) { model { id } }
      }`,
      { projectId, name, key: modelKey },
    );
    // Deleted with its project.
    return createModel.model.id;
  }

  /**
   * Creates a project, retrying while the server still refuses it ("operation denied"): right
   * after a workspace is created, the test environment can take a moment to grant access to it.
   */
  private async createProjectWhenAllowed(workspaceId: string, name: string): Promise<string> {
    for (let attempt = 0; ; attempt++) {
      try {
        return await this.createProject(workspaceId, name);
      } catch (error) {
        if (!String(error).includes("operation denied") || attempt >= 5) throw error;
        await sleep(1_000 * (attempt + 1));
      }
    }
  }

  /** Creates a workspace (optional), a project and a model (optional) for one test. */
  async setupProject(options: ProjectSetupOptions = {}): Promise<E2EProject> {
    const workspace =
      options.workspace ?? (parseConfigBoolean(config.disableWorkspaceUi) ? "personal" : "new");
    const workspaceId =
      workspace === "personal"
        ? await this.personalWorkspaceId()
        : await this.createWorkspace(options.workspaceName);
    const projectName = options.projectName ?? getId();
    const projectId = await this.createProjectWhenAllowed(workspaceId, projectName);

    let modelId: string | undefined;
    if (options.model) {
      const model = options.model === true ? { name: DEFAULT_MODEL_NAME } : options.model;
      modelId = await this.createModel(projectId, model.name, model.key);
    }

    const project = `/workspace/${workspaceId}/project/${projectId}`;
    return {
      workspaceId,
      projectId,
      projectName,
      modelId,
      paths: {
        overview: project,
        asset: `${project}/asset`,
        schema: modelId ? `${project}/schema/${modelId}` : `${project}/schema`,
        content: modelId ? `${project}/content/${modelId}` : `${project}/content`,
      },
    };
  }

  /**
   * Deletes a project; its models and groups go first, since the server refuses otherwise.
   * A model or group that fails to delete doesn't stop the others or the project.
   */
  async deleteProject(projectId: string): Promise<void> {
    const failures: string[] = [];
    const attempt = async (label: string, run: () => Promise<unknown>) => {
      try {
        await run();
      } catch (error) {
        failures.push(`${label}: ${String(error).slice(0, 200)}`);
      }
    };

    // A failed listing is recorded too, and the project delete is still tried.
    const models = await this.gql<{ models: { nodes: ({ id: string } | null)[] } }>(
      `query E2EModels($projectId: ID!) {
        models(projectId: $projectId, pagination: { first: 100 }) { nodes { id } }
      }`,
      { projectId },
    ).then(
      data => data.models.nodes,
      error => (failures.push(`list models: ${String(error).slice(0, 200)}`), []),
    );
    for (const model of models) {
      if (!model) continue;
      await attempt(`model ${model.id}`, () =>
        this.gql(
          `mutation E2EDeleteModel($id: ID!) { deleteModel(input: { modelId: $id }) { modelId } }`,
          { id: model.id },
        ),
      );
    }

    const groups = await this.gql<{ groups: ({ id: string } | null)[] }>(
      `query E2EGroups($projectId: ID!) { groups(projectId: $projectId) { id } }`,
      { projectId },
    ).then(
      data => data.groups,
      error => (failures.push(`list groups: ${String(error).slice(0, 200)}`), []),
    );
    for (const group of groups) {
      if (!group) continue;
      await attempt(`group ${group.id}`, () =>
        this.gql(
          `mutation E2EDeleteGroup($id: ID!) { deleteGroup(input: { groupId: $id }) { groupId } }`,
          { id: group.id },
        ),
      );
    }

    await attempt(`project ${projectId}`, () =>
      this.gql(
        `mutation E2EDeleteProject($id: ID!) { deleteProject(input: { projectId: $id }) { projectId } }`,
        { id: projectId },
      ),
    );
    if (failures.length) throw new Error(failures.join("; "));
  }

  async deleteWorkspace(workspaceId: string): Promise<void> {
    await this.gql(
      `mutation E2EDeleteWorkspace($id: ID!) {
        deleteWorkspace(input: { workspaceId: $id }) { workspaceId }
      }`,
      { id: workspaceId },
    );
  }

  /**
   * Deletes everything this instance created, newest first. A test may already have
   * deleted something itself, so a failure is logged and returned rather than thrown.
   */
  async cleanup(): Promise<string[]> {
    const failures: string[] = [];
    while (this.cleanups.length) {
      const item = this.cleanups.pop();
      if (!item) break;
      try {
        await item.run();
      } catch (error) {
        const failure = `${item.label}: ${String(error).slice(0, 300)}`;
        console.warn(`[E2E] cleanup of ${failure}`);
        failures.push(failure);
      }
    }
    return failures;
  }
}
