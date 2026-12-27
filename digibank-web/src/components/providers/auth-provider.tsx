"use client"

import * as React from "react"
import { digibankClient } from "@/lib/digibank/api-client"
import { getStoredToken } from "@/lib/digibank/mock-engine"
import type {
  ChangePasswordPayload,
  ChangePinPayload,
  IntrabankTransferPayload,
  IntrabankTransferResult,
  LoginPayload,
  RecipientDirectoryItem,
  RegisterPayload,
  Transaction,
  UpdateProfilePayload,
  UserProfile,
} from "@/lib/digibank/types"

interface AuthContextValue {
  user: UserProfile | null
  transactions: Transaction[]
  recipients: RecipientDirectoryItem[]
  isLoading: boolean
  isAuthenticated: boolean
  isMockMode: boolean
  apiBaseUrl: string
  login: (payload: LoginPayload) => Promise<UserProfile>
  register: (payload: RegisterPayload) => Promise<UserProfile>
  logout: () => void
  refreshAccount: () => Promise<void>
  lookupRecipient: (query: string) => Promise<RecipientDirectoryItem>
  executeTransfer: (
    payload: IntrabankTransferPayload
  ) => Promise<IntrabankTransferResult>
  updateProfile: (payload: UpdateProfilePayload) => Promise<UserProfile>
  changePassword: (payload: ChangePasswordPayload) => Promise<void>
  changePin: (payload: ChangePinPayload) => Promise<void>
  toggleCardFreeze: (frozen: boolean) => Promise<UserProfile>
  resetDemoData: () => Promise<void>
}

const AuthContext = React.createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = React.useState<UserProfile | null>(null)
  const [transactions, setTransactions] = React.useState<Transaction[]>([])
  const [recipients, setRecipients] = React.useState<RecipientDirectoryItem[]>([])
  const [isLoading, setIsLoading] = React.useState(true)

  const hydrateAccountData = React.useCallback(async () => {
    const [profile, txList, recipientList] = await Promise.all([
      digibankClient.getMe(),
      digibankClient.getTransactions(),
      digibankClient.getRecipients(),
    ])
    setUser(profile)
    setTransactions(txList)
    setRecipients(recipientList)
  }, [])

  React.useEffect(() => {
    let active = true
    async function boot() {
      const token = getStoredToken()
      if (!token) {
        if (active) setIsLoading(false)
        return
      }
      try {
        await hydrateAccountData()
      } catch {
        digibankClient.logout()
        if (active) {
          setUser(null)
          setTransactions([])
          setRecipients([])
        }
      } finally {
        if (active) setIsLoading(false)
      }
    }
    boot()
    return () => {
      active = false
    }
  }, [hydrateAccountData])

  const login = React.useCallback(
    async (payload: LoginPayload) => {
      const session = await digibankClient.login(payload)
      setUser(session.user)
      const [txList, recipientList] = await Promise.all([
        digibankClient.getTransactions(),
        digibankClient.getRecipients(),
      ])
      setTransactions(txList)
      setRecipients(recipientList)
      return session.user
    },
    []
  )

  const register = React.useCallback(
    async (payload: RegisterPayload) => {
      const session = await digibankClient.register(payload)
      setUser(session.user)
      const [txList, recipientList] = await Promise.all([
        digibankClient.getTransactions(),
        digibankClient.getRecipients(),
      ])
      setTransactions(txList)
      setRecipients(recipientList)
      return session.user
    },
    []
  )

  const logout = React.useCallback(() => {
    digibankClient.logout()
    setUser(null)
    setTransactions([])
    setRecipients([])
  }, [])

  const refreshAccount = React.useCallback(async () => {
    await hydrateAccountData()
  }, [hydrateAccountData])

  const lookupRecipient = React.useCallback(async (query: string) => {
    return digibankClient.lookupRecipient(query)
  }, [])

  const executeTransfer = React.useCallback(
    async (payload: IntrabankTransferPayload) => {
      const result = await digibankClient.executeIntrabankTransfer(payload)
      setUser(result.updatedUser)
      setTransactions((prev) => [result.transaction, ...prev])
      return result
    },
    []
  )

  const updateProfile = React.useCallback(
    async (payload: UpdateProfilePayload) => {
      const updated = await digibankClient.updateProfile(payload)
      setUser(updated)
      return updated
    },
    []
  )

  const changePassword = React.useCallback(
    async (payload: ChangePasswordPayload) => {
      await digibankClient.changePassword(payload)
    },
    []
  )

  const changePin = React.useCallback(async (payload: ChangePinPayload) => {
    await digibankClient.changePin(payload)
  }, [])

  const toggleCardFreeze = React.useCallback(async (frozen: boolean) => {
    const updated = await digibankClient.toggleCardFreeze(frozen)
    setUser(updated)
    return updated
  }, [])

  const resetDemoData = React.useCallback(async () => {
    digibankClient.resetDemoData()
    digibankClient.logout()
    setUser(null)
    setTransactions([])
    setRecipients([])
  }, [])

  const value = React.useMemo<AuthContextValue>(
    () => ({
      user,
      transactions,
      recipients,
      isLoading,
      isAuthenticated: Boolean(user),
      isMockMode: digibankClient.isMockMode,
      apiBaseUrl: digibankClient.apiBaseUrl,
      login,
      register,
      logout,
      refreshAccount,
      lookupRecipient,
      executeTransfer,
      updateProfile,
      changePassword,
      changePin,
      toggleCardFreeze,
      resetDemoData,
    }),
    [
      user,
      transactions,
      recipients,
      isLoading,
      login,
      register,
      logout,
      refreshAccount,
      lookupRecipient,
      executeTransfer,
      updateProfile,
      changePassword,
      changePin,
      toggleCardFreeze,
      resetDemoData,
    ]
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthContextValue {
  const ctx = React.useContext(AuthContext)
  if (!ctx) {
    throw new Error("useAuth must be used inside AuthProvider")
  }
  return ctx
}
