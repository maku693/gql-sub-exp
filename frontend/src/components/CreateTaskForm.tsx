"use client";
import { getInputProps, useForm } from "@conform-to/react";
import { parseWithValibot } from "@conform-to/valibot";
import { Box, Button, Flex, TextField } from "@radix-ui/themes";
import { useMutation } from "@urql/next";
import { useActionState } from "react";

import { graphql } from "@/gql";
import { TaskSchema } from "@/lib/schema";

const mutation = graphql(`
  mutation CreateTaskForm_createTask($title: String!) {
    createTask(input: { title: $title }) {
      task {
        id
        title
        done
      }
    }
  }
`);

export const CreateTaskForm = () => {
  const [{ fetching }, createTask] = useMutation(mutation);
  const [lastResult, action] = useActionState(
    (_: unknown, formData: FormData) => {
      const submission = parseWithValibot(formData, { schema: TaskSchema });
      if (submission.status !== "success") {
        return submission.reply();
      }
      createTask({ title: submission.value.title });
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
        <Button type="submit" disabled={fetching}>
          Create Task
        </Button>
      </Flex>
    </form>
  );
};
