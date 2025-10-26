import { DotsHorizontalIcon } from "@radix-ui/react-icons";
import {
  Checkbox,
  DropdownMenu,
  Flex,
  IconButton,
  Text,
} from "@radix-ui/themes";
import { useMutation } from "@urql/next";

import { graphql } from "@/gql";
import { Task } from "@/gql/graphql";

const mutation = graphql(`
  mutation TaskListItem_updateTask($id: ID!, $done: Boolean!) {
    updateTask(input: { id: $id, done: $done }) {
      task {
        id
        done
      }
    }
  }
`);

type TaskListItemProps = {
  task: Task;
  onClickEditTitle: () => void;
  onClickDelete: () => void;
};

export const TaskListItem = ({
  task,
  onClickEditTitle,
  onClickDelete,
}: TaskListItemProps) => {
  const [{ fetching }, updateTask] = useMutation(mutation);
  return (
    <Flex align="center">
      <Flex align="center" flexGrow="1" gap="2">
        <Checkbox
          defaultChecked={task.done}
          disabled={fetching}
          onCheckedChange={(checked) => {
            updateTask({ id: task.id, done: checked === true });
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
