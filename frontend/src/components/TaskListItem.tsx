import { FragmentType } from "@apollo/client";
import { useMutation, useSuspenseFragment } from "@apollo/client/react";
import { DotsHorizontalIcon } from "@radix-ui/react-icons";
import {
  Checkbox,
  DropdownMenu,
  Flex,
  IconButton,
  Text,
} from "@radix-ui/themes";
import { useTransition } from "react";

import { DocumentType, graphql } from "@/gql";

export const TaskListItemTaskFragment = graphql(`
  fragment TaskListItem_Task on Task {
    id
    title
    done
  }
`);

const updateTaskMutation = graphql(`
  mutation TaskListItem_UpdateTask($id: ID!, $done: Boolean!) {
    updateTask(input: { id: $id, done: $done }) {
      task {
        id
        done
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

type TaskListItemProps = {
  task: FragmentType<DocumentType<typeof TaskListItemTaskFragment>>;
  onClickEditTitle: () => void;
};

export const TaskListItem = ({
  onClickEditTitle,
  ...props
}: TaskListItemProps) => {
  const [loading, startTransition] = useTransition();
  const { data: task } = useSuspenseFragment({
    fragment: TaskListItemTaskFragment,
    from: props.task,
  });
  const [updateTask] = useMutation(updateTaskMutation);
  const [deleteTask] = useMutation(deleteTaskMutation, {
    update(cache, { data }) {
      if (!data) return;
      const id = cache.identify({
        __typename: "Task",
        id: data.deleteTask.deletedTaskID,
      });
      cache.evict({ id });
    },
  });

  const handleCheckedChange = (checked: boolean) => {
    startTransition(async () => {
      await updateTask({
        variables: { id: task.id!, done: checked === true },
      });
    });
  };
  const handleClickDelete = () => {
    startTransition(async () => {
      await deleteTask({
        variables: { id: task.id },
      });
    });
  };

  return (
    <Flex align="center">
      <Flex align="center" flexGrow="1" gap="2">
        <Checkbox
          checked={task.done}
          disabled={loading}
          onCheckedChange={handleCheckedChange}
        />
        <Text>{task.title}</Text>
      </Flex>
      <DropdownMenu.Root>
        <DropdownMenu.Trigger>
          <IconButton variant="ghost">
            <DotsHorizontalIcon />
          </IconButton>
        </DropdownMenu.Trigger>
        <DropdownMenu.Content>
          <DropdownMenu.Item onClick={onClickEditTitle}>
            Edit Title
          </DropdownMenu.Item>
          <DropdownMenu.Item color="red" onClick={handleClickDelete}>
            Delete
          </DropdownMenu.Item>
        </DropdownMenu.Content>
      </DropdownMenu.Root>
    </Flex>
  );
};
