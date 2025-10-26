"use client";

import "./ToggleThemeButton.module.css";

import { MoonIcon, SunIcon } from "@radix-ui/react-icons";
import { Button } from "@radix-ui/themes";
import { useTheme } from "next-themes";

export const ToggleThemeButton = () => {
  const { systemTheme, resolvedTheme, setTheme } = useTheme();
  return (
    <Button
      variant="ghost"
      color="gray"
      aria-label="Toggle theme"
      onClick={() => {
        // Toggle between system and actual opposite theme
        const newTheme = resolvedTheme === "light" ? "dark" : "light";
        setTheme(newTheme === systemTheme ? "system" : newTheme);
      }}
    >
      <SunIcon style={{ display: "var(--toggle-theme-sun-icon-display)" }} />
      <MoonIcon style={{ display: "var(--toggle-theme-moon-icon-display)" }} />
    </Button>
  );
};
