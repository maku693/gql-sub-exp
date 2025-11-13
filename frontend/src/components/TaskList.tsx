"use client";
import { FragmentType } from "@apollo/client";
import {
  useMutation,
  useSubscription,
  useSuspenseQuery,
} from "@apollo/client/react";
import { Button, Flex, Separator, Text } from "@radix-ui/themes";
import { Fragment, useState, useTransition } from "react";

import { DocumentType, graphql } from "@/gql";

import { TaskListItem } from "./TaskListItem";
import {
  UpdateTaskTitleModal,
  UpdateTaskTitleModalTaskFragment,
} from "./UpdateTaskTitleModal";

const query = graphql(`
  query TaskList_Tasks(
    $first: Int
    $after: String
    $last: Int
    $before: String
  ) {
    tasks(first: $first, after: $after, last: $last, before: $before) {
      edges {
        node {
          id
          ...TaskListItem_Task
          ...UpdateTaskTitleModal_Task
        }
      }
      pageInfo {
        startCursor
        endCursor
        hasNextPage
      }
    }
  }
`);

const deleteTaskMutation = graphql(`
  mutation TaskList_DeleteTask($id: ID!) {
    deleteTask(input: { id: $id }) {
      deletedTaskID
    }
  }
`);

const taskCreatedSubscription = graphql(`
  subscription TaskList_TaskCreated {
    taskCreated {
      ...TaskListItem_Task
    }
  }
`);

const taskUpdatedSubscription = graphql(`
  subscription TaskList_TaskUpdated {
    taskUpdated {
      ...TaskListItem_Task
    }
  }
`);

const taskDeletedSubscription = graphql(`
  subscription TaskList_TaskDeleted {
    taskDeleted
  }
`);

export const TaskList = () => {
  const [loading, startTransition] = useTransition();
  const { data, error, fetchMore, refetch } = useSuspenseQuery(query, {
    variables: { first: 5 },
  });
  const startCursor = data?.tasks?.pageInfo?.startCursor ?? null;
  const endCursor = data?.tasks?.pageInfo?.endCursor ?? null;
  const hasNextPage = data?.tasks?.pageInfo?.hasNextPage ?? false;

  const [editingTask, setEditingTask] = useState<FragmentType<
    DocumentType<typeof UpdateTaskTitleModalTaskFragment>
  > | null>(null);
  const [deleteTask] = useMutation(deleteTaskMutation, {
    update(cache, { data }) {
      if (!data) return;
      const id = cache.identify({
        __typename: "Task",
        id: data.deleteTask.deletedTaskID,
      });
      startTransition(() => {
        cache.evict({ id });
      });
    },
  });

  const handleClickRetry = () => {
    startTransition(async () => {
      await refetch();
    });
  };
  const handleClickLoadMore = () => {
    if (!endCursor) return;
    startTransition(async () => {
      await fetchMore({
        variables: {
          first: 5,
          after: endCursor,
        },
      });
    });
  };
  const handleClickLoadNewTasks = () => {
    if (!startCursor) return;
    startTransition(async () => {
      await fetchMore({
        variables: {
          first: null,
          after: null,
          last: 5,
          before: startCursor,
        },
      });
    });
  };
  const handleFinishUpdate = () => {
    setEditingTask(null);
  };

  useSubscription(taskCreatedSubscription, {
    onData: () => {
      if (!startCursor) return;
      startTransition(async () => {
        await fetchMore({
          variables: {
            first: null,
            after: null,
            last: 5,
            before: startCursor,
          },
        });
      });
    },
  });
  useSubscription(taskUpdatedSubscription);
  useSubscription(taskDeletedSubscription, {
    onData: ({ data: { data }, client }) => {
      if (!data) return;
      const id = client.cache.identify({
        __typename: "Task",
        id: data.taskDeleted,
      });
      startTransition(() => {
        client.cache.evict({ id });
      });
    },
  });

  return (
    <>
      <Flex direction="column" gap="2">
        <Button
          variant="outline"
          onClick={handleClickLoadNewTasks}
          loading={loading}
        >
          Load New Tasks
        </Button>
        {data?.tasks?.edges?.map((edge) => {
          const node = edge?.node;
          if (!node) return null;

          const handleClickEditTitle = () => {
            setEditingTask(node);
          };
          const handleClickDelete = () => {
            startTransition(async () => {
              await deleteTask({
                variables: { id: node.id },
              });
            });
          };
          return (
            <Fragment key={node.id}>
              <TaskListItem
                task={node}
                onClickEditTitle={handleClickEditTitle}
                onClickDelete={handleClickDelete}
              />
              <Separator size="4" />
            </Fragment>
          );
        })}
        {error && (
          <ErrorRetryListItem error={error} onClick={handleClickRetry} />
        )}
        {hasNextPage && (
          <Button
            variant="outline"
            onClick={handleClickLoadMore}
            loading={loading}
          >
            Load More
          </Button>
        )}
      </Flex>
      <UpdateTaskTitleModal
        task={editingTask}
        onFinishUpdate={handleFinishUpdate}
      />
    </>
  );
};

type ErrorRetryListItemProps = {
  error: Error;
  onClick: () => void;
};

const ErrorRetryListItem = ({ error, onClick }: ErrorRetryListItemProps) => {
  return (
    <Flex gap="2" direction="column" align="center">
      <Text color="red">{error.message}</Text>
      <Button color="red" variant="outline" onClick={onClick}>
        Retry
      </Button>
    </Flex>
  );
};
