"use client"

import * as React from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import {
  ArrowLeft,
  ArrowRight,
  Copy,
  Eye,
  EyeOff,
  Fingerprint,
  Loader2,
  Lock,
  Shield,
  Sparkles,
} from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Separator } from "@/components/ui/separator"
import { DigiBankLogo } from "@/components/brand/digibank-logo"
import { ThemeToggle } from "@/components/brand/theme-toggle"
import { useAuth } from "@/components/providers/auth-provider"
import { DEMO_CREDENTIALS } from "@/lib/digibank/config"

export default function LoginPage() {
  const router = useRouter()
  const { login, isAuthenticated, isLoading, isMockMode } = useAuth()

  const [identifier, setIdentifier] = React.useState("")
  const [password, setPassword] = React.useState("")
  const [showPassword, setShowPassword] = React.useState(false)
  const [submitting, setSubmitting] = React.useState(false)
  const [demoLoading, setDemoLoading] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  React.useEffect(() => {
    if (!isLoading && isAuthenticated) {
      router.replace("/dashboard")
    }
  }, [isAuthenticated, isLoading, router])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      const user = await login({ identifier, password })
      toast.success(`Welcome back, ${user.fullName}`, {
        description: `Connected to vault ${user.accountNumber}`,
      })
      router.push("/dashboard")
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Authentication failed."
      setError(msg)
      toast.error(msg)
    } finally {
      setSubmitting(false)
    }
  }

  const handleDemoLogin = async () => {
    setError(null)
    setDemoLoading(true)
    try {
      const user = await login({
        identifier: DEMO_CREDENTIALS.email,
        password: DEMO_CREDENTIALS.password,
      })
      toast.success(`Demo Session Active — ${user.fullName}`, {
        description: `Transfer PIN: ${DEMO_CREDENTIALS.pin}`,
      })
      router.push("/dashboard")
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Unable to launch demo."
      setError(msg)
      toast.error(msg)
    } finally {
      setDemoLoading(false)
    }
  }

  const fillDemoFields = () => {
    setIdentifier(DEMO_CREDENTIALS.email)
    setPassword(DEMO_CREDENTIALS.password)
    toast.info("Demo credentials filled")
  }

  return (
    <div className="relative min-h-screen overflow-x-clip bg-background">
      <div className="pointer-events-none fixed inset-0 cyber-radial-glow" />
      <div className="pointer-events-none fixed inset-0 cyber-grid opacity-60" />

      <div className="relative z-10 mx-auto flex min-h-screen max-w-6xl flex-col px-4 py-6 sm:px-6">
        {/* Top bar */}
        <div className="flex items-center justify-between pb-6">
          <Link href="/">
            <DigiBankLogo showSubtitle />
          </Link>
          <div className="flex items-center gap-2">
            <ThemeToggle />
            <Link href="/">
              <Button variant="ghost" size="sm" className="gap-1.5">
                <ArrowLeft className="size-4" />
                Back Home
              </Button>
            </Link>
          </div>
        </div>

        <div className="my-auto grid items-center gap-10 py-6 lg:grid-cols-12">
          {/* Left Security Showcase */}
          <div className="space-y-6 lg:col-span-6">
            <div className="space-y-3">
              <div className="inline-flex items-center gap-2 rounded-full border border-cyan-400/25 bg-cyan-500/10 px-3 py-1 font-mono text-xs text-cyan-300">
                <Fingerprint className="size-3.5" />
                ENCRYPTED VAULT ACCESS
              </div>
              <h1 className="font-heading text-3xl font-bold tracking-tight sm:text-4xl lg:text-5xl">
                Access Your{" "}
                <span className="text-gradient-cyber">Command Vault</span>
              </h1>
              <p className="max-w-md text-sm leading-relaxed text-muted-foreground sm:text-base">
                Sign in with your email, handle, or DigiBank account number to
                manage balances, execute instant intrabank transfers, and update
                your profile.
              </p>
            </div>

            {isMockMode && (
              <div className="glass-panel space-y-3 rounded-2xl border-cyan-400/25 p-5">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2 text-xs font-semibold text-cyan-300">
                    <Sparkles className="size-4" />
                    PORTFOLIO DEMO CREDENTIALS
                  </div>
                  <Button
                    type="button"
                    variant="ghost"
                    size="xs"
                    onClick={fillDemoFields}
                    className="gap-1 text-cyan-300 hover:bg-cyan-500/10"
                  >
                    <Copy className="size-3" />
                    Autofill
                  </Button>
                </div>
                <div className="grid grid-cols-2 gap-3 rounded-xl bg-background/50 p-3 font-mono text-xs">
                  <div>
                    <p className="text-[10px] text-muted-foreground uppercase">
                      Email
                    </p>
                    <p className="text-foreground">{DEMO_CREDENTIALS.email}</p>
                  </div>
                  <div>
                    <p className="text-[10px] text-muted-foreground uppercase">
                      Password
                    </p>
                    <p className="text-foreground">{DEMO_CREDENTIALS.password}</p>
                  </div>
                  <div>
                    <p className="text-[10px] text-muted-foreground uppercase">
                      Account Number
                    </p>
                    <p className="text-cyan-300">{DEMO_CREDENTIALS.accountNumber}</p>
                  </div>
                  <div>
                    <p className="text-[10px] text-muted-foreground uppercase">
                      Transfer PIN
                    </p>
                    <p className="text-emerald-300">{DEMO_CREDENTIALS.pin}</p>
                  </div>
                </div>
              </div>
            )}

            <div className="grid grid-cols-2 gap-4">
              <div className="glass-panel rounded-2xl p-4">
                <Shield className="mb-2 size-5 text-cyan-400" />
                <p className="text-sm font-semibold">Bearer Token Auth</p>
                <p className="mt-1 text-xs text-muted-foreground">
                  Structured for seamless JWT integration with your DigiBank API.
                </p>
              </div>
              <div className="glass-panel rounded-2xl p-4">
                <Lock className="mb-2 size-5 text-emerald-400" />
                <p className="text-sm font-semibold">PIN-Signed Transfers</p>
                <p className="mt-1 text-xs text-muted-foreground">
                  Every outgoing intrabank settlement requires 6-digit PIN proof.
                </p>
              </div>
            </div>
          </div>

          {/* Right Login Card */}
          <div className="lg:col-span-6">
            <Card className="glass-panel mx-auto max-w-md border-border/70">
              <CardHeader className="space-y-1">
                <CardTitle className="font-heading text-2xl">
                  Sign In to DigiBank
                </CardTitle>
                <CardDescription>
                  Enter your credentials to unlock your digital banking session.
                </CardDescription>
              </CardHeader>

              <CardContent className="space-y-5">
                <form onSubmit={handleSubmit} className="space-y-4">
                  {error && (
                    <div className="rounded-xl border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm text-destructive">
                      {error}
                    </div>
                  )}

                  <div className="space-y-1.5">
                    <Label htmlFor="identifier">
                      Email, Username, or Account Number
                    </Label>
                    <Input
                      id="identifier"
                      placeholder="alex@digibank.io or DBK-8842-1094"
                      value={identifier}
                      onChange={(e) => setIdentifier(e.target.value)}
                      required
                      className="h-10 bg-background/60"
                    />
                  </div>

                  <div className="space-y-1.5">
                    <div className="flex items-center justify-between">
                      <Label htmlFor="password">Password</Label>
                      <span className="font-mono text-[11px] text-muted-foreground">
                        Encrypted
                      </span>
                    </div>
                    <div className="relative">
                      <Input
                        id="password"
                        type={showPassword ? "text" : "password"}
                        placeholder="Enter your password"
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        required
                        className="h-10 bg-background/60 pr-10"
                      />
                      <button
                        type="button"
                        onClick={() => setShowPassword((v) => !v)}
                        aria-label="Toggle password visibility"
                        className="absolute top-1/2 right-3 -translate-y-1/2 text-muted-foreground hover:text-foreground"
                      >
                        {showPassword ? (
                          <EyeOff className="size-4" />
                        ) : (
                          <Eye className="size-4" />
                        )}
                      </button>
                    </div>
                  </div>

                  <Button
                    type="submit"
                    disabled={submitting}
                    className="h-11 w-full gap-2 rounded-xl bg-gradient-to-r from-cyan-400 via-sky-400 to-indigo-500 font-semibold text-slate-950 shadow-lg shadow-cyan-500/20 hover:opacity-95"
                  >
                    {submitting ? (
                      <>
                        <Loader2 className="size-4 animate-spin" />
                        Authenticating...
                      </>
                    ) : (
                      <>
                        Sign In to Vault
                        <ArrowRight className="size-4" />
                      </>
                    )}
                  </Button>
                </form>

                {isMockMode && (
                  <>
                    <div className="relative flex items-center py-1">
                      <Separator className="flex-1" />
                      <span className="px-3 font-mono text-[11px] text-muted-foreground uppercase">
                        Quick Preview
                      </span>
                      <Separator className="flex-1" />
                    </div>

                    <Button
                      type="button"
                      variant="outline"
                      onClick={handleDemoLogin}
                      disabled={demoLoading}
                      className="h-11 w-full gap-2 rounded-xl border-cyan-400/30 bg-cyan-500/5 hover:border-cyan-400/60 hover:bg-cyan-500/10"
                    >
                      {demoLoading ? (
                        <>
                          <Loader2 className="size-4 animate-spin" />
                          Launching Demo Vault...
                        </>
                      ) : (
                        <>
                          <Sparkles className="size-4 text-cyan-400" />
                          One-Click Demo Login (Alex Mercer)
                        </>
                      )}
                    </Button>
                  </>
                )}

                <p className="text-center text-sm text-muted-foreground">
                  New to DigiBank?{" "}
                  <Link
                    href="/register"
                    className="font-medium text-cyan-400 hover:underline"
                  >
                    Create an account
                  </Link>
                </p>
              </CardContent>
            </Card>
          </div>
        </div>
      </div>
    </div>
  )
}
