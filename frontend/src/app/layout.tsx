import "./globals.css";
import "@radix-ui/themes/styles.css";

import { Container, Theme } from "@radix-ui/themes";
import type { Metadata } from "next";
import { ThemeProvider } from "next-themes";

import { ApolloWrapper } from "@/components/ApolloWrapper";

export const metadata: Metadata = {
  title: "Todo App - GraphQL Subscription Example",
  description:
    "Example todo application using GraphQL Subscription with Next.js, Apollo Client, and gqlgen",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body>
        <ApolloWrapper>
          <ThemeProvider attribute="class">
            <Theme>
              <Container size="1" m="2">
                {children}
              </Container>
            </Theme>
          </ThemeProvider>
        </ApolloWrapper>
      </body>
    </html>
  );
}
