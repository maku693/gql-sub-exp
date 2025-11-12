"use client";
import { HttpLink } from "@apollo/client";
import { ApolloLink } from "@apollo/client";
import { GraphQLWsLink } from "@apollo/client/link/subscriptions";
import { relayStylePagination } from "@apollo/client/utilities";
import {
  ApolloClient,
  ApolloNextAppProvider,
  InMemoryCache,
} from "@apollo/client-integration-nextjs";
import { OperationTypeNode } from "graphql";
import { createClient } from "graphql-ws";
import { PropsWithChildren } from "react";

function makeClient() {
  const httpLink = new HttpLink({
    uri: process.env.NEXT_PUBLIC_GRAPHQL_ENDPOINT!,
  });

  const wsLink = new GraphQLWsLink(
    createClient({
      url: process.env.NEXT_PUBLIC_GRAPHQL_WS_ENDPOINT!,
    })
  );

  const link = ApolloLink.split(
    ({ operationType }) => {
      return operationType === OperationTypeNode.SUBSCRIPTION;
    },
    wsLink,
    httpLink
  );

  return new ApolloClient({
    dataMasking: true,
    cache: new InMemoryCache({
      typePolicies: {
        Query: {
          fields: {
            tasks: relayStylePagination(),
          },
        },
      },
    }),
    link,
  });
}

export const ApolloWrapper = ({ children }: PropsWithChildren) => {
  return (
    <ApolloNextAppProvider makeClient={makeClient}>
      {children}
    </ApolloNextAppProvider>
  );
};
