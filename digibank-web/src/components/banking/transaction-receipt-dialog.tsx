"use client"

import {
  ArrowDownLeft,
  ArrowUpRight,
  CheckCircle2,
  Copy,
} from "lucide-react"
import { toast } from "sonner"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { formatCurrency, formatDateTime } from "@/lib/digibank/format"
import type { Transaction } from "@/lib/digibank/types"

interface TransactionReceiptDialogProps {
  transaction: Transaction | null
  open: boolean
  onOpenChange: (open: boolean) => void
  ownAccountNumber: string
}

export function TransactionReceiptDialog({
  transaction,
  open,
  onOpenChange,
  ownAccountNumber,
}: TransactionReceiptDialogProps) {
  if (!transaction) return null

  const isCredit = transaction.type === "CREDIT"

  const copyReceipt = async () => {
    const lines = [
      "DIGIBANK DIGITAL RECEIPT",
      `Reference: ${transaction.referenceCode}`,
      `Status: ${transaction.status}`,
      `Type: ${isCredit ? "Inbound Intrabank Credit" : "Outbound Intrabank Transfer"}`,
      `Amount: ${formatCurrency(transaction.amount)}`,
      `Fee: ${formatCurrency(transaction.fee)}`,
      `Counterparty: ${transaction.counterpartyName} (${transaction.counterpartyAccount})`,
      `Account: ${ownAccountNumber}`,
      `Category: ${transaction.category}`,
      `Note: ${transaction.note}`,
      `Timestamp: ${formatDateTime(transaction.createdAt)}`,
    ].join("\n")

    try {
      await navigator.clipboard.writeText(lines)
      toast.success("Digital receipt copied to clipboard")
    } catch {
      toast.error("Unable to copy receipt")
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="glass-panel max-w-md border-border/80 sm:max-w-md">
        <DialogHeader>
          <div className="flex items-center gap-2">
            <div
              className={`flex size-9 items-center justify-center rounded-xl ${
                isCredit
                  ? "bg-emerald-500/15 text-emerald-400"
                  : "bg-cyan-500/15 text-cyan-300"
              }`}
            >
              {isCredit ? (
                <ArrowDownLeft className="size-4" />
              ) : (
                <ArrowUpRight className="size-4" />
              )}
            </div>
            <div>
              <DialogTitle className="font-heading text-base">
                Transaction Receipt
              </DialogTitle>
              <DialogDescription className="font-mono text-xs">
                {transaction.referenceCode}
              </DialogDescription>
            </div>
          </div>
        </DialogHeader>

        <div className="space-y-4 py-1">
          <div className="rounded-2xl border border-border/70 bg-background/60 p-4 text-center">
            <Badge
              variant="secondary"
              className="mb-2 gap-1 bg-emerald-500/15 font-mono text-[10px] text-emerald-300"
            >
              <CheckCircle2 className="size-3" />
              {transaction.status}
            </Badge>
            <p
              className={`font-mono text-3xl font-bold tabular-nums ${
                isCredit ? "text-emerald-400" : "text-foreground"
              }`}
            >
              {isCredit ? "+" : "-"}
              {formatCurrency(transaction.amount)}
            </p>
            <p className="mt-1 text-xs text-muted-foreground">
              {formatDateTime(transaction.createdAt)}
            </p>
          </div>

          <div className="space-y-2.5 text-sm">
            <div className="flex items-center justify-between">
              <span className="text-muted-foreground">
                {isCredit ? "Sender" : "Recipient"}
              </span>
              <span className="font-medium text-foreground">
                {transaction.counterpartyName}
              </span>
            </div>
            <div className="flex items-center justify-between">
              <span className="text-muted-foreground">Account Number</span>
              <span className="font-mono text-xs text-cyan-300">
                {transaction.counterpartyAccount}
              </span>
            </div>
            <div className="flex items-center justify-between">
              <span className="text-muted-foreground">Category</span>
              <Badge variant="outline" className="font-normal">
                {transaction.category}
              </Badge>
            </div>
            <div className="flex items-center justify-between">
              <span className="text-muted-foreground">Intrabank Fee</span>
              <span className="font-mono text-emerald-400">Rp 0</span>
            </div>
            <div className="flex items-center justify-between">
              <span className="text-muted-foreground">Balance After</span>
              <span className="font-mono tabular-nums">
                {formatCurrency(transaction.balanceAfter)}
              </span>
            </div>
            <Separator className="my-1" />
            <div>
              <p className="text-xs text-muted-foreground">Note / Reference</p>
              <p className="mt-0.5 text-sm text-foreground">{transaction.note}</p>
            </div>
          </div>
        </div>

        <DialogFooter showCloseButton>
          <Button
            variant="outline"
            onClick={copyReceipt}
            className="gap-1.5 border-cyan-400/30 hover:bg-cyan-500/10"
          >
            <Copy className="size-3.5" />
            Copy Receipt
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
