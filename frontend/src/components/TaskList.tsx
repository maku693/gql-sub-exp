"use client";
import { Button, Flex, Separator, Text } from "@radix-ui/themes";
import {
  CombinedError,
  useMutation,
  useQuery,
  useSubscription,
} from "@urql/next";
import { Fragment, useState, useTransition } from "react";

import { FragmentType, graphql } from "@/gql";

import { TaskListItem } from "./TaskListItem";
import {
  UpdateTaskTitleModal,
  UpdateTaskTitleModalTaskFragment,
} from "./UpdateTaskTitleModal";

const query = graphql(`
  query TaskList_tasks(
    $first: Int
    $after: String
    $last: Int
    $before: String
  ) {
    tasks(first: $first, after: $after, last: $last, before: $before) {
      edges {
        node {
          id
          ...TaskListItem_task
          ...UpdateTaskTitleModal_task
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
  mutation TaskList_deleteTask($id: ID!) {
    deleteTask(input: { id: $id }) {
      deletedTaskID
    }
  }
`);

const taskCreatedSubscription = graphql(`
  subscription TaskList_taskCreated {
    taskCreated {
      ...TaskListItem_task
    }
  }
`);

const taskUpdatedSubscription = graphql(`
  subscription TaskList_taskUpdated {
    taskUpdated {
      ...TaskListItem_task
    }
  }
`);

const taskDeletedSubscription = graphql(`
  subscription TaskList_taskDeleted {
    taskDeleted
  }
`);

export const TaskList = () => {
  const [loading, startTransition] = useTransition();
  const [afterCursor, setAfterCursor] = useState<string | null>(null);
  const [{ data, error }, reexecuteQuery] = useQuery({
    query,
    variables: { first: 5, after: afterCursor },
  });
  const [, executeFetchNewTasksQuery] = useQuery({
    query,
    variables: { last: 5, before: data?.tasks.pageInfo.startCursor ?? null },
    pause: true,
  });

  const [editingTask, setEditingTask] = useState<FragmentType<
    typeof UpdateTaskTitleModalTaskFragment
  > | null>(null);
  const [, deleteTask] = useMutation(deleteTaskMutation);

  const handleClickRetry = () => {
    reexecuteQuery();
  };
  const handleClickLoadMore = () => {
    const endCursor = data?.tasks.pageInfo.endCursor;
    if (!endCursor) return;
    startTransition(() => {
      setAfterCursor(endCursor);
    });
  };
  const handleClickLoadNewTasks = () => {
    executeFetchNewTasksQuery({
      requestPolicy: "network-only",
    });
  };
  const handleFinishUpdate = () => {
    setEditingTask(null);
  };

  useSubscription({ query: taskCreatedSubscription }, () => {
    executeFetchNewTasksQuery({
      requestPolicy: "network-only",
    });
  });
  useSubscription({ query: taskUpdatedSubscription });
  useSubscription({ query: taskDeletedSubscription });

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
        {data?.tasks.edges?.map((edge) => {
          const node = edge?.node;
          if (!node) return null;

          const handleClickEditTitle = () => {
            setEditingTask(node);
          };
          const handleClickDelete = () => {
            deleteTask({ id: node.id });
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
        {data?.tasks.pageInfo.hasNextPage && (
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
  error: CombinedError;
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
