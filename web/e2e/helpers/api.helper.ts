import type { Page } from "@reearth-cms/e2e/fixtures/test";

/** Sends one GraphQL operation as the logged-in user and returns its `data`. */
export type GraphQLClient = <T = unknown>(
  query: string,
  variables: Record<string, unknown>,
) => Promise<T>;

/**
 * Returns a GraphQL client that reuses the app's own endpoint and Authorization header,
 * captured by reloading the current page. Use it to set up or clean up data without
 * driving the UI.
 */
export async function createGraphQLClient(page: Page): Promise<GraphQLClient> {
  const appRequest = page.waitForRequest(
    req =>
      req.method() === "POST" && req.url().includes("/graphql") && !!req.headers()["authorization"],
    { timeout: 30_000 },
  );
  await page.reload({ waitUntil: "domcontentloaded" });
  const captured = await appRequest;
  const endpoint = captured.url();
  const authorization = captured.headers()["authorization"];

  return async <T>(query: string, variables: Record<string, unknown>): Promise<T> => {
    const resp = await page.request.post(endpoint, {
      data: { query, variables },
      headers: { Authorization: authorization, "Content-Type": "application/json" },
    });
    const operation = query.match(/(?:query|mutation)\s+(\w+)/)?.[1] ?? "anonymous operation";
    const text = await resp.text();
    let body: { data?: T; errors?: unknown };
    try {
      body = JSON.parse(text);
    } catch {
      // e.g. an HTML error page from a proxy while the server is unavailable. Not retried:
      // the request may still have taken effect, and repeating a mutation could duplicate data.
      throw new Error(
        `GraphQL ${operation}: HTTP ${resp.status()} returned non-JSON (${resp.headers()["content-type"] ?? "no content-type"}): ${text.slice(0, 200)}`,
      );
    }
    if (!resp.ok() || body.errors) {
      throw new Error(
        `GraphQL ${operation}: HTTP ${resp.status()}: ${JSON.stringify(body.errors ?? body)}`,
      );
    }
    return body.data as T;
  };
}

/** Deletes a project's models and groups: the server refuses to delete a project that has any. */
export async function purgeProject(gql: GraphQLClient, projectId: string): Promise<void> {
  const { models } = await gql<{ models: { nodes: ({ id: string } | null)[] } }>(
    `query E2EModels($projectId: ID!) {
      models(projectId: $projectId, pagination: { first: 100 }) { nodes { id } }
    }`,
    { projectId },
  );
  for (const model of models.nodes) {
    if (!model) continue;
    await gql(
      `mutation E2EDeleteModel($id: ID!) { deleteModel(input: { modelId: $id }) { modelId } }`,
      { id: model.id },
    );
  }

  const { groups } = await gql<{ groups: ({ id: string } | null)[] }>(
    `query E2EGroups($projectId: ID!) { groups(projectId: $projectId) { id } }`,
    { projectId },
  );
  for (const group of groups) {
    if (!group) continue;
    await gql(
      `mutation E2EDeleteGroup($id: ID!) { deleteGroup(input: { groupId: $id }) { groupId } }`,
      { id: group.id },
    );
  }
}

/** Deletes a project together with its models and groups. */
export async function deleteProject(gql: GraphQLClient, projectId: string): Promise<void> {
  await purgeProject(gql, projectId);
  await gql(
    `mutation E2EDeleteProject($projectId: ID!) {
      deleteProject(input: { projectId: $projectId }) { projectId }
    }`,
    { projectId },
  );
}

/**
 * Deletes a workspace together with its projects: the server refuses while it has any.
 * Refuses a personal workspace, and any workspace the user does not belong to: deleting the
 * projects of the wrong workspace would destroy data that other tests and people rely on.
 */
export async function deleteWorkspace(gql: GraphQLClient, workspaceId: string): Promise<void> {
  const { me } = await gql<{ me: { workspaces: { id: string; personal: boolean }[] } }>(
    `query E2EMyWorkspaces { me { workspaces { id personal } } }`,
    {},
  );
  const workspace = me.workspaces.find(({ id }) => id === workspaceId);
  if (!workspace) throw new Error(`refusing to delete workspace ${workspaceId}: not found`);
  if (workspace.personal) {
    throw new Error(`refusing to delete workspace ${workspaceId}: it is the personal workspace`);
  }

  const { projects } = await gql<{ projects: { nodes: ({ id: string } | null)[] } }>(
    `query E2EProjects($workspaceId: ID!) {
      projects(workspaceId: $workspaceId, pagination: { first: 100 }) { nodes { id } }
    }`,
    { workspaceId },
  );
  for (const project of projects.nodes) {
    if (project) await deleteProject(gql, project.id);
  }
  await gql(
    `mutation E2EDeleteWorkspace($workspaceId: ID!) {
      deleteWorkspace(input: { workspaceId: $workspaceId }) { workspaceId }
    }`,
    { workspaceId },
  );
}
