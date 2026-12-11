import type { Page, Request, Response } from "@reearth-cms/e2e/fixtures/test";

/**
 * Waits for a GraphQL response while performing an action.
 * Ensures the API call completes before proceeding.
 */
export async function waitForGraphQL(
  page: Page,
  action: () => Promise<void>,
  options?: { timeout?: number },
): Promise<Response> {
  const [response] = await Promise.all([
    page.waitForResponse(
      resp => resp.url().includes("/graphql") && resp.request().method() === "POST",
      { timeout: options?.timeout ?? 30_000 },
    ),
    action(),
  ]);
  return response;
}

type GraphQLTracker = { pending: Set<Request>; lastActivity: number };

const graphQLTrackers = new WeakMap<Page, GraphQLTracker>();

function isTrackedGraphQL(request: Request): boolean {
  return (
    request.url().includes("/graphql") &&
    request.method() === "POST" &&
    // Subscriptions stream over a request that stays open; it never finishes.
    !(request.headers()["accept"] ?? "").includes("text/event-stream")
  );
}

/** Starts counting the page's in-flight GraphQL requests. The `page` fixture calls it. */
export function trackGraphQLRequests(page: Page): void {
  if (graphQLTrackers.has(page)) return;
  const tracker: GraphQLTracker = { pending: new Set<Request>(), lastActivity: Date.now() };
  graphQLTrackers.set(page, tracker);
  const { pending } = tracker;
  // Record every start and end, so a request that starts and ends between two polls still
  // restarts the quiet period.
  const settle = (request: Request) => {
    if (pending.delete(request)) tracker.lastActivity = Date.now();
  };
  page.on("request", request => {
    if (!isTrackedGraphQL(request)) return;
    pending.add(request);
    tracker.lastActivity = Date.now();
  });
  page.on("requestfinished", settle);
  page.on("requestfailed", settle);
  // When the page loads a new document, the old document's requests are dropped, but
  // Playwright doesn't always report them as finished or failed. Forget them once the new
  // document's response arrives, before the new document can send requests of its own.
  page.on("response", response => {
    const request = response.request();
    if (request.isNavigationRequest() && isMainFrame(page, request)) pending.clear();
  });
}

function isMainFrame(page: Page, request: Request): boolean {
  try {
    return request.frame() === page.mainFrame();
  } catch {
    return false; // Service worker requests have no frame.
  }
}

/**
 * Waits until the page has had no GraphQL request in flight for `quietMs`, so saves and the
 * reloads they trigger have finished before the test moves on. Unlike
 * waitForLoadState("networkidle"), it ignores map tiles and other assets, and the quiet period
 * is shorter.
 */
export async function waitForGraphQLIdle(
  page: Page,
  // 60s, the limit the replaced waitForLoadState("networkidle") calls had.
  { quietMs = 250, timeout = 60_000 }: { quietMs?: number; timeout?: number } = {},
): Promise<void> {
  const tracker = graphQLTrackers.get(page);
  if (!tracker) throw new Error("GraphQL requests are not tracked on this page");
  const { pending } = tracker;
  const deadline = Date.now() + timeout;
  const start = Date.now();
  for (;;) {
    const quietSince = Math.max(start, tracker.lastActivity);
    if (pending.size === 0 && Date.now() - quietSince >= quietMs) return;
    if (Date.now() > deadline) {
      const names = [...pending].map(
        r => r.postData()?.match(/"operationName":"(\w+)"/)?.[1] ?? `${r.method()} ${r.url()}`,
      );
      throw new Error(`GraphQL requests still pending after ${timeout}ms: ${names.join(", ")}`);
    }
    await new Promise(resolve => setTimeout(resolve, 25));
  }
}
