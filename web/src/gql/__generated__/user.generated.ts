/** Internal type. DO NOT USE DIRECTLY. */
type Exact<T extends { [key: string]: unknown }> = { [K in keyof T]: T[K] };
/** Internal type. DO NOT USE DIRECTLY. */
export type Incremental<T> =
  T | { [P in keyof T]?: P extends " $fragmentName" | "__typename" ? T[P] : never };
import * as Types from "./graphql.generated";

import { TypedDocumentNode as DocumentNode } from "@graphql-typed-document-node/core";
export type IntegrationType = "Private" | "Public";

export type Role = "MAINTAINER" | "OWNER" | "READER" | "WRITER";

export type Theme = "DARK" | "DEFAULT" | "LIGHT";

export type GetMeQueryVariables = Exact<{ [key: string]: never }>;

export type GetMeQuery = {
  me: {
    __typename: "Me";
    id: string;
    name: string;
    email: string;
    lang: string;
    profilePictureUrl: string | null;
    auths: Array<string>;
    myWorkspace: { __typename: "Workspace"; id: string; name: string; alias: string | null } | null;
    workspaces: Array<{
      __typename: "Workspace";
      id: string;
      name: string;
      alias: string | null;
      members: Array<
        | {
            __typename: "WorkspaceIntegrationMember";
            integrationId: string;
            role: Types.Role;
            active: boolean;
            invitedById: string;
            integration: {
              __typename: "Integration";
              id: string;
              name: string;
              description: string | null;
              logoUrl: string | null;
              iType: Types.IntegrationType;
              developerId: string;
              createdAt: Date;
              updatedAt: Date;
              developer: { __typename: "User"; id: string; name: string };
              config: {
                __typename: "IntegrationConfig";
                token: string;
                webhooks: Array<{
                  __typename: "Webhook";
                  id: string;
                  name: string;
                  url: string;
                  active: boolean;
                  secret: string;
                  createdAt: Date;
                  updatedAt: Date;
                  trigger: {
                    __typename: "WebhookTrigger";
                    onItemCreate: boolean | null;
                    onItemUpdate: boolean | null;
                    onItemDelete: boolean | null;
                    onItemPublish: boolean | null;
                    onItemUnPublish: boolean | null;
                    onAssetUpload: boolean | null;
                    onAssetDecompress: boolean | null;
                    onAssetDelete: boolean | null;
                  };
                }>;
              } | null;
            } | null;
            invitedBy: { __typename: "User"; id: string; name: string } | null;
          }
        | {
            __typename: "WorkspaceUserMember";
            userId: string;
            role: Types.Role;
            user: { __typename: "User"; id: string; name: string } | null;
          }
      >;
    }>;
    integrations: Array<{
      __typename: "Integration";
      id: string;
      name: string;
      description: string | null;
      logoUrl: string | null;
      iType: Types.IntegrationType;
      developerId: string;
      createdAt: Date;
      updatedAt: Date;
      developer: { __typename: "User"; id: string; name: string };
      config: {
        __typename: "IntegrationConfig";
        token: string;
        webhooks: Array<{
          __typename: "Webhook";
          id: string;
          name: string;
          url: string;
          active: boolean;
          secret: string;
          createdAt: Date;
          updatedAt: Date;
          trigger: {
            __typename: "WebhookTrigger";
            onItemCreate: boolean | null;
            onItemUpdate: boolean | null;
            onItemDelete: boolean | null;
            onItemPublish: boolean | null;
            onItemUnPublish: boolean | null;
            onAssetUpload: boolean | null;
            onAssetDecompress: boolean | null;
            onAssetDelete: boolean | null;
          };
        }>;
      } | null;
    }>;
  } | null;
};

export type GetProfileQueryVariables = Exact<{ [key: string]: never }>;

export type GetProfileQuery = {
  me: {
    __typename: "Me";
    id: string;
    name: string;
    email: string;
    lang: string;
    theme: Types.Theme;
    auths: Array<string>;
    myWorkspace: { __typename: "Workspace"; id: string; name: string; alias: string | null } | null;
  } | null;
};

export type GetLanguageQueryVariables = Exact<{ [key: string]: never }>;

export type GetLanguageQuery = { me: { __typename: "Me"; id: string; lang: string } | null };

export type GetThemeQueryVariables = Exact<{ [key: string]: never }>;

export type GetThemeQuery = { me: { __typename: "Me"; id: string; theme: Types.Theme } | null };

export const GetMeDocument = {
  kind: "Document",
  definitions: [
    {
      kind: "OperationDefinition",
      operation: "query",
      name: { kind: "Name", value: "GetMe" },
      selectionSet: {
        kind: "SelectionSet",
        selections: [
          {
            kind: "Field",
            name: { kind: "Name", value: "me" },
            selectionSet: {
              kind: "SelectionSet",
              selections: [
                { kind: "Field", name: { kind: "Name", value: "id" } },
                { kind: "Field", name: { kind: "Name", value: "name" } },
                { kind: "Field", name: { kind: "Name", value: "email" } },
                { kind: "Field", name: { kind: "Name", value: "lang" } },
                { kind: "Field", name: { kind: "Name", value: "profilePictureUrl" } },
                {
                  kind: "Field",
                  name: { kind: "Name", value: "myWorkspace" },
                  selectionSet: {
                    kind: "SelectionSet",
                    selections: [
                      { kind: "Field", name: { kind: "Name", value: "id" } },
                      { kind: "Field", name: { kind: "Name", value: "name" } },
                      { kind: "Field", name: { kind: "Name", value: "alias" } },
                    ],
                  },
                },
                {
                  kind: "Field",
                  name: { kind: "Name", value: "workspaces" },
                  selectionSet: {
                    kind: "SelectionSet",
                    selections: [
                      { kind: "Field", name: { kind: "Name", value: "id" } },
                      { kind: "Field", name: { kind: "Name", value: "name" } },
                      { kind: "Field", name: { kind: "Name", value: "alias" } },
                      {
                        kind: "Field",
                        name: { kind: "Name", value: "members" },
                        selectionSet: {
                          kind: "SelectionSet",
                          selections: [
                            {
                              kind: "InlineFragment",
                              typeCondition: {
                                kind: "NamedType",
                                name: { kind: "Name", value: "WorkspaceUserMember" },
                              },
                              selectionSet: {
                                kind: "SelectionSet",
                                selections: [
                                  {
                                    kind: "Field",
                                    name: { kind: "Name", value: "user" },
                                    selectionSet: {
                                      kind: "SelectionSet",
                                      selections: [
                                        { kind: "Field", name: { kind: "Name", value: "id" } },
                                        { kind: "Field", name: { kind: "Name", value: "name" } },
                                      ],
                                    },
                                  },
                                  { kind: "Field", name: { kind: "Name", value: "userId" } },
                                  { kind: "Field", name: { kind: "Name", value: "role" } },
                                ],
                              },
                            },
                            {
                              kind: "InlineFragment",
                              typeCondition: {
                                kind: "NamedType",
                                name: { kind: "Name", value: "WorkspaceIntegrationMember" },
                              },
                              selectionSet: {
                                kind: "SelectionSet",
                                selections: [
                                  { kind: "Field", name: { kind: "Name", value: "integrationId" } },
                                  {
                                    kind: "Field",
                                    name: { kind: "Name", value: "integration" },
                                    selectionSet: {
                                      kind: "SelectionSet",
                                      selections: [
                                        {
                                          kind: "FragmentSpread",
                                          name: { kind: "Name", value: "integrationFragment" },
                                        },
                                      ],
                                    },
                                  },
                                  { kind: "Field", name: { kind: "Name", value: "role" } },
                                  { kind: "Field", name: { kind: "Name", value: "active" } },
                                  {
                                    kind: "Field",
                                    name: { kind: "Name", value: "invitedBy" },
                                    selectionSet: {
                                      kind: "SelectionSet",
                                      selections: [
                                        { kind: "Field", name: { kind: "Name", value: "id" } },
                                        { kind: "Field", name: { kind: "Name", value: "name" } },
                                      ],
                                    },
                                  },
                                  { kind: "Field", name: { kind: "Name", value: "invitedById" } },
                                ],
                              },
                            },
                          ],
                        },
                      },
                    ],
                  },
                },
                { kind: "Field", name: { kind: "Name", value: "auths" } },
                {
                  kind: "Field",
                  name: { kind: "Name", value: "integrations" },
                  selectionSet: {
                    kind: "SelectionSet",
                    selections: [
                      {
                        kind: "FragmentSpread",
                        name: { kind: "Name", value: "integrationFragment" },
                      },
                    ],
                  },
                },
              ],
            },
          },
        ],
      },
    },
    {
      kind: "FragmentDefinition",
      name: { kind: "Name", value: "integrationFragment" },
      typeCondition: { kind: "NamedType", name: { kind: "Name", value: "Integration" } },
      selectionSet: {
        kind: "SelectionSet",
        selections: [
          { kind: "Field", name: { kind: "Name", value: "id" } },
          { kind: "Field", name: { kind: "Name", value: "name" } },
          { kind: "Field", name: { kind: "Name", value: "description" } },
          { kind: "Field", name: { kind: "Name", value: "logoUrl" } },
          { kind: "Field", name: { kind: "Name", value: "iType" } },
          { kind: "Field", name: { kind: "Name", value: "developerId" } },
          {
            kind: "Field",
            name: { kind: "Name", value: "developer" },
            selectionSet: {
              kind: "SelectionSet",
              selections: [
                { kind: "Field", name: { kind: "Name", value: "id" } },
                { kind: "Field", name: { kind: "Name", value: "name" } },
              ],
            },
          },
          {
            kind: "Field",
            name: { kind: "Name", value: "config" },
            selectionSet: {
              kind: "SelectionSet",
              selections: [
                { kind: "Field", name: { kind: "Name", value: "token" } },
                {
                  kind: "Field",
                  name: { kind: "Name", value: "webhooks" },
                  selectionSet: {
                    kind: "SelectionSet",
                    selections: [
                      { kind: "Field", name: { kind: "Name", value: "id" } },
                      { kind: "Field", name: { kind: "Name", value: "name" } },
                      { kind: "Field", name: { kind: "Name", value: "url" } },
                      { kind: "Field", name: { kind: "Name", value: "active" } },
                      { kind: "Field", name: { kind: "Name", value: "secret" } },
                      {
                        kind: "Field",
                        name: { kind: "Name", value: "trigger" },
                        selectionSet: {
                          kind: "SelectionSet",
                          selections: [
                            { kind: "Field", name: { kind: "Name", value: "onItemCreate" } },
                            { kind: "Field", name: { kind: "Name", value: "onItemUpdate" } },
                            { kind: "Field", name: { kind: "Name", value: "onItemDelete" } },
                            { kind: "Field", name: { kind: "Name", value: "onItemPublish" } },
                            { kind: "Field", name: { kind: "Name", value: "onItemUnPublish" } },
                            { kind: "Field", name: { kind: "Name", value: "onAssetUpload" } },
                            { kind: "Field", name: { kind: "Name", value: "onAssetDecompress" } },
                            { kind: "Field", name: { kind: "Name", value: "onAssetDelete" } },
                          ],
                        },
                      },
                      { kind: "Field", name: { kind: "Name", value: "createdAt" } },
                      { kind: "Field", name: { kind: "Name", value: "updatedAt" } },
                    ],
                  },
                },
              ],
            },
          },
          { kind: "Field", name: { kind: "Name", value: "createdAt" } },
          { kind: "Field", name: { kind: "Name", value: "updatedAt" } },
        ],
      },
    },
  ],
} as unknown as DocumentNode<GetMeQuery, GetMeQueryVariables>;
export const GetProfileDocument = {
  kind: "Document",
  definitions: [
    {
      kind: "OperationDefinition",
      operation: "query",
      name: { kind: "Name", value: "GetProfile" },
      selectionSet: {
        kind: "SelectionSet",
        selections: [
          {
            kind: "Field",
            name: { kind: "Name", value: "me" },
            selectionSet: {
              kind: "SelectionSet",
              selections: [
                { kind: "Field", name: { kind: "Name", value: "id" } },
                { kind: "Field", name: { kind: "Name", value: "name" } },
                { kind: "Field", name: { kind: "Name", value: "email" } },
                { kind: "Field", name: { kind: "Name", value: "lang" } },
                { kind: "Field", name: { kind: "Name", value: "theme" } },
                {
                  kind: "Field",
                  name: { kind: "Name", value: "myWorkspace" },
                  selectionSet: {
                    kind: "SelectionSet",
                    selections: [
                      { kind: "Field", name: { kind: "Name", value: "id" } },
                      { kind: "Field", name: { kind: "Name", value: "name" } },
                      { kind: "Field", name: { kind: "Name", value: "alias" } },
                    ],
                  },
                },
                { kind: "Field", name: { kind: "Name", value: "auths" } },
              ],
            },
          },
        ],
      },
    },
  ],
} as unknown as DocumentNode<GetProfileQuery, GetProfileQueryVariables>;
export const GetLanguageDocument = {
  kind: "Document",
  definitions: [
    {
      kind: "OperationDefinition",
      operation: "query",
      name: { kind: "Name", value: "GetLanguage" },
      selectionSet: {
        kind: "SelectionSet",
        selections: [
          {
            kind: "Field",
            name: { kind: "Name", value: "me" },
            selectionSet: {
              kind: "SelectionSet",
              selections: [
                { kind: "Field", name: { kind: "Name", value: "id" } },
                { kind: "Field", name: { kind: "Name", value: "lang" } },
              ],
            },
          },
        ],
      },
    },
  ],
} as unknown as DocumentNode<GetLanguageQuery, GetLanguageQueryVariables>;
export const GetThemeDocument = {
  kind: "Document",
  definitions: [
    {
      kind: "OperationDefinition",
      operation: "query",
      name: { kind: "Name", value: "GetTheme" },
      selectionSet: {
        kind: "SelectionSet",
        selections: [
          {
            kind: "Field",
            name: { kind: "Name", value: "me" },
            selectionSet: {
              kind: "SelectionSet",
              selections: [
                { kind: "Field", name: { kind: "Name", value: "id" } },
                { kind: "Field", name: { kind: "Name", value: "theme" } },
              ],
            },
          },
        ],
      },
    },
  ],
} as unknown as DocumentNode<GetThemeQuery, GetThemeQueryVariables>;
