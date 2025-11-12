import { FragmentType, gql, TypedDocumentNode } from "@apollo/client";
import { useMutation, useSuspenseFragment } from "@apollo/client/react";
import { DotsHorizontalIcon } from "@radix-ui/react-icons";
import {
  Checkbox,
  DropdownMenu,
  Flex,
  IconButton,
  Text,
} from "@radix-ui/themes";

import {
  TaskListItem_TaskFragment,
  TaskListItem_UpdateTaskMutation,
  TaskListItem_UpdateTaskMutationVariables,
} from "@/types/__generated__/graphql";

export const TaskListItemTaskFragment: TypedDocumentNode<TaskListItem_TaskFragment> = gql`
  fragment TaskListItem_task on Task {
    id
    title
    done
  }
`;

const mutation: TypedDocumentNode<
  TaskListItem_UpdateTaskMutation,
  TaskListItem_UpdateTaskMutationVariables
> = gql`
  mutation TaskListItem_updateTask($id: ID!, $done: Boolean!) {
    updateTask(input: { id: $id, done: $done }) {
      task {
        id
        done
      }
    }
  }
`;

type TaskListItemProps = {
  task: FragmentType<TaskListItem_TaskFragment>;
  onClickEditTitle: () => void;
  onClickDelete: () => void;
};

export const TaskListItem = ({
  onClickEditTitle,
  onClickDelete,
  ...props
}: TaskListItemProps) => {
  const { data: task } = useSuspenseFragment({
    fragment: TaskListItemTaskFragment,
    from: props.task,
  });
  const [updateTask, { loading }] = useMutation(mutation);

  return (
    <Flex align="center">
      <Flex align="center" flexGrow="1" gap="2">
        <Checkbox
          checked={task.done}
          disabled={loading}
          onCheckedChange={(checked) => {
            updateTask({
              variables: { id: task.id!, done: checked === true },
            });
          }}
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
          <DropdownMenu.Item color="red" onClick={onClickDelete}>
            Delete
          </DropdownMenu.Item>
        </DropdownMenu.Content>
      </DropdownMenu.Root>
    </Flex>
  );
};
