import { Flex, Heading, Separator, Text } from "@radix-ui/themes";
import { Suspense } from "react";

import { CreateTaskForm } from "@/components/CreateTaskForm";
import { TaskList } from "@/components/TaskList";
import { TaskListLoading } from "@/components/TaskListLoading";
import { ToggleThemeButton } from "@/components/ToggleThemeButton";

export default function Home() {
  return (
    <Flex direction="column" gap="2">
      <Flex justify="between" align="center">
        <Heading>Todo App</Heading>
        <ToggleThemeButton />
      </Flex>
      <Text as="p">
        This is an example todo application using GraphQL Subscription with
        Next.js, Apollo Client, and gqlgen.
        <br />
        Open the app in multiple browser windows to see real-time updates when
        tasks are created or updated.
      </Text>
      <Separator size="4" />
      <CreateTaskForm />
      <Separator size="4" />
      <Suspense fallback={<TaskListLoading />}>
        <TaskList />
      </Suspense>
    </Flex>
  );
}
