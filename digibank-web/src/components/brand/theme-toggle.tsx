"use client"

import { Moon, Sun } from "lucide-react"
import { useTheme } from "next-themes"
import { Button } from "@/components/ui/button"

export function ThemeToggle() {
  const { resolvedTheme, setTheme } = useTheme()

  return (
    <Button
      variant="ghost"
      size="icon"
      aria-label="Toggle color theme"
      onClick={() => setTheme(resolvedTheme === "dark" ? "light" : "dark")}
      className="rounded-lg border border-border/60 bg-background/50 hover:bg-accent/60"
    >
      <Sun className="hidden size-4 text-cyan-300 dark:block" />
      <Moon className="block size-4 text-foreground dark:hidden" />
    </Button>
  )
}
