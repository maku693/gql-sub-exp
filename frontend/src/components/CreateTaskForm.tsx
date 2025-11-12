"use client";
import { gql, TypedDocumentNode } from "@apollo/client";
import { useMutation } from "@apollo/client/react";
import { getInputProps, useForm } from "@conform-to/react";
import { parseWithValibot } from "@conform-to/valibot";
import { Box, Button, Flex, TextField } from "@radix-ui/themes";
import { useActionState } from "react";

import { TaskSchema } from "@/lib/schema";
import {
  CreateTaskForm_CreateTaskMutation,
  CreateTaskForm_CreateTaskMutationVariables,
} from "@/types/__generated__/graphql";

const mutation: TypedDocumentNode<
  CreateTaskForm_CreateTaskMutation,
  CreateTaskForm_CreateTaskMutationVariables
> = gql`
  mutation CreateTaskForm_createTask($title: String!) {
    createTask(input: { title: $title }) {
      task {
        id
      }
    }
  }
`;

export const CreateTaskForm = () => {
  const [createTask] = useMutation(mutation);
  const [lastResult, action, isPending] = useActionState(
    (_: unknown, formData: FormData) => {
      const submission = parseWithValibot(formData, { schema: TaskSchema });
      if (submission.status !== "success") {
        return submission.reply();
      }
      createTask({
        variables: { title: submission.value.title },
      });
    },
    null
  );
  const [form, field] = useForm({ lastResult });
  return (
    <form id={form.id} onSubmit={form.onSubmit} action={action}>
      <Flex gap="2">
        <Box flexGrow="1">
          <TextField.Root
            {...getInputProps(field.title, {
              type: "text",
              placeholder: "Task Title",
            })}
          />
        </Box>
        <Button type="submit" disabled={isPending}>
          Create Task
        </Button>
      </Flex>
    </form>
  );
};
