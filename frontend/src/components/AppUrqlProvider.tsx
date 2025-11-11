"use client";
import { cacheExchange } from "@urql/exchange-graphcache";
import { relayPagination } from "@urql/exchange-graphcache/extras";
import {
  createClient,
  fetchExchange,
  ssrExchange,
  subscriptionExchange,
  UrqlProvider,
} from "@urql/next";
import { createClient as createWSClient } from "graphql-ws";
import { PropsWithChildren, useMemo } from "react";

import { DeleteTaskPayload } from "@/gql/graphql";
import { DeepPartial } from "@/lib/utilityType";

export const AppUrqlProvider = ({ children }: PropsWithChildren) => {
  const [client, ssr] = useMemo(() => {
    const isClient = typeof window !== "undefined";
    const ssr = ssrExchange({ isClient });
    const wsClient = createWSClient({
      url: process.env.NEXT_PUBLIC_GRAPHQL_WS_ENDPOINT!,
    });
    const client = createClient({
      url: process.env.NEXT_PUBLIC_GRAPHQL_ENDPOINT!,
      exchanges: [
        cacheExchange({
          resolvers: {
            Query: {
              tasks: relayPagination({ mergeMode: "outwards" }),
            },
          },
          updates: {
            Mutation: {
              deleteTask: (
                result: { deleteTask: DeepPartial<DeleteTaskPayload> },
                _args,
                cache,
                _info
              ) => {
                const deletedId = result.deleteTask?.deletedTaskID;
                if (!deletedId) return;
                cache.invalidate({ __typename: "Task", id: deletedId });
              },
            },
            Subscription: {
              taskDeleted: (
                result: { taskDeleted: string },
                _args,
                cache,
                _info
              ) => {
                cache.invalidate({
                  __typename: "Task",
                  id: result.taskDeleted,
                });
              },
            },
          },
        }),
        ssr,
        fetchExchange,
        subscriptionExchange({
          forwardSubscription: (request) => {
            const payload = { ...request, query: request.query || "" };
            return {
              subscribe: (sink) => {
                const unsubscribe = wsClient.subscribe(payload, sink);
                return { unsubscribe };
              },
            };
          },
        }),
      ],
      suspense: true,
    });

    return [client, ssr];
  }, []);

  return (
    <UrqlProvider client={client} ssr={ssr}>
      {children}
    </UrqlProvider>
  );
};
