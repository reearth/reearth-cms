import { gql } from "@apollo/client";

import { integrationFragment } from "@reearth-cms/gql/fragments";

export const GET_ME = gql`
  query GetMe {
    me {
      id
      name
      email
      lang
      profilePictureUrl
      myWorkspace {
        id
        name
        alias
      }
      workspaces {
        id
        name
        alias
        members {
          ... on WorkspaceUserMember {
            user {
              id
              name
            }
            userId
            role
          }
          ... on WorkspaceIntegrationMember {
            integrationId
            integration {
              ...integrationFragment
            }
            role
            active
            invitedBy {
              id
              name
            }
            invitedById
          }
        }
      }
      auths
      integrations {
        ...integrationFragment
      }
    }
  }
  ${integrationFragment}
`;

export const GET_PROFILE = gql`
  query GetProfile {
    me {
      id
      name
      email
      lang
      theme
      myWorkspace {
        id
        name
        alias
      }
      auths
    }
  }
`;

export const GET_LANGUAGE = gql`
  query GetLanguage {
    me {
      id
      lang
    }
  }
`;

export const GET_THEME = gql`
  query GetTheme {
    me {
      id
      theme
    }
  }
`;
