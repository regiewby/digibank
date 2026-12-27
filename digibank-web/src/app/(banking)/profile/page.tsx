"use client"

import * as React from "react"
import { useRouter } from "next/navigation"
import {
  Bell,
  Check,
  Copy,
  KeyRound,
  Loader2,
  Lock,
  RotateCcw,
  Save,
  Server,
  ShieldCheck,
  Snowflake,
  User,
} from "lucide-react"
import { toast } from "sonner"
import { cn } from "@/lib/utils"
import { Badge } from "@/components/ui/badge"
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
import { Separator } from "@/components/ui/separator"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Textarea } from "@/components/ui/textarea"
import { useAuth } from "@/components/providers/auth-provider"
import { AVATAR_GRADIENTS, DIGIBANK_CONFIG } from "@/lib/digibank/config"
import { formatDateTime, getInitials } from "@/lib/digibank/format"

import type { UserProfile } from "@/lib/digibank/types"

export default function ProfilePage() {
  const { user } = useAuth()
  if (!user) return null
  return <ProfilePageContent key={user.id} user={user} />
}

function ProfilePageContent({ user }: { user: UserProfile }) {
  const router = useRouter()
  const {
    isMockMode,
    apiBaseUrl,
    updateProfile,
    changePassword,
    changePin,
    toggleCardFreeze,
    resetDemoData,
  } = useAuth()

  // Personal Profile State initialized from current user
  const [fullName, setFullName] = React.useState(user.fullName)
  const [username, setUsername] = React.useState(user.username)
  const [email, setEmail] = React.useState(user.email)
  const [phone, setPhone] = React.useState(user.phone)
  const [dateOfBirth, setDateOfBirth] = React.useState(user.dateOfBirth)
  const [address, setAddress] = React.useState(user.address)
  const [bio, setBio] = React.useState(user.bio)
  const [avatarColor, setAvatarColor] = React.useState<string>(user.avatarColor)
  const [notifications, setNotifications] = React.useState(user.notifications)
  const [savingProfile, setSavingProfile] = React.useState(false)

  // Security State
  const [currentPassword, setCurrentPassword] = React.useState("")
  const [newPassword, setNewPassword] = React.useState("")
  const [confirmNewPassword, setConfirmNewPassword] = React.useState("")
  const [savingPassword, setSavingPassword] = React.useState(false)

  const [currentPin, setCurrentPin] = React.useState("")
  const [newPin, setNewPin] = React.useState("")
  const [confirmNewPin, setConfirmNewPin] = React.useState("")
  const [savingPin, setSavingPin] = React.useState(false)
  const [freezeBusy, setFreezeBusy] = React.useState(false)

  const profileFields = [fullName, username, email, phone, dateOfBirth, address, bio]
  const filledCount = profileFields.filter((f) => f.trim().length > 0).length
  const completeness = Math.round((filledCount / profileFields.length) * 100)

  const handleCopyAccount = async () => {
    try {
      await navigator.clipboard.writeText(user.accountNumber)
      toast.success("Account number copied", { description: user.accountNumber })
    } catch {
      toast.error("Failed to copy account number")
    }
  }

  const handleSaveProfile = async (e: React.FormEvent) => {
    e.preventDefault()
    if (fullName.trim().length < 2) {
      toast.error("Full name must be at least 2 characters.")
      return
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) {
      toast.error("Please enter a valid email address.")
      return
    }

    setSavingProfile(true)
    try {
      await updateProfile({
        fullName,
        username,
        email,
        phone,
        dateOfBirth,
        address,
        bio,
        avatarColor,
        notifications,
      })
      toast.success("Profile updated", {
        description: "Your identity details and virtual card have been synced.",
      })
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save profile.")
    } finally {
      setSavingProfile(false)
    }
  }

  const handleToggleNotification = async (
    key: keyof typeof notifications,
    checked: boolean
  ) => {
    const next = { ...notifications, [key]: checked }
    setNotifications(next)
    try {
      await updateProfile({
        fullName,
        username,
        email,
        phone,
        dateOfBirth,
        address,
        bio,
        avatarColor,
        notifications: next,
      })
      toast.success("Notification preference saved")
    } catch {
      setNotifications(notifications)
      toast.error("Failed to update notification setting")
    }
  }

  const handleChangePassword = async (e: React.FormEvent) => {
    e.preventDefault()
    if (newPassword.length < 8) {
      toast.error("New password must be at least 8 characters.")
      return
    }
    if (newPassword !== confirmNewPassword) {
      toast.error("New password confirmation does not match.")
      return
    }
    setSavingPassword(true)
    try {
      await changePassword({ currentPassword, newPassword })
      setCurrentPassword("")
      setNewPassword("")
      setConfirmNewPassword("")
      toast.success("Password updated successfully")
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to update password."
      )
    } finally {
      setSavingPassword(false)
    }
  }

  const handleChangePin = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!/^\d{6}$/.test(newPin)) {
      toast.error("New PIN must be exactly 6 numeric digits.")
      return
    }
    if (newPin !== confirmNewPin) {
      toast.error("New PIN confirmation does not match.")
      return
    }
    setSavingPin(true)
    try {
      await changePin({ currentPin, newPin })
      setCurrentPin("")
      setNewPin("")
      setConfirmNewPin("")
      toast.success("6-digit transaction PIN updated")
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update PIN.")
    } finally {
      setSavingPin(false)
    }
  }

  const handleToggleFreeze = async (checked: boolean) => {
    setFreezeBusy(true)
    try {
      await toggleCardFreeze(checked)
      toast.success(checked ? "Vault card locked" : "Vault card unlocked")
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Unable to update lock status."
      )
    } finally {
      setFreezeBusy(false)
    }
  }

  const handleResetDemo = async () => {
    await resetDemoData()
    toast.info("Demo sandbox reset to default seed state")
    router.push("/login")
  }

  return (
    <div className="space-y-6">
      {/* Identity Header Banner */}
      <Card className="glass-panel relative overflow-hidden border-border/70">
        <div className="pointer-events-none absolute -top-24 -right-16 size-64 rounded-full bg-cyan-500/10 blur-3xl" />
        <CardContent className="flex flex-col justify-between gap-6 p-6 md:flex-row md:items-center">
          <div className="flex items-center gap-4">
            <div
              className={cn(
                "flex size-16 shrink-0 items-center justify-center rounded-2xl bg-gradient-to-br font-heading text-xl font-bold text-white shadow-lg",
                avatarColor
              )}
            >
              {getInitials(fullName || user.fullName)}
            </div>
            <div className="space-y-1">
              <div className="flex flex-wrap items-center gap-2">
                <h2 className="font-heading text-xl font-bold sm:text-2xl">
                  {fullName || user.fullName}
                </h2>
                <Badge
                  variant="secondary"
                  className="gap-1 border border-emerald-400/25 bg-emerald-500/10 font-mono text-[10px] text-emerald-300"
                >
                  <ShieldCheck className="size-3" />
                  KYC {user.kycStatus}
                </Badge>
                <Badge
                  variant="outline"
                  className="border-cyan-400/25 font-mono text-[10px] text-cyan-300"
                >
                  {user.tier}
                </Badge>
              </div>
              <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
                <span>@{username || user.username}</span>
                <span>•</span>
                <button
                  type="button"
                  onClick={handleCopyAccount}
                  className="inline-flex items-center gap-1 font-mono text-cyan-400 hover:underline"
                >
                  {user.accountNumber}
                  <Copy className="size-3" />
                </button>
                <span>•</span>
                <span>Updated {formatDateTime(user.updatedAt)}</span>
              </div>
            </div>
          </div>

          <div className="w-full space-y-1.5 md:w-56">
            <div className="flex items-center justify-between text-xs">
              <span className="text-muted-foreground">Profile Completeness</span>
              <span className="font-mono font-semibold text-cyan-300">
                {completeness}%
              </span>
            </div>
            <Progress value={completeness} className="h-2" />
          </div>
        </CardContent>
      </Card>

      {/* Tabs */}
      <Tabs defaultValue="personal" className="space-y-6">
        <TabsList className="h-10 border border-border/60 bg-card/60 p-1">
          <TabsTrigger value="personal" className="gap-1.5 px-4">
            <User className="size-3.5" />
            Personal Info
          </TabsTrigger>
          <TabsTrigger value="security" className="gap-1.5 px-4">
            <Lock className="size-3.5" />
            Security &amp; PIN
          </TabsTrigger>
          <TabsTrigger value="client" className="gap-1.5 px-4">
            <Server className="size-3.5" />
            Preferences &amp; API
          </TabsTrigger>
        </TabsList>

        {/* Tab 1: Personal Information */}
        <TabsContent value="personal">
          <Card className="glass-panel border-border/70">
            <CardHeader>
              <CardTitle className="font-heading text-lg">
                Edit Identity Profile
              </CardTitle>
              <CardDescription>
                Changes sync across your DigiBank dashboard, virtual metal card,
                and transfer receipts.
              </CardDescription>
            </CardHeader>

            <CardContent>
              <form onSubmit={handleSaveProfile} className="space-y-6">
                {/* Avatar Accent Picker */}
                <div className="space-y-2">
                  <Label>Avatar Identity Accent</Label>
                  <div className="flex flex-wrap gap-2.5">
                    {AVATAR_GRADIENTS.map((grad) => {
                      const active = avatarColor === grad.value
                      return (
                        <button
                          key={grad.id}
                          type="button"
                          onClick={() => setAvatarColor(grad.value)}
                          className={cn(
                            "flex items-center gap-2 rounded-xl border px-3 py-2 text-xs transition",
                            active
                              ? "border-cyan-400/60 bg-cyan-500/10 text-foreground"
                              : "border-border/70 bg-background/40 text-muted-foreground hover:text-foreground"
                          )}
                        >
                          <span
                            className={cn(
                              "flex size-5 items-center justify-center rounded-md bg-gradient-to-br text-white",
                              grad.value
                            )}
                          >
                            {active && <Check className="size-3" />}
                          </span>
                          <span>{grad.label}</span>
                        </button>
                      )
                    })}
                  </div>
                </div>

                <Separator />

                <div className="grid gap-4 sm:grid-cols-2">
                  <div className="space-y-1.5">
                    <Label htmlFor="profileFullName">Full Name</Label>
                    <Input
                      id="profileFullName"
                      value={fullName}
                      onChange={(e) => setFullName(e.target.value)}
                      required
                      className="h-10 bg-background/60"
                    />
                  </div>

                  <div className="space-y-1.5">
                    <Label htmlFor="profileUsername">Handle / Username</Label>
                    <Input
                      id="profileUsername"
                      value={username}
                      onChange={(e) => setUsername(e.target.value)}
                      required
                      className="h-10 bg-background/60 font-mono text-sm"
                    />
                  </div>

                  <div className="space-y-1.5">
                    <Label htmlFor="profileEmail">Email Address</Label>
                    <Input
                      id="profileEmail"
                      type="email"
                      value={email}
                      onChange={(e) => setEmail(e.target.value)}
                      required
                      className="h-10 bg-background/60"
                    />
                  </div>

                  <div className="space-y-1.5">
                    <Label htmlFor="profilePhone">Phone Number</Label>
                    <Input
                      id="profilePhone"
                      type="tel"
                      value={phone}
                      onChange={(e) => setPhone(e.target.value)}
                      required
                      className="h-10 bg-background/60"
                    />
                  </div>

                  <div className="space-y-1.5">
                    <Label htmlFor="profileDob">Date of Birth</Label>
                    <Input
                      id="profileDob"
                      type="date"
                      value={dateOfBirth}
                      onChange={(e) => setDateOfBirth(e.target.value)}
                      className="h-10 bg-background/60"
                    />
                  </div>

                  <div className="space-y-1.5">
                    <Label htmlFor="profileAccountNo">
                      DigiBank Account Number
                    </Label>
                    <Input
                      id="profileAccountNo"
                      value={user.accountNumber}
                      disabled
                      className="h-10 bg-muted/40 font-mono text-muted-foreground"
                    />
                  </div>

                  <div className="space-y-1.5 sm:col-span-2">
                    <Label htmlFor="profileAddress">Residential Address</Label>
                    <Input
                      id="profileAddress"
                      placeholder="Street, City, State / Country"
                      value={address}
                      onChange={(e) => setAddress(e.target.value)}
                      className="h-10 bg-background/60"
                    />
                  </div>

                  <div className="space-y-1.5 sm:col-span-2">
                    <Label htmlFor="profileBio">Bio / Occupation</Label>
                    <Textarea
                      id="profileBio"
                      rows={3}
                      placeholder="Short note about your role or business..."
                      value={bio}
                      onChange={(e) => setBio(e.target.value)}
                      className="resize-none bg-background/60"
                    />
                  </div>
                </div>

                <div className="flex justify-end">
                  <Button
                    type="submit"
                    disabled={savingProfile}
                    className="h-10 gap-2 rounded-xl bg-gradient-to-r from-cyan-400 to-sky-500 px-6 font-semibold text-slate-950 hover:from-cyan-300 hover:to-sky-400"
                  >
                    {savingProfile ? (
                      <>
                        <Loader2 className="size-4 animate-spin" />
                        Saving Changes...
                      </>
                    ) : (
                      <>
                        <Save className="size-4" />
                        Save Profile Changes
                      </>
                    )}
                  </Button>
                </div>
              </form>
            </CardContent>
          </Card>
        </TabsContent>

        {/* Tab 2: Security & PIN */}
        <TabsContent value="security" className="space-y-6">
          <div className="grid gap-6 lg:grid-cols-2">
            {/* Password Rotation */}
            <Card className="glass-panel border-border/70">
              <CardHeader>
                <CardTitle className="flex items-center gap-2 font-heading text-base">
                  <Lock className="size-4 text-cyan-400" />
                  Change Login Password
                </CardTitle>
                <CardDescription>
                  Use at least 8 characters combining letters, numbers, and symbols.
                </CardDescription>
              </CardHeader>
              <CardContent>
                <form onSubmit={handleChangePassword} className="space-y-4">
                  <div className="space-y-1.5">
                    <Label htmlFor="currentPassword">Current Password</Label>
                    <Input
                      id="currentPassword"
                      type="password"
                      value={currentPassword}
                      onChange={(e) => setCurrentPassword(e.target.value)}
                      required
                      className="h-10 bg-background/60"
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="newPassword">New Password</Label>
                    <Input
                      id="newPassword"
                      type="password"
                      value={newPassword}
                      onChange={(e) => setNewPassword(e.target.value)}
                      required
                      className="h-10 bg-background/60"
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="confirmNewPassword">
                      Confirm New Password
                    </Label>
                    <Input
                      id="confirmNewPassword"
                      type="password"
                      value={confirmNewPassword}
                      onChange={(e) => setConfirmNewPassword(e.target.value)}
                      required
                      className="h-10 bg-background/60"
                    />
                  </div>
                  <Button
                    type="submit"
                    disabled={savingPassword}
                    className="w-full gap-2"
                  >
                    {savingPassword && (
                      <Loader2 className="size-4 animate-spin" />
                    )}
                    Update Password
                  </Button>
                </form>
              </CardContent>
            </Card>

            {/* 6-Digit Transfer PIN */}
            <Card className="glass-panel border-border/70">
              <CardHeader>
                <CardTitle className="flex items-center gap-2 font-heading text-base">
                  <KeyRound className="size-4 text-emerald-400" />
                  Rotate 6-Digit Transfer PIN
                </CardTitle>
                <CardDescription>
                  Required to sign every outgoing intrabank transfer.
                </CardDescription>
              </CardHeader>
              <CardContent>
                <form onSubmit={handleChangePin} className="space-y-4">
                  <div className="space-y-1.5">
                    <Label htmlFor="currentPin">Current 6-Digit PIN</Label>
                    <Input
                      id="currentPin"
                      type="password"
                      inputMode="numeric"
                      maxLength={6}
                      placeholder="••••••"
                      value={currentPin}
                      onChange={(e) =>
                        setCurrentPin(
                          e.target.value.replace(/\D/g, "").slice(0, 6)
                        )
                      }
                      required
                      className="h-10 bg-background/60 font-mono tracking-[0.4em]"
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="newPin">New 6-Digit PIN</Label>
                    <Input
                      id="newPin"
                      type="password"
                      inputMode="numeric"
                      maxLength={6}
                      placeholder="••••••"
                      value={newPin}
                      onChange={(e) =>
                        setNewPin(e.target.value.replace(/\D/g, "").slice(0, 6))
                      }
                      required
                      className="h-10 bg-background/60 font-mono tracking-[0.4em]"
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="confirmNewPin">Confirm New PIN</Label>
                    <Input
                      id="confirmNewPin"
                      type="password"
                      inputMode="numeric"
                      maxLength={6}
                      placeholder="••••••"
                      value={confirmNewPin}
                      onChange={(e) =>
                        setConfirmNewPin(
                          e.target.value.replace(/\D/g, "").slice(0, 6)
                        )
                      }
                      required
                      className="h-10 bg-background/60 font-mono tracking-[0.4em]"
                    />
                  </div>
                  <Button
                    type="submit"
                    disabled={savingPin}
                    variant="secondary"
                    className="w-full gap-2 border border-emerald-400/25"
                  >
                    {savingPin && <Loader2 className="size-4 animate-spin" />}
                    Update Security PIN
                  </Button>
                </form>
              </CardContent>
            </Card>
          </div>

          {/* Vault Freeze Control */}
          <Card className="glass-panel border-border/70">
            <CardContent className="flex items-center justify-between gap-4 p-5">
              <div className="flex items-center gap-3">
                <div className="flex size-10 items-center justify-center rounded-xl bg-cyan-500/15 text-cyan-300">
                  <Snowflake className="size-5" />
                </div>
                <div>
                  <p className="text-sm font-semibold">
                    Emergency Card &amp; Transfer Lock
                  </p>
                  <p className="text-xs text-muted-foreground">
                    Instantly freezes your virtual card and blocks all outgoing
                    intrabank transfers until turned off.
                  </p>
                </div>
              </div>
              <Switch
                checked={user.cardFrozen}
                disabled={freezeBusy}
                onCheckedChange={handleToggleFreeze}
                aria-label="Toggle emergency vault lock"
              />
            </CardContent>
          </Card>
        </TabsContent>

        {/* Tab 3: Preferences & API Integration */}
        <TabsContent value="client" className="space-y-6">
          <div className="grid gap-6 lg:grid-cols-2">
            {/* Notifications */}
            <Card className="glass-panel border-border/70">
              <CardHeader>
                <CardTitle className="flex items-center gap-2 font-heading text-base">
                  <Bell className="size-4 text-cyan-400" />
                  Notification Channels
                </CardTitle>
                <CardDescription>
                  Choose which ledger events trigger instant alerts.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="flex items-center justify-between gap-4">
                  <div>
                    <p className="text-sm font-medium">
                      Instant Transfer Alerts
                    </p>
                    <p className="text-xs text-muted-foreground">
                      Notify immediately on inbound and outbound transfers.
                    </p>
                  </div>
                  <Switch
                    checked={notifications.instantTransfers}
                    onCheckedChange={(v) =>
                      handleToggleNotification("instantTransfers", v)
                    }
                  />
                </div>
                <Separator />
                <div className="flex items-center justify-between gap-4">
                  <div>
                    <p className="text-sm font-medium">Security &amp; Sign-In Alerts</p>
                    <p className="text-xs text-muted-foreground">
                      Alert when password, PIN, or vault lock state changes.
                    </p>
                  </div>
                  <Switch
                    checked={notifications.securityAlerts}
                    onCheckedChange={(v) =>
                      handleToggleNotification("securityAlerts", v)
                    }
                  />
                </div>
                <Separator />
                <div className="flex items-center justify-between gap-4">
                  <div>
                    <p className="text-sm font-medium">Monthly Ledger Digest</p>
                    <p className="text-xs text-muted-foreground">
                      Receive a consolidated monthly summary of your cashflow.
                    </p>
                  </div>
                  <Switch
                    checked={notifications.monthlyDigest}
                    onCheckedChange={(v) =>
                      handleToggleNotification("monthlyDigest", v)
                    }
                  />
                </div>
              </CardContent>
            </Card>

            {/* DigiBank API Client Status */}
            <Card className="glass-panel border-border/70">
              <CardHeader>
                <div className="flex items-center justify-between">
                  <CardTitle className="flex items-center gap-2 font-heading text-base">
                    <Server className="size-4 text-indigo-400" />
                    DigiBank API Client Config
                  </CardTitle>
                  <Badge
                    variant="secondary"
                    className="border border-cyan-400/25 bg-cyan-500/10 font-mono text-[10px] text-cyan-300"
                  >
                    {isMockMode ? "MOCK SANDBOX" : "LIVE REST"}
                  </Badge>
                </div>
                <CardDescription>
                  REST contract endpoints wired in{" "}
                  <code className="font-mono text-xs">
                    src/lib/digibank/api-client.ts
                  </code>
                </CardDescription>
              </CardHeader>

              <CardContent className="space-y-4">
                <div className="rounded-xl border border-border/70 bg-background/60 p-3 font-mono text-xs">
                  <p className="text-[10px] text-muted-foreground uppercase">
                    Configured Base URL
                  </p>
                  <p className="mt-1 truncate text-cyan-300">{apiBaseUrl}</p>
                </div>

                <div className="space-y-1.5 font-mono text-xs">
                  {[
                    ["POST", DIGIBANK_CONFIG.endpoints.register],
                    ["POST", DIGIBANK_CONFIG.endpoints.login],
                    ["POST", DIGIBANK_CONFIG.endpoints.intrabankTransfer],
                    ["PATCH", DIGIBANK_CONFIG.endpoints.updateProfile],
                  ].map(([method, path]) => (
                    <div
                      key={path}
                      className="flex items-center justify-between rounded-lg bg-background/40 px-3 py-1.5"
                    >
                      <span className="text-emerald-400">{method}</span>
                      <span className="text-muted-foreground">{path}</span>
                    </div>
                  ))}
                </div>

                {isMockMode && (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={handleResetDemo}
                    className="w-full gap-1.5 border-destructive/30 text-destructive hover:bg-destructive/10"
                  >
                    <RotateCcw className="size-3.5" />
                    Reset Sandbox Demo Ledger
                  </Button>
                )}
              </CardContent>
            </Card>
          </div>
        </TabsContent>
      </Tabs>
    </div>
  )
}
