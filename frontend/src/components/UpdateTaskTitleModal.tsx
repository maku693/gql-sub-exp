import { getInputProps, useForm } from "@conform-to/react";
import { parseWithValibot } from "@conform-to/valibot";
import { Button, Dialog, Flex, TextField } from "@radix-ui/themes";
import { useMutation } from "@urql/next";
import { useActionState } from "react";

import { graphql } from "@/gql";
import { Task } from "@/gql/graphql";
import { TaskSchema } from "@/lib/schema";

const mutation = graphql(`
  mutation UpdateTaskTitleModal_updateTask($id: ID!, $title: String!) {
    updateTask(input: { id: $id, title: $title }) {
      task {
        id
        title
      }
    }
  }
`);

type UpdateTaskTitleModalProps = {
  task: Task | null;
  onFinishUpdate: () => void;
};

export const UpdateTaskTitleModal = ({
  task,
  onFinishUpdate,
}: UpdateTaskTitleModalProps) => {
  const [, updateTask] = useMutation(mutation);
  const [lastResult, action, isPending] = useActionState(
    async (_: unknown, formData: FormData) => {
      const submission = parseWithValibot(formData, { schema: TaskSchema });
      if (submission.status !== "success") {
        return submission.reply();
      }
      if (!task) return;
      await updateTask({ id: task.id, title: submission.value.title });
      onFinishUpdate();
    },
    null
  );
  const [form, fields] = useForm({
    id: `update-task-title-modal-form-${task?.id ?? ""}`,
    lastResult,
    defaultValue: { title: task?.title },
  });

  const handleDialogOpenChange = (open: boolean) => {
    if (!open) {
      onFinishUpdate();
    }
  };

  return (
    <Dialog.Root open={!!task} onOpenChange={handleDialogOpenChange}>
      <Dialog.Content aria-describedby={undefined}>
        <Dialog.Title>Edit Task Title</Dialog.Title>
        <form id={form.id} onSubmit={form.onSubmit} action={action}>
          <Flex direction="column" gap="3">
            <TextField.Root
              {...getInputProps(fields.title, {
                type: "text",
                placeholder: "Task Title",
              })}
            />
            <Flex gap="2" justify="end">
              <Dialog.Close>
                <Button variant="outline" color="gray">
                  Close
                </Button>
              </Dialog.Close>
              <Button type="submit" disabled={isPending}>
                Save
              </Button>
            </Flex>
          </Flex>
        </form>
      </Dialog.Content>
    </Dialog.Root>
  );
};
