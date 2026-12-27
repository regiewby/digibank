"use client"

import * as React from "react"
import Link from "next/link"
import { usePathname, useRouter } from "next/navigation"
import {
  Copy,
  LayoutDashboard,
  LogOut,
  Menu,
  Radio,
  RotateCcw,
  Send,
  UserCog,
} from "lucide-react"
import { toast } from "sonner"
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Separator } from "@/components/ui/separator"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { DigiBankLogo } from "@/components/brand/digibank-logo"
import { ThemeToggle } from "@/components/brand/theme-toggle"
import { useAuth } from "@/components/providers/auth-provider"
import { getInitials } from "@/lib/digibank/format"

const NAV_ITEMS = [
  {
    label: "Overview",
    href: "/dashboard",
    icon: LayoutDashboard,
    description: "Balances & ledger",
  },
  {
    label: "Intrabank Transfer",
    href: "/transfer",
    icon: Send,
    description: "Zero-fee instant send",
  },
  {
    label: "Edit Profile",
    href: "/profile",
    icon: UserCog,
    description: "Identity & security",
  },
] as const

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname()
  const router = useRouter()
  const { user, isLoading, isAuthenticated, isMockMode, logout, resetDemoData } =
    useAuth()
  const [mobileOpen, setMobileOpen] = React.useState(false)

  React.useEffect(() => {
    if (!isLoading && !isAuthenticated) {
      router.replace("/login")
    }
  }, [isAuthenticated, isLoading, router])

  const handleLogout = () => {
    logout()
    toast.success("Signed out of DigiBank vault")
    router.push("/login")
  }

  const handleResetDemo = async () => {
    await resetDemoData()
    toast.info("Sandbox ledger reset to default seed data")
    router.push("/login")
  }

  const handleCopyAccount = async () => {
    if (!user) return
    try {
      await navigator.clipboard.writeText(user.accountNumber)
      toast.success("Account number copied", {
        description: user.accountNumber,
      })
    } catch {
      toast.error("Failed to copy account number")
    }
  }

  if (isLoading || !user) {
    return (
      <div className="relative flex min-h-screen bg-background">
        <div className="pointer-events-none fixed inset-0 cyber-radial-glow" />
        <div className="mx-auto flex w-full max-w-6xl flex-col gap-6 p-6">
          <div className="flex items-center justify-between">
            <Skeleton className="h-9 w-40 rounded-xl" />
            <Skeleton className="h-9 w-28 rounded-xl" />
          </div>
          <div className="grid gap-6 lg:grid-cols-3">
            <Skeleton className="h-56 rounded-2xl lg:col-span-2" />
            <Skeleton className="h-56 rounded-2xl" />
          </div>
          <Skeleton className="h-72 rounded-2xl" />
        </div>
      </div>
    )
  }

  const currentNav =
    NAV_ITEMS.find((item) => pathname.startsWith(item.href)) ?? NAV_ITEMS[0]

  const renderSidebarContent = (onNavigate?: () => void) => (
    <div className="flex h-full flex-col justify-between p-4">
      <div className="space-y-6">
        <div className="flex items-center justify-between px-1">
          <Link href="/dashboard" onClick={onNavigate}>
            <DigiBankLogo showSubtitle />
          </Link>
        </div>

        {/* Mode telemetry badge */}
        <div className="rounded-xl border border-cyan-400/20 bg-cyan-500/5 px-3 py-2">
          <div className="flex items-center justify-between">
            <span className="inline-flex items-center gap-1.5 font-mono text-[10px] tracking-wider text-cyan-300 uppercase">
              <Radio className="size-3 animate-pulse text-cyan-400" />
              {isMockMode ? "Sandbox Ledger" : "Live API Client"}
            </span>
            <span className="size-2 rounded-full bg-emerald-400" />
          </div>
          <p className="mt-1 font-mono text-[11px] text-muted-foreground">
            Rail Status: Operational
          </p>
        </div>

        {/* Navigation */}
        <nav className="space-y-1.5">
          <p className="px-2.5 pb-1 font-mono text-[10px] tracking-[0.2em] text-muted-foreground uppercase">
            Banking Console
          </p>
          {NAV_ITEMS.map((item) => {
            const Icon = item.icon
            const active = pathname.startsWith(item.href)
            return (
              <Link
                key={item.href}
                href={item.href}
                onClick={onNavigate}
                className={cn(
                  "group flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm transition-all",
                  active
                    ? "border border-cyan-400/30 bg-gradient-to-r from-cyan-500/15 via-sky-500/10 to-transparent text-foreground shadow-sm"
                    : "border border-transparent text-muted-foreground hover:bg-accent/60 hover:text-foreground"
                )}
              >
                <div
                  className={cn(
                    "flex size-8 items-center justify-center rounded-lg transition-colors",
                    active
                      ? "bg-cyan-400/20 text-cyan-300"
                      : "bg-muted/70 text-muted-foreground group-hover:text-foreground"
                  )}
                >
                  <Icon className="size-4" />
                </div>
                <div className="min-w-0 flex-1">
                  <p className="truncate font-medium leading-tight">
                    {item.label}
                  </p>
                  <p className="truncate text-[11px] text-muted-foreground">
                    {item.description}
                  </p>
                </div>
              </Link>
            )
          })}
        </nav>
      </div>

      {/* Bottom account card */}
      <div className="space-y-3">
        <Separator className="bg-border/60" />
        <div className="rounded-xl border border-border/70 bg-card/60 p-3">
          <div className="flex items-center gap-2.5">
            <div
              className={cn(
                "flex size-9 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br font-heading text-xs font-bold text-white shadow-sm",
                user.avatarColor
              )}
            >
              {getInitials(user.fullName)}
            </div>
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-semibold text-foreground">
                {user.fullName}
              </p>
              <button
                type="button"
                onClick={handleCopyAccount}
                className="inline-flex items-center gap-1 font-mono text-[11px] text-cyan-400 hover:underline"
              >
                <span>{user.accountNumber}</span>
                <Copy className="size-2.5" />
              </button>
            </div>
          </div>

          <Button
            variant="ghost"
            size="sm"
            onClick={handleLogout}
            className="mt-3 w-full justify-start gap-2 text-xs text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
          >
            <LogOut className="size-3.5" />
            Sign Out
          </Button>
        </div>
      </div>
    </div>
  )

  return (
    <div className="relative flex min-h-screen bg-background">
      <div className="pointer-events-none fixed inset-0 cyber-radial-glow opacity-80" />
      <div className="pointer-events-none fixed inset-0 cyber-grid opacity-40" />

      {/* Desktop Sidebar */}
      <aside className="sticky top-0 z-30 hidden h-screen w-68 shrink-0 border-r border-border/60 bg-sidebar/80 backdrop-blur-xl lg:block">
        {renderSidebarContent()}
      </aside>

      {/* Main content area */}
      <div className="relative z-10 flex min-w-0 flex-1 flex-col">
        {/* Top bar */}
        <header className="sticky top-0 z-20 flex h-16 items-center justify-between gap-4 border-b border-border/60 bg-background/75 px-4 backdrop-blur-xl sm:px-6">
          <div className="flex items-center gap-3">
            {/* Mobile Nav Drawer */}
            <Sheet open={mobileOpen} onOpenChange={setMobileOpen}>
              <SheetTrigger
                render={
                  <Button
                    variant="ghost"
                    size="icon"
                    className="lg:hidden"
                    aria-label="Open navigation menu"
                  />
                }
              >
                <Menu className="size-5" />
              </SheetTrigger>
              <SheetContent side="left" className="w-72 p-0">
                <SheetHeader className="sr-only">
                  <SheetTitle>DigiBank Navigation</SheetTitle>
                </SheetHeader>
                {renderSidebarContent(() => setMobileOpen(false))}
              </SheetContent>
            </Sheet>

            <div>
              <div className="flex items-center gap-2">
                <h1 className="font-heading text-base font-semibold sm:text-lg">
                  {currentNav.label}
                </h1>
                <Badge
                  variant="secondary"
                  className="hidden border border-cyan-400/20 bg-cyan-500/10 font-mono text-[10px] text-cyan-300 sm:inline-flex"
                >
                  {user.tier}
                </Badge>
              </div>
            </div>
          </div>

          <div className="flex items-center gap-2.5">
            {pathname !== "/transfer" && (
              <Link href="/transfer">
                <Button
                  size="sm"
                  className="hidden gap-1.5 rounded-lg bg-gradient-to-r from-cyan-400 to-sky-500 font-semibold text-slate-950 hover:from-cyan-300 hover:to-sky-400 sm:inline-flex"
                >
                  <Send className="size-3.5" />
                  Send Money
                </Button>
              </Link>
            )}

            <ThemeToggle />

            <DropdownMenu>
              <DropdownMenuTrigger
                render={
                  <Button
                    variant="ghost"
                    className="h-9 gap-2 rounded-xl border border-border/60 bg-card/50 px-2 pr-3"
                  />
                }
              >
                <div
                  className={cn(
                    "flex size-6 items-center justify-center rounded-lg bg-gradient-to-br font-heading text-[11px] font-bold text-white",
                    user.avatarColor
                  )}
                >
                  {getInitials(user.fullName)}
                </div>
                <span className="hidden max-w-28 truncate text-xs font-medium sm:inline">
                  {user.fullName}
                </span>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="w-56">
                <DropdownMenuGroup>
                  <DropdownMenuLabel>
                    <p className="font-medium text-foreground">{user.fullName}</p>
                    <p className="font-mono text-[11px] font-normal text-muted-foreground">
                      {user.accountNumber}
                    </p>
                  </DropdownMenuLabel>
                </DropdownMenuGroup>
                <DropdownMenuSeparator />
                <DropdownMenuItem onClick={() => router.push("/profile")}>
                  <UserCog className="size-4" />
                  Edit Profile &amp; Security
                </DropdownMenuItem>
                <DropdownMenuItem onClick={() => router.push("/transfer")}>
                  <Send className="size-4" />
                  Intrabank Transfer
                </DropdownMenuItem>
                <DropdownMenuItem onClick={handleCopyAccount}>
                  <Copy className="size-4" />
                  Copy Account Number
                </DropdownMenuItem>
                {isMockMode && (
                  <>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem onClick={handleResetDemo}>
                      <RotateCcw className="size-4" />
                      Reset Demo Ledger
                    </DropdownMenuItem>
                  </>
                )}
                <DropdownMenuSeparator />
                <DropdownMenuItem variant="destructive" onClick={handleLogout}>
                  <LogOut className="size-4" />
                  Sign Out
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </header>

        {/* Page Container */}
        <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-6 sm:px-6 lg:py-8">
          {children}
        </main>
      </div>
    </div>
  )
}
