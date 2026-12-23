import { ApolloLink } from "@apollo/client";
import { from, map, mergeMap } from "rxjs";

import type { GetMeQuery } from "@reearth-cms/gql/__generated__/user.generated";

import { FakeSaasUtils } from "./utils";
import type { FakeUser } from "./utils";

// Dev-only: loaded through a dynamic import behind `import.meta.env.DEV` in `config/index.ts`, so
// `vite build` leaves it out of the bundle.
// eslint-disable-next-line @typescript-eslint/no-extraneous-class
export abstract class FakeSaas {
  private static readonly SAAS_LINK_PLACEHOLDERS = {
    dashboardBaseUrl: "https://dashboard.example.com",
    visualizerBaseUrl: "https://visualizer.example.com",
    flowBaseUrl: "https://flow.example.com",
  };

  public static enable(): void {
    const config = window.REEARTH_CONFIG;
    if (!config) return;

    config.dashboardBaseUrl ??= FakeSaas.SAAS_LINK_PLACEHOLDERS.dashboardBaseUrl;
    config.visualizerBaseUrl ??= FakeSaas.SAAS_LINK_PLACEHOLDERS.visualizerBaseUrl;
    config.flowBaseUrl ??= FakeSaas.SAAS_LINK_PLACEHOLDERS.flowBaseUrl;
    window.REEARTH_FAKE_SAAS_LINK = FakeSaas.createLink();
    console.warn(
      "[fake SaaS] Fake workspaces, roles and creators are on (REEARTH_CMS_FAKE_SAAS). The data you see is not real.",
    );
  }

  public static createLink(): ApolloLink {
    let realWorkspaceId: string | undefined;
    let me: FakeUser | undefined;
    let markReady: () => void = () => undefined;
    // A page opened on a fake workspace URL can query it before GetMe has told us the real ID.
    const ready = new Promise<void>(resolve => {
      markReady = resolve;
    });

    return new ApolloLink((operation, forward) => {
      const run = () => {
        if (realWorkspaceId) {
          operation.variables = FakeSaasUtils.toRealVariables(operation.variables, realWorkspaceId);
        }
        return forward(operation).pipe(
          map(result => {
            if (!result.data) return result;

            if (operation.operationName === "GetMe") {
              const data = result.data as GetMeQuery;
              if (data.me) {
                realWorkspaceId = data.me.myWorkspace?.id;
                me = { __typename: "User", id: data.me.id, name: data.me.name };
                markReady();
              }
              return { ...result, data: FakeSaasUtils.addFakeWorkspaces(data) };
            }

            const fakeWorkspace = FakeSaasUtils.findFakeWorkspace(
              FakeSaasUtils.workspaceIdFromPath(window.location.pathname),
            );
            if (!fakeWorkspace || !realWorkspaceId || !me) return result;
            return {
              ...result,
              data: FakeSaasUtils.toFakeResult(
                result.data,
                realWorkspaceId,
                fakeWorkspace,
                me,
              ) as typeof result.data,
            };
          }),
        );
      };

      if (realWorkspaceId || !FakeSaasUtils.hasFakeWorkspaceId(operation.variables)) return run();
      return from(ready).pipe(mergeMap(run));
    });
  }
}
