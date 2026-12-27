"use client"

import { Copy, Snowflake, Wifi } from "lucide-react"
import { toast } from "sonner"
import { cn } from "@/lib/utils"
import type { AccountTier } from "@/lib/digibank/types"

interface VirtualCardProps {
  holderName: string
  accountNumber: string
  cardLastFour?: string
  cardExpiry?: string
  tier?: AccountTier
  frozen?: boolean
  hideNumber?: boolean
  className?: string
}

export function VirtualCard({
  holderName,
  accountNumber,
  cardLastFour = "9420",
  cardExpiry = "08/30",
  tier = "Quantum Black",
  frozen = false,
  hideNumber = false,
  className,
}: VirtualCardProps) {
  const displayName = holderName.trim() || "YOUR FULL NAME"

  const handleCopyAccount = async () => {
    try {
      await navigator.clipboard.writeText(accountNumber)
      toast.success("Account number copied", {
        description: accountNumber,
      })
    } catch {
      toast.error("Unable to copy account number")
    }
  }

  return (
    <div
      className={cn(
        "holo-card group relative aspect-[1.586/1] w-full max-w-[420px] rounded-2xl p-6 text-white transition-transform duration-300 hover:-translate-y-0.5 select-none",
        frozen && "saturate-50",
        className
      )}
    >
      {/* Subtle geometric circuit lines */}
      <div
        className="pointer-events-none absolute inset-0 opacity-20"
        style={{
          backgroundImage:
            "radial-gradient(circle at 82% 24%, rgba(56,232,255,0.45) 0, transparent 42%), linear-gradient(rgba(255,255,255,0.06) 1px, transparent 1px), linear-gradient(90deg, rgba(255,255,255,0.06) 1px, transparent 1px)",
          backgroundSize: "100% 100%, 28px 28px, 28px 28px",
        }}
      />

      {frozen && (
        <div className="absolute inset-0 z-20 flex flex-col items-center justify-center rounded-2xl bg-slate-950/65 backdrop-blur-[3px]">
          <div className="flex items-center gap-2 rounded-full border border-cyan-400/40 bg-cyan-500/15 px-3.5 py-1.5 text-xs font-medium tracking-wider text-cyan-200 uppercase">
            <Snowflake className="size-3.5" />
            Vault Locked
          </div>
          <p className="mt-2 text-xs text-slate-300">
            Outgoing transfers temporarily paused
          </p>
        </div>
      )}

      <div className="relative z-10 flex h-full flex-col justify-between">
        {/* Top Row */}
        <div className="flex items-start justify-between">
          <div>
            <div className="flex items-center gap-2">
              <span className="font-heading text-sm font-bold tracking-wider">
                DIGI<span className="text-cyan-300">BANK</span>
              </span>
              <span className="rounded-full border border-white/15 bg-white/10 px-2 py-0.5 font-mono text-[10px] tracking-wider text-cyan-200 uppercase">
                {tier}
              </span>
            </div>
            <p className="mt-1 font-mono text-[10px] tracking-[0.22em] text-slate-300/75 uppercase">
              Virtual Metal • Instant Rail
            </p>
          </div>
          <Wifi className="size-5 rotate-90 text-cyan-200/80" />
        </div>

        {/* Middle Row: EMV Chip + Card Number */}
        <div className="space-y-3">
          <div className="flex items-center justify-between">
            {/* Futuristic metallic chip */}
            <div className="h-8 w-11 rounded-md border border-cyan-200/30 bg-gradient-to-br from-slate-200/35 via-cyan-200/20 to-indigo-300/30 p-1">
              <div className="grid size-full grid-cols-3 grid-rows-2 gap-0.5">
                <div className="rounded-[2px] border border-white/25" />
                <div className="rounded-[2px] border border-white/25" />
                <div className="rounded-[2px] border border-white/25" />
                <div className="rounded-[2px] border border-white/25" />
                <div className="rounded-[2px] border border-white/25" />
                <div className="rounded-[2px] border border-white/25" />
              </div>
            </div>

            <button
              type="button"
              onClick={handleCopyAccount}
              className="inline-flex items-center gap-1.5 rounded-full border border-white/15 bg-white/10 px-2.5 py-1 font-mono text-[11px] text-cyan-100 transition hover:bg-white/20"
              title="Copy DigiBank Account Number"
            >
              <span>{accountNumber}</span>
              <Copy className="size-3 opacity-80" />
            </button>
          </div>

          <div className="font-mono text-lg tracking-[0.22em] text-white/95 sm:text-xl tabular-nums">
            {hideNumber
              ? `•••• •••• •••• ${cardLastFour}`
              : `4532 8840 1902 ${cardLastFour}`}
          </div>
        </div>

        {/* Bottom Row */}
        <div className="flex items-end justify-between">
          <div className="min-w-0 pr-4">
            <p className="font-mono text-[9px] tracking-[0.2em] text-slate-300/70 uppercase">
              Card Holder
            </p>
            <p className="truncate font-heading text-sm font-semibold tracking-wide text-white uppercase">
              {displayName}
            </p>
          </div>
          <div className="flex items-end gap-5">
            <div>
              <p className="font-mono text-[9px] tracking-[0.2em] text-slate-300/70 uppercase">
                Valid Thru
              </p>
              <p className="font-mono text-xs font-medium text-white tabular-nums">
                {cardExpiry}
              </p>
            </div>
            <div className="flex items-center">
              <span className="size-6 rounded-full bg-cyan-400/75" />
              <span className="-ml-2.5 size-6 rounded-full bg-indigo-400/75 mix-blend-screen" />
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
