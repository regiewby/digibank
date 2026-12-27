export type AccountTier = "Horizon" | "Nova Prime" | "Quantum Black"

export type KycStatus = "VERIFIED" | "PENDING"

export type TransactionType = "CREDIT" | "DEBIT"

export type TransactionStatus = "COMPLETED" | "PENDING" | "FAILED"

export type TransferCategory =
  | "Personal"
  | "Business"
  | "Investment"
  | "Bills & Utilities"
  | "Family & Friends"

export interface NotificationSettings {
  instantTransfers: boolean
  securityAlerts: boolean
  monthlyDigest: boolean
}

export interface UserProfile {
  id: string
  fullName: string
  username: string
  email: string
  phone: string
  accountNumber: string
  balance: number
  currency: "IDR"
  tier: AccountTier
  kycStatus: KycStatus
  avatarColor: string
  bio: string
  address: string
  dateOfBirth: string
  cardLastFour: string
  cardExpiry: string
  cardFrozen: boolean
  dailyTransferLimit: number
  notifications: NotificationSettings
  createdAt: string
  updatedAt: string
}

export interface Transaction {
  id: string
  referenceCode: string
  type: TransactionType
  amount: number
  fee: number
  currency: "IDR"
  status: TransactionStatus
  counterpartyName: string
  counterpartyAccount: string
  counterpartyAvatarColor: string
  note: string
  category: TransferCategory | "Welcome Bonus" | "Deposit"
  balanceAfter: number
  createdAt: string
}

export interface RecipientDirectoryItem {
  accountNumber: string
  fullName: string
  username: string
  tier: AccountTier
  avatarColor: string
  verified: boolean
}

export interface AuthSession {
  accessToken: string
  user: UserProfile
}

export interface RegisterPayload {
  fullName: string
  email: string
  phone: string
  password: string
  pin: string
}

export interface LoginPayload {
  identifier: string
  password: string
}

export interface IntrabankTransferPayload {
  recipientAccountNumber: string
  amount: number
  note: string
  category: TransferCategory
  pin: string
}

export interface IntrabankTransferResult {
  transaction: Transaction
  updatedUser: UserProfile
}

export interface UpdateProfilePayload {
  fullName: string
  username: string
  email: string
  phone: string
  address: string
  bio: string
  dateOfBirth: string
  avatarColor: string
  notifications?: NotificationSettings
}

export interface ChangePasswordPayload {
  currentPassword: string
  newPassword: string
}

export interface ChangePinPayload {
  currentPin: string
  newPin: string
}
