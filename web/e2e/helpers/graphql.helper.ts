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

const pendingGraphQL = new WeakMap<Page, Set<Request>>();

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
  if (pendingGraphQL.has(page)) return;
  const pending = new Set<Request>();
  pendingGraphQL.set(page, pending);
  page.on("request", request => {
    if (isTrackedGraphQL(request)) pending.add(request);
  });
  page.on("requestfinished", request => pending.delete(request));
  page.on("requestfailed", request => pending.delete(request));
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
  const pending = pendingGraphQL.get(page);
  if (!pending) throw new Error("GraphQL requests are not tracked on this page");
  const deadline = Date.now() + timeout;
  let quietSince = Date.now();
  for (;;) {
    if (pending.size > 0) quietSince = Date.now();
    else if (Date.now() - quietSince >= quietMs) return;
    if (Date.now() > deadline) {
      const names = [...pending].map(
        r => r.postData()?.match(/"operationName":"(\w+)"/)?.[1] ?? `${r.method()} ${r.url()}`,
      );
      throw new Error(`GraphQL requests still pending after ${timeout}ms: ${names.join(", ")}`);
    }
    await new Promise(resolve => setTimeout(resolve, 25));
  }
}
