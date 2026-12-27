"use client"

import * as React from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import {
  ArrowLeft,
  ArrowRight,
  CheckCircle2,
  Eye,
  EyeOff,
  KeyRound,
  Loader2,
  ShieldCheck,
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
import { Progress } from "@/components/ui/progress"
import { DigiBankLogo } from "@/components/brand/digibank-logo"
import { ThemeToggle } from "@/components/brand/theme-toggle"
import { VirtualCard } from "@/components/brand/virtual-card"
import { useAuth } from "@/components/providers/auth-provider"

function getPasswordStrength(password: string): {
  score: number
  label: string
  color: string
} {
  let score = 0
  if (password.length >= 8) score += 30
  if (/[A-Z]/.test(password)) score += 20
  if (/[a-z]/.test(password)) score += 15
  if (/\d/.test(password)) score += 20
  if (/[^A-Za-z0-9]/.test(password)) score += 15

  if (score >= 85) return { score: 100, label: "Vault-grade", color: "text-emerald-400" }
  if (score >= 60) return { score, label: "Strong", color: "text-cyan-400" }
  if (score >= 35) return { score, label: "Fair", color: "text-amber-400" }
  return { score: password ? 20 : 0, label: password ? "Weak" : "Empty", color: "text-rose-400" }
}

export default function RegisterPage() {
  const router = useRouter()
  const { register, isAuthenticated, isLoading } = useAuth()

  const [fullName, setFullName] = React.useState("")
  const [email, setEmail] = React.useState("")
  const [phone, setPhone] = React.useState("")
  const [password, setPassword] = React.useState("")
  const [confirmPassword, setConfirmPassword] = React.useState("")
  const [pin, setPin] = React.useState("")
  const [showPassword, setShowPassword] = React.useState(false)
  const [submitting, setSubmitting] = React.useState(false)
  const [error, setError] = React.useState<string | null>(null)

  React.useEffect(() => {
    if (!isLoading && isAuthenticated) {
      router.replace("/dashboard")
    }
  }, [isAuthenticated, isLoading, router])

  const strength = getPasswordStrength(password)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError(null)

    if (fullName.trim().length < 2) {
      setError("Please enter your full legal name.")
      return
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) {
      setError("Please enter a valid email address.")
      return
    }
    if (phone.trim().length < 7) {
      setError("Please enter a valid phone number.")
      return
    }
    if (password.length < 8) {
      setError("Password must be at least 8 characters long.")
      return
    }
    if (password !== confirmPassword) {
      setError("Password confirmation does not match.")
      return
    }
    if (!/^\d{6}$/.test(pin)) {
      setError("Transaction PIN must be exactly 6 digits.")
      return
    }

    setSubmitting(true)
    try {
      const user = await register({
        fullName,
        email,
        phone,
        password,
        pin,
      })
      toast.success("DigiBank Account Provisioned", {
        description: `Welcome ${user.fullName}! Account ${user.accountNumber} is ready.`,
      })
      router.push("/dashboard")
    } catch (err) {
      const msg =
        err instanceof Error ? err.message : "Registration failed. Please try again."
      setError(msg)
      toast.error(msg)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="relative min-h-screen overflow-x-clip bg-background">
      <div className="pointer-events-none fixed inset-0 cyber-radial-glow" />
      <div className="pointer-events-none fixed inset-0 cyber-grid opacity-60" />

      <div className="relative z-10 mx-auto flex min-h-screen max-w-6xl flex-col px-4 py-6 sm:px-6">
        {/* Top bar */}
        <div className="flex items-center justify-between pb-6">
          <Link href="/" className="inline-flex items-center gap-3">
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

        {/* Main Split Content */}
        <div className="my-auto grid items-center gap-10 py-4 lg:grid-cols-12">
          {/* Left live card preview */}
          <div className="space-y-6 lg:col-span-5">
            <div className="space-y-3">
              <div className="inline-flex items-center gap-2 rounded-full border border-cyan-400/25 bg-cyan-500/10 px-3 py-1 font-mono text-xs text-cyan-300">
                <Sparkles className="size-3.5" />
                INSTANT ACCOUNT PROVISIONING
              </div>
              <h1 className="font-heading text-3xl font-bold tracking-tight sm:text-4xl">
                Mint Your{" "}
                <span className="text-gradient-cyber">DigiBank Identity</span>
              </h1>
              <p className="text-sm leading-relaxed text-muted-foreground">
                Your virtual metal card and unique{" "}
                <span className="font-mono text-foreground">DBK-</span> account
                number are provisioned immediately upon registration.
              </p>
            </div>

            <VirtualCard
              holderName={fullName || "FUTURE MEMBER"}
              accountNumber="DBK-NEW-ACCOUNT"
              cardLastFour="2026"
              cardExpiry="12/30"
              tier="Nova Prime"
            />

            <div className="glass-panel space-y-3 rounded-2xl p-5 text-sm">
              <p className="font-mono text-[11px] tracking-wider text-cyan-400 uppercase">
                Included With New Account
              </p>
              {[
                "Rp 5.000.000 sandbox starter balance to test transfers immediately",
                "Zero-fee instant intrabank transfers across DigiBank accounts",
                "Dedicated 6-digit transaction PIN & instant card freeze toggle",
              ].map((perk) => (
                <div key={perk} className="flex items-start gap-2.5 text-muted-foreground">
                  <CheckCircle2 className="mt-0.5 size-4 shrink-0 text-emerald-400" />
                  <span>{perk}</span>
                </div>
              ))}
            </div>
          </div>

          {/* Right registration form */}
          <div className="lg:col-span-7">
            <Card className="glass-panel border-border/70">
              <CardHeader className="space-y-1">
                <CardTitle className="font-heading text-2xl">
                  Open Your Digital Account
                </CardTitle>
                <CardDescription>
                  Complete your profile credentials and set your 6-digit transfer
                  authorization PIN.
                </CardDescription>
              </CardHeader>

              <CardContent>
                <form onSubmit={handleSubmit} className="space-y-4">
                  {error && (
                    <div className="rounded-xl border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm text-destructive">
                      {error}
                    </div>
                  )}

                  <div className="grid gap-4 sm:grid-cols-2">
                    <div className="space-y-1.5 sm:col-span-2">
                      <Label htmlFor="fullName">Full Legal Name</Label>
                      <Input
                        id="fullName"
                        placeholder="e.g. Jordan Vance"
                        value={fullName}
                        onChange={(e) => setFullName(e.target.value)}
                        required
                        className="h-10 bg-background/60"
                      />
                    </div>

                    <div className="space-y-1.5">
                      <Label htmlFor="email">Email Address</Label>
                      <Input
                        id="email"
                        type="email"
                        placeholder="jordan@digibank.io"
                        value={email}
                        onChange={(e) => setEmail(e.target.value)}
                        required
                        className="h-10 bg-background/60"
                      />
                    </div>

                    <div className="space-y-1.5">
                      <Label htmlFor="phone">Phone Number</Label>
                      <Input
                        id="phone"
                        type="tel"
                        placeholder="+62 812-3456-7890"
                        value={phone}
                        onChange={(e) => setPhone(e.target.value)}
                        required
                        className="h-10 bg-background/60"
                      />
                    </div>

                    <div className="space-y-1.5">
                      <Label htmlFor="password">Password</Label>
                      <div className="relative">
                        <Input
                          id="password"
                          type={showPassword ? "text" : "password"}
                          placeholder="Min. 8 characters"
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

                    <div className="space-y-1.5">
                      <Label htmlFor="confirmPassword">Confirm Password</Label>
                      <Input
                        id="confirmPassword"
                        type={showPassword ? "text" : "password"}
                        placeholder="Re-enter password"
                        value={confirmPassword}
                        onChange={(e) => setConfirmPassword(e.target.value)}
                        required
                        className="h-10 bg-background/60"
                      />
                    </div>
                  </div>

                  {/* Password strength indicator */}
                  {password && (
                    <div className="space-y-1.5 rounded-xl border border-border/60 bg-background/40 p-3">
                      <div className="flex items-center justify-between text-xs">
                        <span className="text-muted-foreground">
                          Vault Password Strength
                        </span>
                        <span className={`font-mono font-medium ${strength.color}`}>
                          {strength.label}
                        </span>
                      </div>
                      <Progress value={strength.score} className="h-1.5" />
                    </div>
                  )}

                  {/* 6-digit Security PIN */}
                  <div className="space-y-1.5 rounded-xl border border-cyan-400/20 bg-cyan-500/5 p-4">
                    <div className="flex items-center justify-between">
                      <Label
                        htmlFor="pin"
                        className="flex items-center gap-1.5 text-cyan-200"
                      >
                        <KeyRound className="size-3.5 text-cyan-400" />
                        6-Digit Transaction PIN
                      </Label>
                      <span className="font-mono text-[11px] text-muted-foreground">
                        Used to sign transfers
                      </span>
                    </div>
                    <Input
                      id="pin"
                      type="password"
                      inputMode="numeric"
                      maxLength={6}
                      placeholder="••••••"
                      value={pin}
                      onChange={(e) =>
                        setPin(e.target.value.replace(/\D/g, "").slice(0, 6))
                      }
                      required
                      className="h-10 bg-background/70 font-mono tracking-[0.4em]"
                    />
                  </div>

                  <Button
                    type="submit"
                    disabled={submitting}
                    className="h-11 w-full gap-2 rounded-xl bg-gradient-to-r from-cyan-400 via-sky-400 to-indigo-500 font-semibold text-slate-950 shadow-lg shadow-cyan-500/20 hover:opacity-95"
                  >
                    {submitting ? (
                      <>
                        <Loader2 className="size-4 animate-spin" />
                        Provisioning Account...
                      </>
                    ) : (
                      <>
                        <ShieldCheck className="size-4" />
                        Create DigiBank Account
                        <ArrowRight className="size-4" />
                      </>
                    )}
                  </Button>

                  <p className="text-center text-sm text-muted-foreground">
                    Already have a DigiBank account?{" "}
                    <Link
                      href="/login"
                      className="font-medium text-cyan-400 hover:underline"
                    >
                      Sign in here
                    </Link>
                  </p>
                </form>
              </CardContent>
            </Card>
          </div>
        </div>
      </div>
    </div>
  )
}
