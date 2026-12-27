import { AVATAR_GRADIENTS, DEMO_CREDENTIALS } from "./config"
import type {
  AuthSession,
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
} from "./types"

const STORAGE_KEY_DB = "digibank_mock_ledger_idr_v2"
const STORAGE_KEY_SESSION = "digibank_session_token_idr_v2"

interface StoredAccount {
  profile: UserProfile
  password: string
  pin: string
}

interface MockDatabase {
  accounts: StoredAccount[]
  transactionsByAccount: Record<string, Transaction[]>
}

const delay = (ms = 320) => new Promise((resolve) => setTimeout(resolve, ms))

function createSeedDatabase(): MockDatabase {
  const now = Date.now()
  const hour = 3600 * 1000
  const day = 24 * hour

  const alex: StoredAccount = {
    password: DEMO_CREDENTIALS.password,
    pin: DEMO_CREDENTIALS.pin,
    profile: {
      id: "usr_alex_01",
      fullName: "Alex Mercer",
      username: "alex.mercer",
      email: DEMO_CREDENTIALS.email,
      phone: "+1 (415) 890-4421",
      accountNumber: DEMO_CREDENTIALS.accountNumber,
      balance: 48500000,
      currency: "IDR",
      tier: "Quantum Black",
      kycStatus: "VERIFIED",
      avatarColor: AVATAR_GRADIENTS[0].value,
      bio: "Principal Product Engineer building cloud-native financial systems.",
      address: "Jl. Jend. Sudirman Kav. 52-53, SCBD, Jakarta Selatan",
      dateOfBirth: "1995-04-18",
      cardLastFour: "9420",
      cardExpiry: "08/30",
      cardFrozen: false,
      dailyTransferLimit: 100000000,
      notifications: {
        instantTransfers: true,
        securityAlerts: true,
        monthlyDigest: false,
      },
      createdAt: new Date(now - 210 * day).toISOString(),
      updatedAt: new Date(now - 2 * day).toISOString(),
    },
  }

  const elena: StoredAccount = {
    password: "Password123!",
    pin: "123456",
    profile: {
      id: "usr_elena_02",
      fullName: "Elena Vance",
      username: "elena.v",
      email: "elena@digibank.io",
      phone: "+1 (212) 604-8820",
      accountNumber: "DBK-4410-7721",
      balance: 32450000,
      currency: "IDR",
      tier: "Nova Prime",
      kycStatus: "VERIFIED",
      avatarColor: AVATAR_GRADIENTS[1].value,
      bio: "Quantitative researcher & design systems enthusiast.",
      address: "Jl. Mega Kuningan Barat, Jakarta Selatan",
      dateOfBirth: "1994-09-12",
      cardLastFour: "7721",
      cardExpiry: "11/29",
      cardFrozen: false,
      dailyTransferLimit: 50000000,
      notifications: {
        instantTransfers: true,
        securityAlerts: true,
        monthlyDigest: true,
      },
      createdAt: new Date(now - 180 * day).toISOString(),
      updatedAt: new Date(now - 5 * day).toISOString(),
    },
  }

  const marcus: StoredAccount = {
    password: "Password123!",
    pin: "123456",
    profile: {
      id: "usr_marcus_03",
      fullName: "Marcus Chen",
      username: "mchen",
      email: "marcus@digibank.io",
      phone: "+1 (206) 719-5508",
      accountNumber: "DBK-7193-5508",
      balance: 125000000,
      currency: "IDR",
      tier: "Quantum Black",
      kycStatus: "VERIFIED",
      avatarColor: AVATAR_GRADIENTS[2].value,
      bio: "Distributed systems architect & angel investor.",
      address: "Jl. Asia Afrika No. 8, Bandung",
      dateOfBirth: "1991-02-27",
      cardLastFour: "5508",
      cardExpiry: "04/31",
      cardFrozen: false,
      dailyTransferLimit: 100000000,
      notifications: {
        instantTransfers: true,
        securityAlerts: true,
        monthlyDigest: true,
      },
      createdAt: new Date(now - 300 * day).toISOString(),
      updatedAt: new Date(now - 10 * day).toISOString(),
    },
  }

  const sora: StoredAccount = {
    password: "Password123!",
    pin: "123456",
    profile: {
      id: "usr_sora_04",
      fullName: "Sora Takahashi",
      username: "sora.t",
      email: "sora@digibank.io",
      phone: "+1 (310) 442-8842",
      accountNumber: "DBK-3309-8842",
      balance: 18750000,
      currency: "IDR",
      tier: "Horizon",
      kycStatus: "VERIFIED",
      avatarColor: AVATAR_GRADIENTS[3].value,
      bio: "Independent creative technologist & 3D motion director.",
      address: "Jl. Sunset Road No. 88, Badung, Bali",
      dateOfBirth: "1997-11-03",
      cardLastFour: "8842",
      cardExpiry: "06/29",
      cardFrozen: false,
      dailyTransferLimit: 25000000,
      notifications: {
        instantTransfers: true,
        securityAlerts: true,
        monthlyDigest: false,
      },
      createdAt: new Date(now - 95 * day).toISOString(),
      updatedAt: new Date(now - 3 * day).toISOString(),
    },
  }

  const nadia: StoredAccount = {
    password: "Password123!",
    pin: "123456",
    profile: {
      id: "usr_nadia_05",
      fullName: "Nadia Al-Mansoor",
      username: "nadia.m",
      email: "nadia@digibank.io",
      phone: "+1 (512) 905-2634",
      accountNumber: "DBK-9051-2634",
      balance: 74200000,
      currency: "IDR",
      tier: "Nova Prime",
      kycStatus: "VERIFIED",
      avatarColor: AVATAR_GRADIENTS[4].value,
      bio: "FinTech founder & payments infrastructure lead.",
      address: "Jl. Tunjungan No. 102, Surabaya",
      dateOfBirth: "1993-07-22",
      cardLastFour: "2634",
      cardExpiry: "09/30",
      cardFrozen: false,
      dailyTransferLimit: 50000000,
      notifications: {
        instantTransfers: true,
        securityAlerts: true,
        monthlyDigest: true,
      },
      createdAt: new Date(now - 140 * day).toISOString(),
      updatedAt: new Date(now - 1 * day).toISOString(),
    },
  }

  const alexTransactions: Transaction[] = [
    {
      id: "tx_seed_01",
      referenceCode: "TRX-2026-984210",
      type: "CREDIT",
      amount: 12500000,
      fee: 0,
      currency: "IDR",
      status: "COMPLETED",
      counterpartyName: "Marcus Chen",
      counterpartyAccount: "DBK-7193-5508",
      counterpartyAvatarColor: AVATAR_GRADIENTS[2].value,
      note: "Q4 API architecture retainer settlement",
      category: "Business",
      balanceAfter: 48500000,
      createdAt: new Date(now - 3 * hour).toISOString(),
    },
    {
      id: "tx_seed_02",
      referenceCode: "TRX-2026-981104",
      type: "DEBIT",
      amount: 1850000,
      fee: 0,
      currency: "IDR",
      status: "COMPLETED",
      counterpartyName: "Elena Vance",
      counterpartyAccount: "DBK-4410-7721",
      counterpartyAvatarColor: AVATAR_GRADIENTS[1].value,
      note: "Shared studio workspace & cloud credits",
      category: "Personal",
      balanceAfter: 36000000,
      createdAt: new Date(now - 1 * day - 4 * hour).toISOString(),
    },
    {
      id: "tx_seed_03",
      referenceCode: "TRX-2026-976540",
      type: "DEBIT",
      amount: 5000000,
      fee: 0,
      currency: "IDR",
      status: "COMPLETED",
      counterpartyName: "Nadia Al-Mansoor",
      counterpartyAccount: "DBK-9051-2634",
      counterpartyAvatarColor: AVATAR_GRADIENTS[4].value,
      note: "Syndicate micro-allocation tranche",
      category: "Investment",
      balanceAfter: 37850000,
      createdAt: new Date(now - 2 * day - 6 * hour).toISOString(),
    },
    {
      id: "tx_seed_04",
      referenceCode: "TRX-2026-970219",
      type: "CREDIT",
      amount: 6200000,
      fee: 0,
      currency: "IDR",
      status: "COMPLETED",
      counterpartyName: "Sora Takahashi",
      counterpartyAccount: "DBK-3309-8842",
      counterpartyAvatarColor: AVATAR_GRADIENTS[3].value,
      note: "Interactive showcase engineering milestone",
      category: "Business",
      balanceAfter: 42850000,
      createdAt: new Date(now - 4 * day).toISOString(),
    },
    {
      id: "tx_seed_05",
      referenceCode: "TRX-2026-965801",
      type: "DEBIT",
      amount: 750000,
      fee: 0,
      currency: "IDR",
      status: "COMPLETED",
      counterpartyName: "Elena Vance",
      counterpartyAccount: "DBK-4410-7721",
      counterpartyAvatarColor: AVATAR_GRADIENTS[1].value,
      note: "Team dinner split in SCBD",
      category: "Family & Friends",
      balanceAfter: 36650000,
      createdAt: new Date(now - 5 * day - 3 * hour).toISOString(),
    },
    {
      id: "tx_seed_06",
      referenceCode: "TRX-2026-951402",
      type: "CREDIT",
      amount: 18500000,
      fee: 0,
      currency: "IDR",
      status: "COMPLETED",
      counterpartyName: "DigiBank Treasury Payroll",
      counterpartyAccount: "DBK-0001-0001",
      counterpartyAvatarColor: AVATAR_GRADIENTS[0].value,
      note: "Direct deposit — Monthly salary",
      category: "Deposit",
      balanceAfter: 37400000,
      createdAt: new Date(now - 8 * day).toISOString(),
    },
  ]

  return {
    accounts: [alex, elena, marcus, sora, nadia],
    transactionsByAccount: {
      [alex.profile.accountNumber]: alexTransactions,
      [elena.profile.accountNumber]: [],
      [marcus.profile.accountNumber]: [],
      [sora.profile.accountNumber]: [],
      [nadia.profile.accountNumber]: [],
    },
  }
}

function loadDb(): MockDatabase {
  if (typeof window === "undefined") return createSeedDatabase()
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY_DB)
    if (!raw) {
      const seed = createSeedDatabase()
      window.localStorage.setItem(STORAGE_KEY_DB, JSON.stringify(seed))
      return seed
    }
    return JSON.parse(raw) as MockDatabase
  } catch {
    return createSeedDatabase()
  }
}

function saveDb(db: MockDatabase): void {
  if (typeof window === "undefined") return
  window.localStorage.setItem(STORAGE_KEY_DB, JSON.stringify(db))
}

function generateAccountNumber(existing: Set<string>): string {
  for (let i = 0; i < 30; i++) {
    const partA = Math.floor(1000 + Math.random() * 9000)
    const partB = Math.floor(1000 + Math.random() * 9000)
    const candidate = `DBK-${partA}-${partB}`
    if (!existing.has(candidate)) return candidate
  }
  return `DBK-${Date.now().toString().slice(-8, -4)}-${Date.now().toString().slice(-4)}`
}

function generateRefCode(): string {
  const rand = Math.floor(100000 + Math.random() * 900000)
  return `TRX-${new Date().getFullYear()}-${rand}`
}

function encodeToken(accountNumber: string): string {
  return `dbk_mock_${btoa(accountNumber)}`
}

function decodeToken(token: string): string | null {
  if (!token.startsWith("dbk_mock_")) return null
  try {
    return atob(token.replace("dbk_mock_", ""))
  } catch {
    return null
  }
}

export function getStoredToken(): string | null {
  if (typeof window === "undefined") return null
  return window.localStorage.getItem(STORAGE_KEY_SESSION)
}

export function setStoredToken(token: string | null): void {
  if (typeof window === "undefined") return
  if (token) {
    window.localStorage.setItem(STORAGE_KEY_SESSION, token)
  } else {
    window.localStorage.removeItem(STORAGE_KEY_SESSION)
  }
}

export const mockEngine = {
  async register(payload: RegisterPayload): Promise<AuthSession> {
    await delay(420)
    const db = loadDb()
    const normalizedEmail = payload.email.trim().toLowerCase()

    const duplicate = db.accounts.find(
      (acc) => acc.profile.email.toLowerCase() === normalizedEmail
    )
    if (duplicate) {
      throw new Error("An account with this email already exists.")
    }

    const existingNums = new Set(db.accounts.map((a) => a.profile.accountNumber))
    const accountNumber = generateAccountNumber(existingNums)
    const lastFour = accountNumber.slice(-4)
    const usernameBase =
      payload.fullName
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, ".")
        .replace(/^\.+|\.+$/g, "")
        .slice(0, 18) || "member"

    const nowIso = new Date().toISOString()
    const welcomeBalance = 5000000
    const avatarColor =
      AVATAR_GRADIENTS[db.accounts.length % AVATAR_GRADIENTS.length].value

    const newProfile: UserProfile = {
      id: `usr_${Date.now()}`,
      fullName: payload.fullName.trim(),
      username: usernameBase,
      email: normalizedEmail,
      phone: payload.phone.trim(),
      accountNumber,
      balance: welcomeBalance,
      currency: "IDR",
      tier: "Nova Prime",
      kycStatus: "VERIFIED",
      avatarColor,
      bio: "DigiBank digital account holder.",
      address: "",
      dateOfBirth: "",
      cardLastFour: lastFour,
      cardExpiry: "12/30",
      cardFrozen: false,
      dailyTransferLimit: 50000000,
      notifications: {
        instantTransfers: true,
        securityAlerts: true,
        monthlyDigest: true,
      },
      createdAt: nowIso,
      updatedAt: nowIso,
    }

    const welcomeTx: Transaction = {
      id: `tx_${Date.now()}`,
      referenceCode: generateRefCode(),
      type: "CREDIT",
      amount: welcomeBalance,
      fee: 0,
      currency: "IDR",
      status: "COMPLETED",
      counterpartyName: "DigiBank Onboarding Vault",
      counterpartyAccount: "DBK-0000-0001",
      counterpartyAvatarColor: AVATAR_GRADIENTS[0].value,
      note: "Welcome starter balance for DigiBank sandbox",
      category: "Welcome Bonus",
      balanceAfter: welcomeBalance,
      createdAt: nowIso,
    }

    db.accounts.push({
      profile: newProfile,
      password: payload.password,
      pin: payload.pin,
    })
    db.transactionsByAccount[accountNumber] = [welcomeTx]
    saveDb(db)

    const accessToken = encodeToken(accountNumber)
    setStoredToken(accessToken)
    return { accessToken, user: newProfile }
  },

  async login(payload: LoginPayload): Promise<AuthSession> {
    await delay(360)
    const db = loadDb()
    const id = payload.identifier.trim().toLowerCase()

    const match = db.accounts.find(
      (acc) =>
        acc.profile.email.toLowerCase() === id ||
        acc.profile.accountNumber.toLowerCase() === id ||
        acc.profile.username.toLowerCase() === id
    )

    if (!match || match.password !== payload.password) {
      throw new Error("Invalid credentials. Check your email/account number and password.")
    }

    const accessToken = encodeToken(match.profile.accountNumber)
    setStoredToken(accessToken)
    return { accessToken, user: match.profile }
  },

  async getMe(token: string): Promise<UserProfile> {
    await delay(140)
    const accountNumber = decodeToken(token)
    if (!accountNumber) throw new Error("Session expired.")
    const db = loadDb()
    const match = db.accounts.find((a) => a.profile.accountNumber === accountNumber)
    if (!match) throw new Error("Account not found.")
    return match.profile
  },

  async getTransactions(token: string): Promise<Transaction[]> {
    await delay(160)
    const accountNumber = decodeToken(token)
    if (!accountNumber) throw new Error("Unauthorized")
    const db = loadDb()
    return db.transactionsByAccount[accountNumber] || []
  },

  async getRecipients(token: string): Promise<RecipientDirectoryItem[]> {
    await delay(120)
    const accountNumber = decodeToken(token)
    const db = loadDb()
    return db.accounts
      .filter((a) => a.profile.accountNumber !== accountNumber)
      .map((a) => ({
        accountNumber: a.profile.accountNumber,
        fullName: a.profile.fullName,
        username: a.profile.username,
        tier: a.profile.tier,
        avatarColor: a.profile.avatarColor,
        verified: a.profile.kycStatus === "VERIFIED",
      }))
  },

  async lookupRecipient(
    token: string,
    query: string
  ): Promise<RecipientDirectoryItem> {
    await delay(260)
    const senderAccountNumber = decodeToken(token)
    const clean = query.trim().toUpperCase()
    if (!clean) {
      throw new Error("Please enter a DigiBank account number.")
    }
    const db = loadDb()
    const target = db.accounts.find(
      (a) =>
        a.profile.accountNumber.toUpperCase() === clean ||
        a.profile.username.toUpperCase() === clean.replace(/^@/, "") ||
        a.profile.email.toUpperCase() === clean
    )
    if (!target) {
      throw new Error("No DigiBank account found matching that account number or handle.")
    }
    if (target.profile.accountNumber === senderAccountNumber) {
      throw new Error("You cannot transfer funds to your own primary account.")
    }
    return {
      accountNumber: target.profile.accountNumber,
      fullName: target.profile.fullName,
      username: target.profile.username,
      tier: target.profile.tier,
      avatarColor: target.profile.avatarColor,
      verified: target.profile.kycStatus === "VERIFIED",
    }
  },

  async executeIntrabankTransfer(
    token: string,
    payload: IntrabankTransferPayload
  ): Promise<IntrabankTransferResult> {
    await delay(550)
    const senderAccountNumber = decodeToken(token)
    if (!senderAccountNumber) throw new Error("Unauthorized session.")

    const db = loadDb()
    const sender = db.accounts.find(
      (a) => a.profile.accountNumber === senderAccountNumber
    )
    if (!sender) throw new Error("Sender account not found.")

    if (sender.profile.cardFrozen) {
      throw new Error("Transfers are paused while your card/vault lock is active.")
    }

    if (sender.pin !== payload.pin.trim()) {
      throw new Error("Invalid 6-digit security PIN. Please try again.")
    }

    const recipient = db.accounts.find(
      (a) =>
        a.profile.accountNumber.toUpperCase() ===
        payload.recipientAccountNumber.trim().toUpperCase()
    )
    if (!recipient) {
      throw new Error("Recipient account could not be verified.")
    }
    if (recipient.profile.accountNumber === sender.profile.accountNumber) {
      throw new Error("Cannot transfer to your own account.")
    }

    const amount = Math.round(Number(payload.amount))
    if (!Number.isFinite(amount) || amount <= 0) {
      throw new Error("Transfer amount must be greater than Rp 0.")
    }
    if (amount > sender.profile.balance) {
      throw new Error("Insufficient balance for this intrabank transfer.")
    }
    if (amount > sender.profile.dailyTransferLimit) {
      throw new Error("Transfer exceeds your daily transfer limit.")
    }

    const nowIso = new Date().toISOString()
    const refCode = generateRefCode()

    sender.profile.balance = Math.round(sender.profile.balance - amount)
    sender.profile.updatedAt = nowIso

    recipient.profile.balance = Math.round(recipient.profile.balance + amount)
    recipient.profile.updatedAt = nowIso

    const senderTx: Transaction = {
      id: `tx_${Date.now()}_out`,
      referenceCode: refCode,
      type: "DEBIT",
      amount,
      fee: 0,
      currency: "IDR",
      status: "COMPLETED",
      counterpartyName: recipient.profile.fullName,
      counterpartyAccount: recipient.profile.accountNumber,
      counterpartyAvatarColor: recipient.profile.avatarColor,
      note: payload.note.trim() || "Intrabank instant transfer",
      category: payload.category,
      balanceAfter: sender.profile.balance,
      createdAt: nowIso,
    }

    const recipientTx: Transaction = {
      id: `tx_${Date.now()}_in`,
      referenceCode: refCode,
      type: "CREDIT",
      amount,
      fee: 0,
      currency: "IDR",
      status: "COMPLETED",
      counterpartyName: sender.profile.fullName,
      counterpartyAccount: sender.profile.accountNumber,
      counterpartyAvatarColor: sender.profile.avatarColor,
      note: payload.note.trim() || "Intrabank instant transfer",
      category: payload.category,
      balanceAfter: recipient.profile.balance,
      createdAt: nowIso,
    }

    db.transactionsByAccount[sender.profile.accountNumber] = [
      senderTx,
      ...(db.transactionsByAccount[sender.profile.accountNumber] || []),
    ]
    db.transactionsByAccount[recipient.profile.accountNumber] = [
      recipientTx,
      ...(db.transactionsByAccount[recipient.profile.accountNumber] || []),
    ]

    saveDb(db)

    return {
      transaction: senderTx,
      updatedUser: sender.profile,
    }
  },

  async updateProfile(
    token: string,
    payload: UpdateProfilePayload
  ): Promise<UserProfile> {
    await delay(380)
    const accountNumber = decodeToken(token)
    if (!accountNumber) throw new Error("Unauthorized session.")

    const db = loadDb()
    const account = db.accounts.find((a) => a.profile.accountNumber === accountNumber)
    if (!account) throw new Error("Account not found.")

    const normalizedEmail = payload.email.trim().toLowerCase()
    const emailConflict = db.accounts.find(
      (a) =>
        a.profile.accountNumber !== accountNumber &&
        a.profile.email.toLowerCase() === normalizedEmail
    )
    if (emailConflict) {
      throw new Error("That email address is already registered to another account.")
    }

    account.profile = {
      ...account.profile,
      fullName: payload.fullName.trim(),
      username: payload.username.trim().replace(/^@/, ""),
      email: normalizedEmail,
      phone: payload.phone.trim(),
      address: payload.address.trim(),
      bio: payload.bio.trim(),
      dateOfBirth: payload.dateOfBirth,
      avatarColor: payload.avatarColor || account.profile.avatarColor,
      notifications: payload.notifications ?? account.profile.notifications,
      updatedAt: new Date().toISOString(),
    }

    saveDb(db)
    return account.profile
  },

  async changePassword(
    token: string,
    payload: ChangePasswordPayload
  ): Promise<void> {
    await delay(360)
    const accountNumber = decodeToken(token)
    if (!accountNumber) throw new Error("Unauthorized session.")
    const db = loadDb()
    const account = db.accounts.find((a) => a.profile.accountNumber === accountNumber)
    if (!account) throw new Error("Account not found.")
    if (account.password !== payload.currentPassword) {
      throw new Error("Current password is incorrect.")
    }
    if (payload.newPassword.length < 8) {
      throw new Error("New password must be at least 8 characters long.")
    }
    account.password = payload.newPassword
    account.profile.updatedAt = new Date().toISOString()
    saveDb(db)
  },

  async changePin(token: string, payload: ChangePinPayload): Promise<void> {
    await delay(340)
    const accountNumber = decodeToken(token)
    if (!accountNumber) throw new Error("Unauthorized session.")
    const db = loadDb()
    const account = db.accounts.find((a) => a.profile.accountNumber === accountNumber)
    if (!account) throw new Error("Account not found.")
    if (account.pin !== payload.currentPin) {
      throw new Error("Current 6-digit PIN is incorrect.")
    }
    if (!/^\d{6}$/.test(payload.newPin)) {
      throw new Error("New PIN must be exactly 6 numeric digits.")
    }
    account.pin = payload.newPin
    account.profile.updatedAt = new Date().toISOString()
    saveDb(db)
  },

  async toggleCardFreeze(token: string, frozen: boolean): Promise<UserProfile> {
    await delay(220)
    const accountNumber = decodeToken(token)
    if (!accountNumber) throw new Error("Unauthorized session.")
    const db = loadDb()
    const account = db.accounts.find((a) => a.profile.accountNumber === accountNumber)
    if (!account) throw new Error("Account not found.")
    account.profile.cardFrozen = frozen
    account.profile.updatedAt = new Date().toISOString()
    saveDb(db)
    return account.profile
  },

  resetDemoDatabase(): void {
    if (typeof window === "undefined") return
    const seed = createSeedDatabase()
    window.localStorage.setItem(STORAGE_KEY_DB, JSON.stringify(seed))
  },
}
