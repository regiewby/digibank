"use client"

import * as React from "react"
import Link from "next/link"
import {
  ArrowDownLeft,
  ArrowUpRight,
  Copy,
  Eye,
  EyeOff,
  Search,
  Send,
  ShieldCheck,
  Snowflake,
  TrendingDown,
  TrendingUp,
  UserCog,
  Wallet,
} from "lucide-react"
import { toast } from "sonner"
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Switch } from "@/components/ui/switch"
import { VirtualCard } from "@/components/brand/virtual-card"
import { TransactionReceiptDialog } from "@/components/banking/transaction-receipt-dialog"
import { useAuth } from "@/components/providers/auth-provider"
import {
  formatCompactCurrency,
  formatCurrency,
  formatRelativeDate,
  getInitials,
} from "@/lib/digibank/format"
import type { Transaction } from "@/lib/digibank/types"

export default function DashboardPage() {
  const { user, transactions, recipients, toggleCardFreeze } = useAuth()

  const [hideBalance, setHideBalance] = React.useState(false)
  const [filterType, setFilterType] = React.useState<"ALL" | "CREDIT" | "DEBIT">("ALL")
  const [searchQuery, setSearchQuery] = React.useState("")
  const [selectedTx, setSelectedTx] = React.useState<Transaction | null>(null)
  const [freezeBusy, setFreezeBusy] = React.useState(false)

  if (!user) return null

  const totalInflow = transactions
    .filter((t) => t.type === "CREDIT")
    .reduce((acc, t) => acc + t.amount, 0)

  const totalOutflow = transactions
    .filter((t) => t.type === "DEBIT")
    .reduce((acc, t) => acc + t.amount, 0)

  const filteredTransactions = transactions.filter((tx) => {
    if (filterType !== "ALL" && tx.type !== filterType) return false
    if (!searchQuery.trim()) return true
    const q = searchQuery.toLowerCase()
    return (
      tx.counterpartyName.toLowerCase().includes(q) ||
      tx.counterpartyAccount.toLowerCase().includes(q) ||
      tx.note.toLowerCase().includes(q) ||
      tx.referenceCode.toLowerCase().includes(q)
    )
  })

  // Build visual cashflow bars from latest 6 transactions (oldest -> newest)
  const chartItems = [...transactions].slice(0, 6).reverse()
  const maxChartVal = Math.max(...chartItems.map((c) => c.amount), 1000000)

  const handleCopyAccount = async () => {
    try {
      await navigator.clipboard.writeText(user.accountNumber)
      toast.success("Account number copied", { description: user.accountNumber })
    } catch {
      toast.error("Unable to copy account number")
    }
  }

  const handleToggleFreeze = async (checked: boolean) => {
    setFreezeBusy(true)
    try {
      await toggleCardFreeze(checked)
      toast.success(
        checked ? "Vault card locked — outgoing transfers paused" : "Vault card unlocked"
      )
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update card status")
    } finally {
      setFreezeBusy(false)
    }
  }

  return (
    <div className="space-y-6">
      {/* Greeting row */}
      <div className="flex flex-col justify-between gap-3 sm:flex-row sm:items-end">
        <div>
          <p className="font-mono text-xs tracking-[0.18em] text-cyan-400 uppercase">
            Digital Vault Overview
          </p>
          <h2 className="mt-1 font-heading text-2xl font-bold tracking-tight sm:text-3xl">
            Welcome back, {user.fullName.split(" ")[0]}
          </h2>
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={handleCopyAccount}
            className="gap-1.5 font-mono text-xs"
          >
            <Copy className="size-3.5 text-cyan-400" />
            {user.accountNumber}
          </Button>
          <Link href="/transfer">
            <Button
              size="sm"
              className="gap-1.5 bg-gradient-to-r from-cyan-400 to-sky-500 font-semibold text-slate-950 hover:from-cyan-300 hover:to-sky-400"
            >
              <Send className="size-3.5" />
              New Transfer
            </Button>
          </Link>
        </div>
      </div>

      {/* Top Grid: Balance Hero + Virtual Card */}
      <div className="grid gap-6 lg:grid-cols-12">
        {/* Balance & Metrics Card */}
        <Card className="glass-panel relative overflow-hidden border-border/70 lg:col-span-7">
          <div className="pointer-events-none absolute -top-20 -right-20 size-60 rounded-full bg-cyan-500/10 blur-3xl" />
          <CardHeader className="flex flex-row items-start justify-between space-y-0 pb-3">
            <div>
              <CardDescription className="flex items-center gap-2 font-mono text-xs uppercase">
                <Wallet className="size-3.5 text-cyan-400" />
                Available Balance ({user.currency})
              </CardDescription>
              <div className="mt-2 flex items-center gap-3">
                <span className="font-heading text-3xl font-bold tracking-tight sm:text-4xl tabular-nums">
                  {hideBalance ? "••••••••" : formatCurrency(user.balance)}
                </span>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  onClick={() => setHideBalance((v) => !v)}
                  aria-label="Toggle balance visibility"
                  className="text-muted-foreground hover:text-foreground"
                >
                  {hideBalance ? <Eye className="size-4" /> : <EyeOff className="size-4" />}
                </Button>
              </div>
            </div>
            <Badge
              variant="secondary"
              className="gap-1 border border-emerald-400/25 bg-emerald-500/10 font-mono text-[10px] text-emerald-300"
            >
              <ShieldCheck className="size-3" />
              KYC {user.kycStatus}
            </Badge>
          </CardHeader>

          <CardContent className="space-y-6">
            {/* Inflow / Outflow / Daily Limit */}
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
              <div className="rounded-xl border border-border/60 bg-background/45 p-3.5">
                <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
                  <TrendingUp className="size-3.5 text-emerald-400" />
                  Total Inflow
                </div>
                <p className="mt-1.5 font-mono text-lg font-semibold text-emerald-400 tabular-nums">
                  {hideBalance ? "••••" : `+${formatCompactCurrency(totalInflow)}`}
                </p>
              </div>

              <div className="rounded-xl border border-border/60 bg-background/45 p-3.5">
                <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
                  <TrendingDown className="size-3.5 text-cyan-400" />
                  Total Outflow
                </div>
                <p className="mt-1.5 font-mono text-lg font-semibold text-foreground tabular-nums">
                  {hideBalance ? "••••" : `-${formatCompactCurrency(totalOutflow)}`}
                </p>
              </div>

              <div className="rounded-xl border border-border/60 bg-background/45 p-3.5">
                <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
                  <Send className="size-3.5 text-indigo-400" />
                  Daily Transfer Cap
                </div>
                <p className="mt-1.5 font-mono text-lg font-semibold text-indigo-300 tabular-nums">
                  {formatCompactCurrency(user.dailyTransferLimit)}
                </p>
              </div>
            </div>

            {/* Quick Action Tiles */}
            <div className="grid grid-cols-3 gap-3">
              <Link href="/transfer" className="block">
                <div className="group flex flex-col items-center justify-center gap-2 rounded-xl border border-cyan-400/25 bg-cyan-500/10 px-3 py-3.5 text-center transition hover:border-cyan-400/50 hover:bg-cyan-500/15">
                  <Send className="size-4 text-cyan-300 transition group-hover:translate-x-0.5" />
                  <span className="text-xs font-medium text-foreground">
                    Intrabank Send
                  </span>
                </div>
              </Link>

              <button
                type="button"
                onClick={handleCopyAccount}
                className="group flex flex-col items-center justify-center gap-2 rounded-xl border border-border/70 bg-background/45 px-3 py-3.5 text-center transition hover:border-cyan-400/40 hover:bg-accent/50"
              >
                <Copy className="size-4 text-emerald-400" />
                <span className="text-xs font-medium text-foreground">
                  Receive Funds
                </span>
              </button>

              <Link href="/profile" className="block">
                <div className="group flex flex-col items-center justify-center gap-2 rounded-xl border border-border/70 bg-background/45 px-3 py-3.5 text-center transition hover:border-cyan-400/40 hover:bg-accent/50">
                  <UserCog className="size-4 text-indigo-400" />
                  <span className="text-xs font-medium text-foreground">
                    Edit Profile
                  </span>
                </div>
              </Link>
            </div>
          </CardContent>
        </Card>

        {/* Holographic Card + Quick Lock */}
        <div className="flex flex-col justify-between gap-4 lg:col-span-5">
          <VirtualCard
            holderName={user.fullName}
            accountNumber={user.accountNumber}
            cardLastFour={user.cardLastFour}
            cardExpiry={user.cardExpiry}
            tier={user.tier}
            frozen={user.cardFrozen}
            hideNumber={hideBalance}
            className="mx-auto w-full"
          />

          <div className="glass-panel flex items-center justify-between rounded-2xl px-4 py-3">
            <div className="flex items-center gap-2.5">
              <div className="flex size-8 items-center justify-center rounded-lg bg-cyan-500/10 text-cyan-300">
                <Snowflake className="size-4" />
              </div>
              <div>
                <p className="text-xs font-semibold text-foreground">
                  Instant Card &amp; Transfer Lock
                </p>
                <p className="text-[11px] text-muted-foreground">
                  {user.cardFrozen
                    ? "Active — outgoing transfers disabled"
                    : "Unlocked — ready for instant settlement"}
                </p>
              </div>
            </div>
            <Switch
              checked={user.cardFrozen}
              disabled={freezeBusy}
              onCheckedChange={handleToggleFreeze}
              aria-label="Toggle vault lock"
            />
          </div>
        </div>
      </div>

      {/* Middle Row: Quick Intrabank Contacts + Activity Pulse */}
      <div className="grid gap-6 lg:grid-cols-12">
        {/* Quick Transfer Contacts */}
        <Card className="glass-panel border-border/70 lg:col-span-7">
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
            <div>
              <CardTitle className="font-heading text-base">
                Quick Intrabank Contacts
              </CardTitle>
              <CardDescription>
                Select any verified DigiBank member to pre-fill a zero-fee transfer.
              </CardDescription>
            </div>
            <Link href="/transfer">
              <Button variant="ghost" size="xs" className="text-cyan-400">
                View all
              </Button>
            </Link>
          </CardHeader>
          <CardContent>
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
              {recipients.slice(0, 4).map((person) => (
                <Link
                  key={person.accountNumber}
                  href={`/transfer?to=${encodeURIComponent(person.accountNumber)}`}
                  className="group flex flex-col items-center rounded-xl border border-border/60 bg-background/40 p-3 text-center transition hover:border-cyan-400/45 hover:bg-cyan-500/5"
                >
                  <div
                    className={cn(
                      "flex size-11 items-center justify-center rounded-2xl bg-gradient-to-br font-heading text-sm font-bold text-white shadow-md transition-transform group-hover:scale-105",
                      person.avatarColor
                    )}
                  >
                    {getInitials(person.fullName)}
                  </div>
                  <p className="mt-2.5 w-full truncate text-xs font-semibold text-foreground">
                    {person.fullName.split(" ")[0]}
                  </p>
                  <p className="w-full truncate font-mono text-[10px] text-muted-foreground">
                    {person.accountNumber.slice(-9)}
                  </p>
                </Link>
              ))}
            </div>
          </CardContent>
        </Card>

        {/* Cashflow Pulse Visualization */}
        <Card className="glass-panel border-border/70 lg:col-span-5">
          <CardHeader className="pb-2">
            <div className="flex items-center justify-between">
              <CardTitle className="font-heading text-base">
                Ledger Activity Pulse
              </CardTitle>
              <div className="flex items-center gap-3 font-mono text-[10px] text-muted-foreground">
                <span className="inline-flex items-center gap-1">
                  <span className="size-2 rounded-full bg-emerald-400" />
                  In
                </span>
                <span className="inline-flex items-center gap-1">
                  <span className="size-2 rounded-full bg-cyan-400" />
                  Out
                </span>
              </div>
            </div>
            <CardDescription>
              Relative magnitude of your latest intrabank settlements.
            </CardDescription>
          </CardHeader>
          <CardContent>
            {chartItems.length === 0 ? (
              <div className="flex h-32 items-center justify-center text-xs text-muted-foreground">
                No activity recorded yet.
              </div>
            ) : (
              <div className="flex h-32 items-end justify-between gap-2.5 pt-4">
                {chartItems.map((tx) => {
                  const pct = Math.max(14, Math.round((tx.amount / maxChartVal) * 100))
                  const isCredit = tx.type === "CREDIT"
                  return (
                    <button
                      key={tx.id}
                      type="button"
                      onClick={() => setSelectedTx(tx)}
                      className="group flex h-full flex-1 flex-col items-center justify-end gap-1.5"
                      title={`${tx.counterpartyName}: ${formatCurrency(tx.amount)}`}
                    >
                      <span className="font-mono text-[9px] text-muted-foreground opacity-0 transition group-hover:opacity-100">
                        {formatCompactCurrency(tx.amount)}
                      </span>
                      <div className="flex h-20 w-full items-end justify-center rounded-lg bg-muted/40 p-1">
                        <div
                          style={{ height: `${pct}%` }}
                          className={cn(
                            "w-full rounded-md transition-all duration-300 group-hover:brightness-125",
                            isCredit
                              ? "bg-gradient-to-t from-emerald-500/70 to-emerald-300"
                              : "bg-gradient-to-t from-indigo-500/70 to-cyan-300"
                          )}
                        />
                      </div>
                      <span className="max-w-full truncate font-mono text-[9px] text-muted-foreground">
                        {tx.counterpartyName.split(" ")[0]}
                      </span>
                    </button>
                  )
                })}
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      {/* Bottom: Recent Transactions Ledger */}
      <Card className="glass-panel border-border/70">
        <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <CardTitle className="font-heading text-lg">
              Recent Ledger Activity
            </CardTitle>
            <CardDescription>
              Click any transaction to inspect or copy its digital receipt.
            </CardDescription>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <div className="relative w-full sm:w-56">
              <Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground" />
              <Input
                placeholder="Search name, DBK, note..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="h-8 bg-background/60 pl-8 text-xs"
              />
            </div>

            <div className="flex items-center rounded-lg border border-border/60 bg-background/50 p-0.5">
              {(["ALL", "CREDIT", "DEBIT"] as const).map((tab) => (
                <button
                  key={tab}
                  type="button"
                  onClick={() => setFilterType(tab)}
                  className={cn(
                    "rounded-md px-2.5 py-1 font-mono text-[11px] transition",
                    filterType === tab
                      ? "bg-cyan-500/20 text-cyan-300"
                      : "text-muted-foreground hover:text-foreground"
                  )}
                >
                  {tab === "ALL" ? "All" : tab === "CREDIT" ? "In" : "Out"}
                </button>
              ))}
            </div>
          </div>
        </CardHeader>

        <CardContent>
          {filteredTransactions.length === 0 ? (
            <div className="rounded-2xl border border-dashed border-border/70 py-12 text-center">
              <p className="text-sm font-medium text-foreground">
                No matching transactions found
              </p>
              <p className="mt-1 text-xs text-muted-foreground">
                Try clearing your search filter or initiate a new intrabank transfer.
              </p>
            </div>
          ) : (
            <div className="divide-y divide-border/50">
              {filteredTransactions.map((tx) => {
                const isCredit = tx.type === "CREDIT"
                return (
                  <button
                    key={tx.id}
                    type="button"
                    onClick={() => setSelectedTx(tx)}
                    className="flex w-full items-center justify-between gap-4 rounded-xl px-2 py-3.5 text-left transition hover:bg-accent/40 sm:px-3"
                  >
                    <div className="flex min-w-0 items-center gap-3.5">
                      <div
                        className={cn(
                          "flex size-10 shrink-0 items-center justify-center rounded-xl",
                          isCredit
                            ? "bg-emerald-500/15 text-emerald-400"
                            : "bg-cyan-500/15 text-cyan-300"
                        )}
                      >
                        {isCredit ? (
                          <ArrowDownLeft className="size-4" />
                        ) : (
                          <ArrowUpRight className="size-4" />
                        )}
                      </div>

                      <div className="min-w-0">
                        <div className="flex items-center gap-2">
                          <p className="truncate text-sm font-semibold text-foreground">
                            {tx.counterpartyName}
                          </p>
                          <Badge
                            variant="outline"
                            className="hidden h-5 px-1.5 font-mono text-[10px] sm:inline-flex"
                          >
                            {tx.category}
                          </Badge>
                        </div>
                        <p className="truncate text-xs text-muted-foreground">
                          <span className="font-mono">{tx.counterpartyAccount}</span>
                          {" • "}
                          {tx.note}
                        </p>
                      </div>
                    </div>

                    <div className="shrink-0 text-right">
                      <p
                        className={cn(
                          "font-mono text-sm font-semibold tabular-nums",
                          isCredit ? "text-emerald-400" : "text-foreground"
                        )}
                      >
                        {isCredit ? "+" : "-"}
                        {hideBalance ? "••••" : formatCurrency(tx.amount)}
                      </p>
                      <p className="font-mono text-[11px] text-muted-foreground">
                        {formatRelativeDate(tx.createdAt)}
                      </p>
                    </div>
                  </button>
                )
              })}
            </div>
          )}
        </CardContent>
      </Card>

      <TransactionReceiptDialog
        transaction={selectedTx}
        open={Boolean(selectedTx)}
        onOpenChange={(open) => {
          if (!open) setSelectedTx(null)
        }}
        ownAccountNumber={user.accountNumber}
      />
    </div>
  )
}
