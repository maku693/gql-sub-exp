"use client";
import { cacheExchange } from "@urql/exchange-graphcache";
import { relayPagination } from "@urql/exchange-graphcache/extras";
import {
  createClient,
  fetchExchange,
  ssrExchange,
  UrqlProvider,
} from "@urql/next";
import { PropsWithChildren, useMemo } from "react";

import { DeleteTaskPayload } from "@/gql/graphql";
import { DeepPartial } from "@/lib/utilityType";

export const AppUrqlProvider = ({ children }: PropsWithChildren) => {
  const [client, ssr] = useMemo(() => {
    const isClient = typeof window !== "undefined";
    const ssr = ssrExchange({ isClient });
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
          },
        }),
        ssr,
        fetchExchange,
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
