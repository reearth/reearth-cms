import { z } from "zod";

import type { SortBy } from "@reearth-cms/components/molecules/Workspace/types";

// eslint-disable-next-line @typescript-eslint/no-extraneous-class
export abstract class ProjectListSearchParams {
  public static readonly INITIAL_PAGE = 1;
  public static readonly INITIAL_PAGE_SIZE = 10;
  // offset pagination is capped at 100 by the server
  public static readonly MAX_PAGE_SIZE = 100;
  public static readonly INITIAL_SORT: SortBy = "updatedat";
  public static readonly INITIAL_KEYWORD = "";

  // keys are the URL search param names; each field falls back on its own so one bad value
  // doesn't reset the others
  public static readonly SCHEMA = z.object({
    keyword: z.string().catch(ProjectListSearchParams.INITIAL_KEYWORD),
    sort: z
      .enum(["updatedat", "id", "name"] satisfies SortBy[])
      .catch(ProjectListSearchParams.INITIAL_SORT),
    page: z.coerce.number().int().positive().catch(ProjectListSearchParams.INITIAL_PAGE),
    pageSize: z.coerce
      .number()
      .int()
      .positive()
      .max(ProjectListSearchParams.MAX_PAGE_SIZE)
      .catch(ProjectListSearchParams.INITIAL_PAGE_SIZE),
  });

  public static parse(searchParams: URLSearchParams): ProjectListParams {
    return ProjectListSearchParams.SCHEMA.parse(Object.fromEntries(searchParams));
  }

  // defaults are dropped so the plain /workspace/:id URL stays the first page
  public static merge(prev: URLSearchParams, next: Partial<ProjectListParams>): URLSearchParams {
    const defaults = ProjectListSearchParams.SCHEMA.parse({});
    const params = new URLSearchParams(prev);
    (Object.keys(next) as (keyof ProjectListParams)[]).forEach(key => {
      const value = next[key];
      if (value === undefined || value === defaults[key]) {
        params.delete(key);
      } else {
        params.set(key, String(value));
      }
    });
    return params;
  }
}

export type ProjectListParams = z.infer<typeof ProjectListSearchParams.SCHEMA>;
