import "./globals.css";
import "@radix-ui/themes/styles.css";

import { Container, Theme } from "@radix-ui/themes";
import type { Metadata } from "next";
import { ThemeProvider } from "next-themes";

import { AppUrqlProvider } from "@/components/AppUrqlProvider";

export const metadata: Metadata = {
  title: "Todo App - GraphQL Subscription Example",
  description:
    "Example todo application using GraphQL Subscription with Next.js, urql, and gqlgen",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body>
        <AppUrqlProvider>
          <ThemeProvider attribute="class">
            <Theme>
              <Container size="1" m="2">
                {children}
              </Container>
            </Theme>
          </ThemeProvider>
        </AppUrqlProvider>
      </body>
    </html>
  );
}
