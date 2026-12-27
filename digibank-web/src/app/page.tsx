"use client";

import * as React from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  ArrowRight,
  ArrowUpRight,
  CheckCircle2,
  Cpu,
  Fingerprint,
  Layers,
  Lock,
  Send,
  ShieldCheck,
  Sparkles,
  UserCheck,
  Zap,
} from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { DigiBankLogo } from "@/components/brand/digibank-logo";
import { ThemeToggle } from "@/components/brand/theme-toggle";
import { VirtualCard } from "@/components/brand/virtual-card";
import { useAuth } from "@/components/providers/auth-provider";
import { DEMO_CREDENTIALS } from "@/lib/digibank/config";

const MVP_FEATURES = [
  {
    icon: UserCheck,
    tag: "01 // ONBOARDING",
    title: "Instant Account Registration",
    description:
      "Create a verified DigiBank identity in seconds with automated DBK account provisioning, password strength checks, and a 6-digit transfer PIN.",
    href: "/register",
    accent: "from-cyan-400/20 to-sky-500/5 border-cyan-400/20 text-cyan-300",
  },
  {
    icon: Fingerprint,
    tag: "02 // ACCESS CONTROL",
    title: "Zero-Friction Secure Login",
    description:
      "Authenticate using email, username, or DigiBank account number with token-based session handling ready for your digibank API backend.",
    href: "/login",
    accent:
      "from-indigo-400/20 to-violet-500/5 border-indigo-400/20 text-indigo-300",
  },
  {
    icon: Send,
    tag: "03 // INSTANT RAIL",
    title: "Intrabank Transfer Engine",
    description:
      "Verify DigiBank recipients in real time, transfer funds with 0% intrabank fee, confirm with 6-digit PIN, and generate immutable digital receipts.",
    href: "/transfer",
    accent:
      "from-emerald-400/20 to-teal-500/5 border-emerald-400/20 text-emerald-300",
  },
  {
    icon: ShieldCheck,
    tag: "04 // IDENTITY VAULT",
    title: "Profile & Security Controls",
    description:
      "Update personal details, customize avatar identity, rotate login credentials or transfer PIN, and toggle instant card vault protection.",
    href: "/profile",
    accent:
      "from-amber-400/20 to-orange-500/5 border-amber-400/20 text-amber-300",
  },
] as const;

export default function LandingPage() {
  const router = useRouter();
  const { isAuthenticated, login, isMockMode } = useAuth();
  const [demoLoading, setDemoLoading] = React.useState(false);

  const handleDemoLaunch = async () => {
    setDemoLoading(true);
    try {
      await login({
        identifier: DEMO_CREDENTIALS.email,
        password: DEMO_CREDENTIALS.password,
      });
      toast.success("Entered DigiBank Demo Vault", {
        description: "Signed in as Alex Mercer (DBK-8842-1094)",
      });
      router.push("/dashboard");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to start demo");
    } finally {
      setDemoLoading(false);
    }
  };

  return (
    <div className="relative flex min-h-screen flex-col overflow-x-clip bg-background">
      {/* Ambient futuristic backdrop */}
      <div className="pointer-events-none fixed inset-0 cyber-radial-glow" />
      <div className="pointer-events-none fixed inset-0 cyber-grid opacity-70" />

      {/* Header */}
      <header className="sticky top-0 z-40 border-b border-border/60 bg-background/75 backdrop-blur-xl">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4 sm:px-6">
          <Link href="/" className="focus:outline-none">
            <DigiBankLogo showSubtitle />
          </Link>

          <nav className="hidden items-center gap-6 text-sm text-muted-foreground md:flex">
            <a href="#features" className="transition hover:text-foreground">
              MVP Modules
            </a>
            <a
              href="#architecture"
              className="transition hover:text-foreground"
            >
              Client Architecture
            </a>
            <Link href="/login" className="transition hover:text-foreground">
              Demo Vault
            </Link>
          </nav>

          <div className="flex items-center gap-2.5">
            <ThemeToggle />
            {isAuthenticated ? (
              <Link href="/dashboard">
                <Button className="gap-1.5 bg-gradient-to-r from-cyan-400 to-sky-500 font-semibold text-slate-950 hover:from-cyan-300 hover:to-sky-400">
                  Open Dashboard
                  <ArrowRight className="size-4" />
                </Button>
              </Link>
            ) : (
              <>
                <Link href="/login">
                  <Button variant="ghost" className="hidden sm:inline-flex">
                    Sign In
                  </Button>
                </Link>
                <Link href="/register">
                  <Button className="gap-1.5 bg-gradient-to-r from-cyan-400 to-sky-500 font-semibold text-slate-950 shadow-lg shadow-cyan-500/20 hover:from-cyan-300 hover:to-sky-400">
                    Open Account
                    <ArrowUpRight className="size-4" />
                  </Button>
                </Link>
              </>
            )}
          </div>
        </div>
      </header>

      {/* Hero Section */}
      <main className="relative z-10 flex-1">
        <section className="mx-auto max-w-6xl px-4 pt-14 pb-20 sm:px-6 lg:pt-24 lg:pb-28">
          <div className="grid items-center gap-12 lg:grid-cols-12">
            {/* Left copy */}
            <div className="space-y-7 lg:col-span-6">
              <div className="inline-flex items-center gap-2 rounded-full border border-cyan-400/25 bg-cyan-500/10 px-3.5 py-1.5 text-xs font-medium text-cyan-300">
                <span className="relative flex size-2">
                  <span className="absolute inline-flex size-full animate-ping rounded-full bg-cyan-400 opacity-75" />
                  <span className="relative inline-flex size-2 rounded-full bg-cyan-400" />
                </span>
                <span className="font-mono tracking-wide">
                  DIGIBANK WEB CLIENT •{" "}
                  {isMockMode ? "INTERACTIVE SANDBOX" : "LIVE API"}
                </span>
              </div>

              <h1 className="font-heading text-4xl leading-[1.08] font-bold tracking-tight sm:text-5xl lg:text-6xl">
                Banking Engineered for the{" "}
                <span className="text-gradient-cyber">Next Decade.</span>
              </h1>

              <p className="max-w-xl text-base leading-relaxed text-muted-foreground sm:text-lg">
                A futuristic digital banking web client built with Next.js and
                shadcn/ui—crafted for real-time intrabank transfers, instant
                account onboarding, and seamless integration with your DigiBank
                backend.
              </p>

              <div className="flex flex-wrap items-center gap-3 pt-1">
                <Link href="/register">
                  <Button
                    size="lg"
                    className="h-11 gap-2 rounded-xl bg-gradient-to-r from-cyan-400 via-sky-400 to-indigo-500 px-6 font-semibold text-slate-950 shadow-xl shadow-cyan-500/20 hover:opacity-95"
                  >
                    Create DigiBank Account
                    <ArrowRight className="size-4" />
                  </Button>
                </Link>

                <Button
                  size="lg"
                  variant="outline"
                  onClick={handleDemoLaunch}
                  disabled={demoLoading}
                  className="h-11 gap-2 rounded-xl border-cyan-400/30 bg-card/50 px-5 backdrop-blur-md hover:border-cyan-400/60 hover:bg-cyan-500/10"
                >
                  <Sparkles className="size-4 text-cyan-400" />
                  {demoLoading ? "Entering Vault..." : "Try Live Demo"}
                </Button>
              </div>

              {/* Telemetry Metrics */}
              <div className="grid grid-cols-3 gap-4 border-t border-border/60 pt-6">
                <div>
                  <p className="font-mono text-2xl font-bold text-foreground tabular-nums">
                    &lt;400ms
                  </p>
                  <p className="text-xs text-muted-foreground">
                    Intrabank finality
                  </p>
                </div>
                <div>
                  <p className="font-mono text-2xl font-bold text-emerald-400 tabular-nums">
                    Rp 0
                  </p>
                  <p className="text-xs text-muted-foreground">
                    Internal rail fee
                  </p>
                </div>
                <div>
                  <p className="font-mono text-2xl font-bold text-cyan-400 tabular-nums">
                    AES-256
                  </p>
                  <p className="text-xs text-muted-foreground">
                    PIN + Token guard
                  </p>
                </div>
              </div>
            </div>

            {/* Right visual showcase */}
            <div className="relative lg:col-span-6">
              <div className="relative mx-auto max-w-[460px]">
                {/* Ambient Glow behind card */}
                <div className="pointer-events-none absolute -inset-6 rounded-3xl bg-gradient-to-tr from-cyan-500/20 via-indigo-500/15 to-emerald-400/15 blur-3xl" />

                {/* Holographic Card */}
                <VirtualCard
                  holderName="Alex Mercer"
                  accountNumber="DBK-8842-1094"
                  cardLastFour="9420"
                  cardExpiry="08/30"
                  tier="Quantum Black"
                  className="relative z-10 mx-auto"
                />

                {/* Floating Live Settlement Card */}
                <div className="glass-panel relative z-20 -mt-6 ml-auto w-[90%] rounded-2xl p-4 sm:w-[82%]">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-2.5">
                      <div className="flex size-9 items-center justify-center rounded-xl bg-emerald-500/15 text-emerald-400">
                        <Zap className="size-4" />
                      </div>
                      <div>
                        <p className="text-xs font-semibold text-foreground">
                          Intrabank Transfer Settled
                        </p>
                        <p className="font-mono text-[11px] text-muted-foreground">
                          DBK-8842-1094 → DBK-4410-7721
                        </p>
                      </div>
                    </div>
                    <div className="text-right">
                      <p className="font-mono text-sm font-bold text-emerald-400 tabular-nums">
                        Rp 2.500.000
                      </p>
                      <Badge
                        variant="secondary"
                        className="mt-0.5 bg-emerald-500/15 font-mono text-[10px] text-emerald-300"
                      >
                        0.32s • FREE
                      </Badge>
                    </div>
                  </div>
                </div>

                {/* Floating API Status Pill */}
                <div className="glass-panel relative z-20 mt-3 mr-auto flex w-fit items-center gap-2.5 rounded-xl px-3.5 py-2">
                  <Lock className="size-3.5 text-cyan-400" />
                  <span className="font-mono text-[11px] text-muted-foreground">
                    Endpoint Ready:{" "}
                    <span className="text-foreground">
                      /api/v1/transfers/intrabank
                    </span>
                  </span>
                </div>
              </div>
            </div>
          </div>
        </section>

        {/* MVP Modules Grid */}
        <section
          id="features"
          className="mx-auto max-w-6xl border-t border-border/50 px-4 py-20 sm:px-6"
        >
          <div className="mb-12 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
            <div className="space-y-2">
              <p className="font-mono text-xs tracking-[0.2em] text-cyan-400 uppercase">
                Core MVP Capabilities
              </p>
              <h2 className="font-heading text-3xl font-bold tracking-tight sm:text-4xl">
                Built for Real Digital Banking Workflows
              </h2>
            </div>
            <p className="max-w-md text-sm text-muted-foreground">
              Every core banking flow works end-to-end out of the box—complete
              with live ledger persistence, validation, and digital receipts.
            </p>
          </div>

          <div className="grid gap-5 md:grid-cols-2">
            {MVP_FEATURES.map((feature) => {
              const Icon = feature.icon;
              return (
                <Card
                  key={feature.title}
                  className="glass-panel group border-border/60 transition-all duration-300 hover:border-cyan-400/40"
                >
                  <CardContent className="flex h-full flex-col justify-between gap-6 p-6">
                    <div className="space-y-4">
                      <div className="flex items-center justify-between">
                        <div
                          className={`flex size-11 items-center justify-center rounded-xl border bg-gradient-to-br ${feature.accent}`}
                        >
                          <Icon className="size-5" />
                        </div>
                        <span className="font-mono text-[11px] tracking-wider text-muted-foreground">
                          {feature.tag}
                        </span>
                      </div>
                      <div className="space-y-2">
                        <h3 className="font-heading text-xl font-semibold text-foreground">
                          {feature.title}
                        </h3>
                        <p className="text-sm leading-relaxed text-muted-foreground">
                          {feature.description}
                        </p>
                      </div>
                    </div>

                    <Link
                      href={feature.href}
                      className="inline-flex items-center gap-1.5 text-sm font-medium text-cyan-400 transition group-hover:translate-x-1"
                    >
                      Explore module
                      <ArrowRight className="size-4" />
                    </Link>
                  </CardContent>
                </Card>
              );
            })}
          </div>
        </section>

        {/* Client Architecture Section */}
        <section
          id="architecture"
          className="mx-auto max-w-6xl border-t border-border/50 px-4 py-20 sm:px-6"
        >
          <div className="glass-panel relative overflow-hidden rounded-3xl p-8 sm:p-10">
            <div className="grid items-center gap-8 lg:grid-cols-12">
              <div className="space-y-4 lg:col-span-7">
                <div className="inline-flex items-center gap-2 rounded-full border border-indigo-400/30 bg-indigo-500/10 px-3 py-1 font-mono text-xs text-indigo-300">
                  <Cpu className="size-3.5" />
                  PLUG-AND-PLAY DIGIBANK CLIENT
                </div>
                <h2 className="font-heading text-2xl font-bold sm:text-3xl">
                  Ready to Connect to Your DigiBank Backend
                </h2>
                <p className="text-sm leading-relaxed text-muted-foreground sm:text-base">
                  All authentication, intrabank transfer, recipient lookup, and
                  profile endpoints are cleanly abstracted in{" "}
                  <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-xs text-cyan-300">
                    src/lib/digibank/api-client.ts
                  </code>
                  . Toggle between the built-in portfolio sandbox and your live
                  REST API with a single environment variable.
                </p>

                <ul className="grid gap-2.5 pt-2 text-sm text-muted-foreground sm:grid-cols-2">
                  {[
                    "Typed REST contracts & Bearer token auth",
                    "Local interactive sandbox for portfolio demos",
                    "Real-time recipient verification & PIN guard",
                    "Responsive dark-first shadcn/ui architecture",
                  ].map((item) => (
                    <li key={item} className="flex items-center gap-2">
                      <CheckCircle2 className="size-4 shrink-0 text-emerald-400" />
                      <span>{item}</span>
                    </li>
                  ))}
                </ul>
              </div>

              <div className="lg:col-span-5">
                <div className="rounded-2xl border border-border/80 bg-slate-950/90 p-5 font-mono text-xs text-slate-300 shadow-inner">
                  <div className="mb-3 flex items-center justify-between border-b border-white/10 pb-2.5">
                    <span className="flex items-center gap-2 text-cyan-300">
                      <Layers className="size-3.5" />
                      .env.local
                    </span>
                    <span className="text-[10px] text-slate-500">
                      REST CLIENT CONFIG
                    </span>
                  </div>
                  <pre className="overflow-x-auto leading-6 text-slate-300">
                    <code>
                      <span className="text-slate-500">
                        # Switch to your live digibank server
                      </span>
                      {"\n"}
                      <span className="text-cyan-300">
                        NEXT_PUBLIC_USE_MOCK_API
                      </span>
                      =<span className="text-emerald-300">false</span>
                      {"\n"}
                      <span className="text-cyan-300">
                        NEXT_PUBLIC_API_BASE_URL
                      </span>
                      =
                      <span className="text-amber-300">
                        http://localhost:8080/api/v1
                      </span>
                    </code>
                  </pre>
                </div>
              </div>
            </div>
          </div>
        </section>
      </main>

      {/* Footer */}
      <footer className="relative z-10 border-t border-border/50 bg-background/70 backdrop-blur-md">
        <div className="mx-auto flex max-w-6xl flex-col items-center justify-between gap-4 px-4 py-8 text-xs text-muted-foreground sm:flex-row sm:px-6">
          <DigiBankLogo size="sm" />
          <p className="font-mono">created by @regiewby</p>
          <div className="flex items-center gap-4">
            <Link href="/login" className="hover:text-foreground">
              Login
            </Link>
            <Link href="/register" className="hover:text-foreground">
              Register
            </Link>
            <Link href="/dashboard" className="hover:text-foreground">
              Dashboard
            </Link>
          </div>
        </div>
      </footer>
    </div>
  );
}
