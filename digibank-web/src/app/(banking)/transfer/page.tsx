"use client"

import * as React from "react"
import Link from "next/link"
import { useSearchParams } from "next/navigation"
import {
  AlertCircle,
  ArrowRight,
  CheckCircle2,
  Copy,
  Download,
  KeyRound,
  Loader2,
  Search,
  Send,
  ShieldCheck,
  Sparkles,
  UserCheck,
  Wallet,
  Zap,
} from "lucide-react"
import { toast } from "sonner"
import { cn } from "@/lib/utils"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Progress } from "@/components/ui/progress"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Separator } from "@/components/ui/separator"
import { Textarea } from "@/components/ui/textarea"
import { useAuth } from "@/components/providers/auth-provider"
import { DEMO_CREDENTIALS } from "@/lib/digibank/config"
import {
  formatCurrency,
  formatDateTime,
  getInitials,
} from "@/lib/digibank/format"
import type {
  RecipientDirectoryItem,
  Transaction,
  TransferCategory,
} from "@/lib/digibank/types"

const QUICK_AMOUNTS = [50000, 100000, 250000, 500000, 1000000]
const CATEGORIES: TransferCategory[] = [
  "Personal",
  "Business",
  "Investment",
  "Bills & Utilities",
  "Family & Friends",
]

function IntrabankTransferContent() {
  const searchParams = useSearchParams()
  const prefillAccount = searchParams.get("to")

  const { user, recipients, isMockMode, lookupRecipient, executeTransfer } =
    useAuth()

  const [accountQuery, setAccountQuery] = React.useState(prefillAccount ?? "")
  const [verifiedRecipient, setVerifiedRecipient] =
    React.useState<RecipientDirectoryItem | null>(null)
  const [lookupLoading, setLookupLoading] = React.useState(false)
  const [lookupError, setLookupError] = React.useState<string | null>(null)

  const [amountInput, setAmountInput] = React.useState("")
  const [category, setCategory] = React.useState<TransferCategory>("Personal")
  const [note, setNote] = React.useState("")

  const [confirmOpen, setConfirmOpen] = React.useState(false)
  const [pin, setPin] = React.useState("")
  const [pinError, setPinError] = React.useState<string | null>(null)
  const [transferSubmitting, setTransferSubmitting] = React.useState(false)
  const [completedTx, setCompletedTx] = React.useState<Transaction | null>(null)

  React.useEffect(() => {
    if (!prefillAccount || !user) return
    let mounted = true
    async function verifyPrefill() {
      try {
        const found = await lookupRecipient(prefillAccount!)
        if (mounted) {
          setVerifiedRecipient(found)
          setLookupError(null)
        }
      } catch (err) {
        if (mounted) {
          setVerifiedRecipient(null)
          setLookupError(
            err instanceof Error ? err.message : "Account not found."
          )
        }
      }
    }
    void verifyPrefill()
    return () => {
      mounted = false
    }
  }, [prefillAccount, lookupRecipient, user])

  if (!user) return null

  const parsedAmount = Number(amountInput)
  const isAmountValid =
    Number.isFinite(parsedAmount) &&
    parsedAmount > 0 &&
    parsedAmount <= user.balance &&
    parsedAmount <= user.dailyTransferLimit

  const remainingBalance = Number.isFinite(parsedAmount)
    ? Math.max(0, user.balance - parsedAmount)
    : user.balance

  const handleLookup = async (e?: React.FormEvent) => {
    if (e) e.preventDefault()
    setLookupError(null)
    setLookupLoading(true)
    try {
      const result = await lookupRecipient(accountQuery)
      setVerifiedRecipient(result)
      setAccountQuery(result.accountNumber)
      toast.success(`Verified: ${result.fullName}`, {
        description: result.accountNumber,
      })
    } catch (err) {
      setVerifiedRecipient(null)
      const msg =
        err instanceof Error ? err.message : "Could not verify recipient."
      setLookupError(msg)
    } finally {
      setLookupLoading(false)
    }
  }

  const handleSelectDirectory = (recipient: RecipientDirectoryItem) => {
    setVerifiedRecipient(recipient)
    setAccountQuery(recipient.accountNumber)
    setLookupError(null)
    setCompletedTx(null)
  }

  const handleOpenConfirm = (e: React.FormEvent) => {
    e.preventDefault()
    if (!verifiedRecipient) {
      toast.error("Please verify a DigiBank recipient first.")
      return
    }
    if (user.cardFrozen) {
      toast.error("Your card vault is locked. Unlock it to send transfers.")
      return
    }
    if (!Number.isFinite(parsedAmount) || parsedAmount <= 0) {
      toast.error("Enter a valid transfer amount greater than Rp 0.")
      return
    }
    if (parsedAmount > user.balance) {
      toast.error("Insufficient available balance.")
      return
    }
    if (parsedAmount > user.dailyTransferLimit) {
      toast.error("Amount exceeds your daily transfer cap.")
      return
    }
    setPin("")
    setPinError(null)
    setConfirmOpen(true)
  }

  const handleConfirmTransfer = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!verifiedRecipient) return
    if (!/^\d{6}$/.test(pin)) {
      setPinError("Please enter your 6-digit security PIN.")
      return
    }

    setPinError(null)
    setTransferSubmitting(true)
    try {
      const result = await executeTransfer({
        recipientAccountNumber: verifiedRecipient.accountNumber,
        amount: parsedAmount,
        note: note.trim() || "Intrabank instant transfer",
        category,
        pin,
      })
      setConfirmOpen(false)
      setCompletedTx(result.transaction)
      toast.success("Intrabank Transfer Completed", {
        description: `${formatCurrency(parsedAmount)} sent to ${verifiedRecipient.fullName}`,
      })
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Transfer failed."
      setPinError(msg)
    } finally {
      setTransferSubmitting(false)
    }
  }

  const handleStartNewTransfer = () => {
    setCompletedTx(null)
    setAmountInput("")
    setNote("")
    setPin("")
  }

  const handleCopyReceipt = async () => {
    if (!completedTx) return
    const text = [
      "DIGIBANK INTRABANK TRANSFER RECEIPT",
      `Reference: ${completedTx.referenceCode}`,
      `Status: ${completedTx.status}`,
      `From: ${user.fullName} (${user.accountNumber})`,
      `To: ${completedTx.counterpartyName} (${completedTx.counterpartyAccount})`,
      `Amount: ${formatCurrency(completedTx.amount)}`,
      `Fee: Rp 0 (Intrabank Rail)`,
      `Category: ${completedTx.category}`,
      `Note: ${completedTx.note}`,
      `Balance After: ${formatCurrency(completedTx.balanceAfter)}`,
      `Timestamp: ${formatDateTime(completedTx.createdAt)}`,
    ].join("\n")

    try {
      await navigator.clipboard.writeText(text)
      toast.success("Transfer receipt copied")
    } catch {
      toast.error("Unable to copy receipt")
    }
  }

  const handleDownloadReceipt = () => {
    if (!completedTx) return
    const content = [
      "=========================================",
      "     DIGIBANK INTRABANK RECEIPT          ",
      "=========================================",
      `Reference ID   : ${completedTx.referenceCode}`,
      `Status         : ${completedTx.status}`,
      `Timestamp      : ${formatDateTime(completedTx.createdAt)}`,
      "-----------------------------------------",
      `From Account   : ${user.fullName}`,
      `Sender Number  : ${user.accountNumber}`,
      `To Recipient   : ${completedTx.counterpartyName}`,
      `Recipient No.  : ${completedTx.counterpartyAccount}`,
      "-----------------------------------------",
      `Amount Sent    : ${formatCurrency(completedTx.amount)}`,
      `Intrabank Fee  : Rp 0`,
      `Category       : ${completedTx.category}`,
      `Note           : ${completedTx.note}`,
      `Balance After  : ${formatCurrency(completedTx.balanceAfter)}`,
      "=========================================",
    ].join("\n")

    const blob = new Blob([content], { type: "text/plain;charset=utf-8" })
    const url = URL.createObjectURL(blob)
    const link = document.createElement("a")
    link.href = url
    link.download = `${completedTx.referenceCode}.txt`
    link.click()
    URL.revokeObjectURL(url)
    toast.success("Receipt downloaded")
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col justify-between gap-2 sm:flex-row sm:items-end">
        <div>
          <p className="font-mono text-xs tracking-[0.18em] text-cyan-400 uppercase">
            Instant Internal Rail • 0% Fee
          </p>
          <h2 className="mt-1 font-heading text-2xl font-bold tracking-tight sm:text-3xl">
            Intrabank Transfer Terminal
          </h2>
        </div>
        <Badge
          variant="secondary"
          className="w-fit gap-1.5 border border-emerald-400/25 bg-emerald-500/10 font-mono text-xs text-emerald-300"
        >
          <Zap className="size-3.5" />
          Real-Time Settlement Active
        </Badge>
      </div>

      {user.cardFrozen && (
        <Alert variant="destructive" className="border-destructive/40 bg-destructive/10">
          <AlertCircle className="size-4" />
          <AlertTitle>Vault Lock Is Active</AlertTitle>
          <AlertDescription>
            Outgoing intrabank transfers are temporarily paused. Unlock your vault
            card from the{" "}
            <Link href="/dashboard" className="underline">
              Dashboard
            </Link>{" "}
            or{" "}
            <Link href="/profile" className="underline">
              Profile Security
            </Link>{" "}
            tab to proceed.
          </AlertDescription>
        </Alert>
      )}

      <div className="grid gap-6 lg:grid-cols-12">
        {/* Main Transfer Form OR Receipt State */}
        <div className="lg:col-span-7">
          {completedTx ? (
            <Card className="glass-panel border-emerald-400/35">
              <CardContent className="space-y-6 p-6 sm:p-8">
                <div className="flex flex-col items-center text-center">
                  <div className="flex size-16 items-center justify-center rounded-2xl border border-emerald-400/30 bg-emerald-500/15 text-emerald-400 shadow-lg shadow-emerald-500/15">
                    <CheckCircle2 className="size-8" />
                  </div>
                  <Badge
                    variant="secondary"
                    className="mt-4 bg-emerald-500/15 font-mono text-[11px] text-emerald-300"
                  >
                    SETTLED INSTANTLY • {completedTx.referenceCode}
                  </Badge>
                  <h3 className="mt-2 font-heading text-2xl font-bold">
                    Transfer Successful
                  </h3>
                  <p className="mt-1 font-mono text-4xl font-bold text-emerald-400 tabular-nums">
                    {formatCurrency(completedTx.amount)}
                  </p>
                  <p className="mt-1 text-sm text-muted-foreground">
                    Sent to{" "}
                    <span className="font-medium text-foreground">
                      {completedTx.counterpartyName}
                    </span>
                  </p>
                </div>

                <div className="space-y-2.5 rounded-2xl border border-border/70 bg-background/55 p-4 text-sm">
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Recipient Account</span>
                    <span className="font-mono text-cyan-300">
                      {completedTx.counterpartyAccount}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Intrabank Fee</span>
                    <span className="font-mono text-emerald-400">Rp 0</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Category</span>
                    <span>{completedTx.category}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Updated Balance</span>
                    <span className="font-mono font-semibold tabular-nums">
                      {formatCurrency(completedTx.balanceAfter)}
                    </span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Timestamp</span>
                    <span className="font-mono text-xs">
                      {formatDateTime(completedTx.createdAt)}
                    </span>
                  </div>
                  <Separator />
                  <div>
                    <p className="text-xs text-muted-foreground">Reference Note</p>
                    <p className="mt-0.5 text-foreground">{completedTx.note}</p>
                  </div>
                </div>

                <div className="flex flex-wrap gap-2.5">
                  <Button
                    variant="outline"
                    onClick={handleCopyReceipt}
                    className="flex-1 gap-1.5"
                  >
                    <Copy className="size-4" />
                    Copy Receipt
                  </Button>
                  <Button
                    variant="outline"
                    onClick={handleDownloadReceipt}
                    className="flex-1 gap-1.5"
                  >
                    <Download className="size-4" />
                    Download .txt
                  </Button>
                </div>

                <div className="flex flex-wrap gap-2.5">
                  <Button
                    onClick={handleStartNewTransfer}
                    className="h-10 flex-1 gap-2 bg-gradient-to-r from-cyan-400 to-sky-500 font-semibold text-slate-950 hover:from-cyan-300 hover:to-sky-400"
                  >
                    <Send className="size-4" />
                    Make Another Transfer
                  </Button>
                  <Link href="/dashboard" className="flex-1">
                    <Button variant="secondary" className="h-10 w-full">
                      Back to Overview
                    </Button>
                  </Link>
                </div>
              </CardContent>
            </Card>
          ) : (
            <Card className="glass-panel border-border/70">
              <CardHeader>
                <CardTitle className="font-heading text-lg">
                  Transfer Details
                </CardTitle>
                <CardDescription>
                  Verify the recipient DigiBank account, enter the amount, and
                  sign with your 6-digit PIN.
                </CardDescription>
              </CardHeader>

              <CardContent className="space-y-6">
                {/* Step 1: Recipient Account Verification */}
                <div className="space-y-2.5">
                  <Label htmlFor="recipientAccount">
                    Recipient DigiBank Account Number or Handle
                  </Label>
                  <div className="flex gap-2">
                    <div className="relative flex-1">
                      <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
                      <Input
                        id="recipientAccount"
                        placeholder="e.g. DBK-4410-7721 or elena.v"
                        value={accountQuery}
                        onChange={(e) => {
                          setAccountQuery(e.target.value)
                          if (
                            verifiedRecipient &&
                            e.target.value.toUpperCase() !==
                              verifiedRecipient.accountNumber
                          ) {
                            setVerifiedRecipient(null)
                          }
                        }}
                        onKeyDown={(e) => {
                          if (e.key === "Enter") {
                            e.preventDefault()
                            handleLookup()
                          }
                        }}
                        className="h-10 bg-background/60 pl-9 font-mono text-sm"
                      />
                    </div>
                    <Button
                      type="button"
                      variant="secondary"
                      disabled={lookupLoading || !accountQuery.trim()}
                      onClick={() => handleLookup()}
                      className="h-10 gap-1.5 border border-cyan-400/25 px-4"
                    >
                      {lookupLoading ? (
                        <Loader2 className="size-4 animate-spin" />
                      ) : (
                        <UserCheck className="size-4 text-cyan-400" />
                      )}
                      Verify
                    </Button>
                  </div>

                  {lookupError && (
                    <p className="text-xs text-destructive">{lookupError}</p>
                  )}

                  {verifiedRecipient && (
                    <div className="flex items-center justify-between rounded-xl border border-emerald-400/30 bg-emerald-500/10 p-3.5">
                      <div className="flex items-center gap-3">
                        <div
                          className={cn(
                            "flex size-10 items-center justify-center rounded-xl bg-gradient-to-br font-heading text-xs font-bold text-white",
                            verifiedRecipient.avatarColor
                          )}
                        >
                          {getInitials(verifiedRecipient.fullName)}
                        </div>
                        <div>
                          <div className="flex items-center gap-2">
                            <p className="text-sm font-semibold text-foreground">
                              {verifiedRecipient.fullName}
                            </p>
                            <Badge
                              variant="secondary"
                              className="bg-emerald-500/20 font-mono text-[10px] text-emerald-300"
                            >
                              VERIFIED
                            </Badge>
                          </div>
                          <p className="font-mono text-xs text-muted-foreground">
                            {verifiedRecipient.accountNumber} • @
                            {verifiedRecipient.username}
                          </p>
                        </div>
                      </div>
                      <CheckCircle2 className="size-5 shrink-0 text-emerald-400" />
                    </div>
                  )}
                </div>

                {/* Step 2: Amount, Category & Note */}
                <form onSubmit={handleOpenConfirm} className="space-y-5">
                  <div className="space-y-2">
                    <div className="flex items-center justify-between">
                      <Label htmlFor="amount">Transfer Amount (IDR)</Label>
                      <span className="font-mono text-xs text-muted-foreground tabular-nums">
                        Available: {formatCurrency(user.balance)}
                      </span>
                    </div>

                    <div className="relative">
                      <span className="pointer-events-none absolute top-1/2 left-4 -translate-y-1/2 font-mono text-lg font-semibold text-cyan-400">
                        Rp
                      </span>
                      <Input
                        id="amount"
                        type="number"
                        step="1000"
                        min="1000"
                        placeholder="0"
                        value={amountInput}
                        onChange={(e) => setAmountInput(e.target.value)}
                        className="h-14 bg-background/60 pl-12 font-mono text-2xl font-bold tabular-nums"
                      />
                    </div>

                    {/* Quick Amount Chips */}
                    <div className="flex flex-wrap gap-2 pt-1">
                      {QUICK_AMOUNTS.map((amt) => (
                        <button
                          key={amt}
                          type="button"
                          onClick={() => setAmountInput(String(amt))}
                          className={cn(
                            "rounded-lg border px-3 py-1 font-mono text-xs transition tabular-nums",
                            parsedAmount === amt
                              ? "border-cyan-400/60 bg-cyan-500/15 text-cyan-200"
                              : "border-border/70 bg-background/40 text-muted-foreground hover:border-cyan-400/40 hover:text-foreground"
                          )}
                        >
                          {formatCurrency(amt)}
                        </button>
                      ))}
                    </div>

                    {amountInput && parsedAmount > user.balance && (
                      <p className="text-xs text-destructive">
                        Amount exceeds your available balance (
                        {formatCurrency(user.balance)}).
                      </p>
                    )}
                  </div>

                  <div className="grid gap-4 sm:grid-cols-2">
                    <div className="space-y-1.5">
                      <Label>Transfer Category</Label>
                      <Select
                        value={category}
                        onValueChange={(val) => {
                          if (val) setCategory(val as TransferCategory)
                        }}
                      >
                        <SelectTrigger className="h-10 w-full bg-background/60">
                          <SelectValue placeholder="Choose category" />
                        </SelectTrigger>
                        <SelectContent>
                          {CATEGORIES.map((cat) => (
                            <SelectItem key={cat} value={cat}>
                              {cat}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    </div>

                    <div className="space-y-1.5">
                      <Label>Estimated Settlement</Label>
                      <div className="flex h-10 items-center justify-between rounded-lg border border-border/70 bg-background/40 px-3 font-mono text-xs">
                        <span className="text-emerald-400">Instant (&lt;1s)</span>
                        <span className="text-muted-foreground">Fee: Rp 0</span>
                      </div>
                    </div>
                  </div>

                  <div className="space-y-1.5">
                    <Label htmlFor="note">Transfer Note / Reference</Label>
                    <Textarea
                      id="note"
                      rows={2}
                      placeholder="e.g. Monthly design sprint invoice or dinner split"
                      value={note}
                      onChange={(e) => setNote(e.target.value)}
                      className="resize-none bg-background/60"
                    />
                  </div>

                  {/* Preview strip */}
                  <div className="flex items-center justify-between rounded-xl border border-border/60 bg-background/40 px-4 py-3 text-xs">
                    <span className="text-muted-foreground">
                      Projected Balance After Transfer
                    </span>
                    <span className="font-mono text-sm font-semibold text-foreground tabular-nums">
                      {formatCurrency(remainingBalance)}
                    </span>
                  </div>

                  <Button
                    type="submit"
                    disabled={
                      !verifiedRecipient || !isAmountValid || user.cardFrozen
                    }
                    className="h-11 w-full gap-2 rounded-xl bg-gradient-to-r from-cyan-400 via-sky-400 to-indigo-500 font-semibold text-slate-950 shadow-lg shadow-cyan-500/20 hover:opacity-95"
                  >
                    <ShieldCheck className="size-4" />
                    Review &amp; Authorize Transfer
                    <ArrowRight className="size-4" />
                  </Button>
                </form>
              </CardContent>
            </Card>
          )}
        </div>

        {/* Right Sidebar: Source Account + Verified DigiBank Directory */}
        <div className="space-y-6 lg:col-span-5">
          {/* Source Account Summary */}
          <Card className="glass-panel border-border/70">
            <CardHeader className="pb-3">
              <CardDescription className="flex items-center gap-1.5 font-mono text-xs uppercase">
                <Wallet className="size-3.5 text-cyan-400" />
                Source Vault
              </CardDescription>
              <CardTitle className="font-heading text-2xl tabular-nums">
                {formatCurrency(user.balance)}
              </CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="flex items-center justify-between rounded-xl bg-background/50 px-3.5 py-2.5 text-xs">
                <span className="text-muted-foreground">Account</span>
                <span className="font-mono text-cyan-300">
                  {user.accountNumber}
                </span>
              </div>

              <div className="space-y-1.5">
                <div className="flex items-center justify-between text-xs">
                  <span className="text-muted-foreground">
                    Daily Limit Capacity
                  </span>
                  <span className="font-mono tabular-nums">
                    {formatCurrency(user.dailyTransferLimit)}
                  </span>
                </div>
                <Progress
                  value={Math.min(
                    100,
                    Math.round(
                      ((parsedAmount || 0) / user.dailyTransferLimit) * 100
                    )
                  )}
                  className="h-1.5"
                />
              </div>
            </CardContent>
          </Card>

          {/* Verified DigiBank Directory */}
          <Card className="glass-panel border-border/70">
            <CardHeader className="pb-3">
              <div className="flex items-center justify-between">
                <CardTitle className="font-heading text-base">
                  DigiBank Member Directory
                </CardTitle>
                <Badge variant="outline" className="font-mono text-[10px]">
                  {recipients.length} Accounts
                </Badge>
              </div>
              <CardDescription>
                Click a verified DigiBank account to populate the recipient field.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-2">
              {recipients.map((item) => {
                const selected =
                  verifiedRecipient?.accountNumber === item.accountNumber
                return (
                  <button
                    key={item.accountNumber}
                    type="button"
                    onClick={() => handleSelectDirectory(item)}
                    className={cn(
                      "flex w-full items-center justify-between gap-3 rounded-xl border p-3 text-left transition",
                      selected
                        ? "border-cyan-400/50 bg-cyan-500/10"
                        : "border-border/60 bg-background/40 hover:border-cyan-400/35 hover:bg-accent/40"
                    )}
                  >
                    <div className="flex min-w-0 items-center gap-3">
                      <div
                        className={cn(
                          "flex size-9 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br font-heading text-xs font-bold text-white",
                          item.avatarColor
                        )}
                      >
                        {getInitials(item.fullName)}
                      </div>
                      <div className="min-w-0">
                        <p className="truncate text-sm font-semibold text-foreground">
                          {item.fullName}
                        </p>
                        <p className="truncate font-mono text-[11px] text-muted-foreground">
                          {item.accountNumber}
                        </p>
                      </div>
                    </div>

                    <Badge
                      variant="secondary"
                      className="shrink-0 font-mono text-[10px]"
                    >
                      {item.tier}
                    </Badge>
                  </button>
                )
              })}
            </CardContent>
          </Card>
        </div>
      </div>

      {/* PIN Confirmation Dialog */}
      <Dialog open={confirmOpen} onOpenChange={setConfirmOpen}>
        <DialogContent className="glass-panel max-w-md border-border/80 sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2 font-heading text-lg">
              <KeyRound className="size-5 text-cyan-400" />
              Authorize Intrabank Transfer
            </DialogTitle>
            <DialogDescription>
              Review the details below and enter your 6-digit security PIN to
              sign this settlement.
            </DialogDescription>
          </DialogHeader>

          {verifiedRecipient && (
            <form onSubmit={handleConfirmTransfer} className="space-y-4">
              <div className="space-y-2 rounded-xl border border-border/70 bg-background/60 p-4 text-sm">
                <div className="flex justify-between">
                  <span className="text-muted-foreground">Recipient</span>
                  <span className="font-semibold">
                    {verifiedRecipient.fullName}
                  </span>
                </div>
                <div className="flex justify-between">
                  <span className="text-muted-foreground">Account</span>
                  <span className="font-mono text-xs text-cyan-300">
                    {verifiedRecipient.accountNumber}
                  </span>
                </div>
                <div className="flex justify-between">
                  <span className="text-muted-foreground">Amount</span>
                  <span className="font-mono text-base font-bold text-foreground tabular-nums">
                    {formatCurrency(parsedAmount || 0)}
                  </span>
                </div>
                <div className="flex justify-between">
                  <span className="text-muted-foreground">Intrabank Fee</span>
                  <span className="font-mono text-emerald-400">Rp 0</span>
                </div>
                <Separator />
                <div className="flex justify-between font-medium">
                  <span>Total Deduction</span>
                  <span className="font-mono text-cyan-300 tabular-nums">
                    {formatCurrency(parsedAmount || 0)}
                  </span>
                </div>
              </div>

              <div className="space-y-1.5">
                <div className="flex items-center justify-between">
                  <Label htmlFor="transferPin">6-Digit Security PIN</Label>
                  {isMockMode && (
                    <span className="inline-flex items-center gap-1 font-mono text-[11px] text-cyan-300">
                      <Sparkles className="size-3" />
                      Demo PIN: {DEMO_CREDENTIALS.pin}
                    </span>
                  )}
                </div>
                <Input
                  id="transferPin"
                  type="password"
                  inputMode="numeric"
                  maxLength={6}
                  autoFocus
                  placeholder="••••••"
                  value={pin}
                  onChange={(e) =>
                    setPin(e.target.value.replace(/\D/g, "").slice(0, 6))
                  }
                  className="h-11 bg-background/70 text-center font-mono text-lg tracking-[0.5em]"
                />
                {pinError && (
                  <p className="text-xs text-destructive">{pinError}</p>
                )}
              </div>

              <DialogFooter>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => setConfirmOpen(false)}
                  disabled={transferSubmitting}
                >
                  Cancel
                </Button>
                <Button
                  type="submit"
                  disabled={transferSubmitting || pin.length !== 6}
                  className="gap-1.5 bg-gradient-to-r from-cyan-400 to-sky-500 font-semibold text-slate-950 hover:from-cyan-300 hover:to-sky-400"
                >
                  {transferSubmitting ? (
                    <>
                      <Loader2 className="size-4 animate-spin" />
                      Settling...
                    </>
                  ) : (
                    <>
                      <Send className="size-4" />
                      Confirm &amp; Send
                    </>
                  )}
                </Button>
              </DialogFooter>
            </form>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}

export default function TransferPage() {
  return (
    <React.Suspense
      fallback={
        <div className="flex h-64 items-center justify-center text-sm text-muted-foreground">
          Loading transfer terminal...
        </div>
      }
    >
      <IntrabankTransferContent />
    </React.Suspense>
  )
}
