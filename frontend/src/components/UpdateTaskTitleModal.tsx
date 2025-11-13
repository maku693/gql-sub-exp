import { FragmentType } from "@apollo/client";
import { useMutation, useSuspenseFragment } from "@apollo/client/react";
import { getInputProps, useForm } from "@conform-to/react";
import { parseWithValibot } from "@conform-to/valibot";
import { Button, Dialog, Flex, TextField } from "@radix-ui/themes";
import { useActionState } from "react";

import { DocumentType, graphql } from "@/gql";
import { TaskSchema } from "@/lib/schema";

export const UpdateTaskTitleModalTaskFragment = graphql(`
  fragment UpdateTaskTitleModal_Task on Task {
    id
    title
  }
`);

const mutation = graphql(`
  mutation UpdateTaskTitleModal_UpdateTask($id: ID!, $title: String!) {
    updateTask(input: { id: $id, title: $title }) {
      task {
        ...UpdateTaskTitleModal_Task
      }
    }
  }
`);

type UpdateTaskTitleModalProps = {
  task: FragmentType<
    DocumentType<typeof UpdateTaskTitleModalTaskFragment>
  > | null;
  onFinishUpdate: () => void;
};

export const UpdateTaskTitleModal = ({
  onFinishUpdate,
  ...props
}: UpdateTaskTitleModalProps) => {
  const { data: task } = useSuspenseFragment({
    fragment: UpdateTaskTitleModalTaskFragment,
    from: props.task,
  });
  const [updateTask] = useMutation(mutation);
  const [lastResult, action, isPending] = useActionState(
    async (_: unknown, formData: FormData) => {
      const submission = parseWithValibot(formData, { schema: TaskSchema });
      if (submission.status !== "success") {
        return submission.reply();
      }
      if (!task) return;
      await updateTask({
        variables: { id: task.id, title: submission.value.title },
      });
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
    <Dialog.Root open={!!props.task} onOpenChange={handleDialogOpenChange}>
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
