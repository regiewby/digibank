import { DIGIBANK_CONFIG } from "./config"
import { getStoredToken, mockEngine, setStoredToken } from "./mock-engine"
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

export class DigiBankApiError extends Error {
  status: number
  constructor(message: string, status = 400) {
    super(message)
    this.name = "DigiBankApiError"
    this.status = status
  }
}

async function requestHttp<T>(
  endpoint: string,
  options: RequestInit = {}
): Promise<T> {
  const token = getStoredToken()
  const headers = new Headers(options.headers)
  headers.set("Content-Type", "application/json")
  if (token) {
    headers.set("Authorization", `Bearer ${token}`)
  }

  const res = await fetch(`${DIGIBANK_CONFIG.apiBaseUrl}${endpoint}`, {
    ...options,
    headers,
  })

  if (!res.ok) {
    let message = `Request failed (${res.status})`
    try {
      const body = (await res.json()) as { message?: string; error?: string }
      message = body.message || body.error || message
    } catch {
      // Ignore non-JSON error body
    }
    throw new DigiBankApiError(message, res.status)
  }

  if (res.status === 204) {
    return undefined as T
  }

  return (await res.json()) as T
}

export const digibankClient = {
  isMockMode: DIGIBANK_CONFIG.useMockApi,
  apiBaseUrl: DIGIBANK_CONFIG.apiBaseUrl,

  async register(payload: RegisterPayload): Promise<AuthSession> {
    if (DIGIBANK_CONFIG.useMockApi) {
      return mockEngine.register(payload)
    }
    const session = await requestHttp<AuthSession>(
      DIGIBANK_CONFIG.endpoints.register,
      { method: "POST", body: JSON.stringify(payload) }
    )
    setStoredToken(session.accessToken)
    return session
  },

  async login(payload: LoginPayload): Promise<AuthSession> {
    if (DIGIBANK_CONFIG.useMockApi) {
      return mockEngine.login(payload)
    }
    const session = await requestHttp<AuthSession>(
      DIGIBANK_CONFIG.endpoints.login,
      { method: "POST", body: JSON.stringify(payload) }
    )
    setStoredToken(session.accessToken)
    return session
  },

  logout(): void {
    setStoredToken(null)
  },

  async getMe(): Promise<UserProfile> {
    const token = getStoredToken()
    if (!token) throw new DigiBankApiError("Not authenticated", 401)
    if (DIGIBANK_CONFIG.useMockApi) {
      return mockEngine.getMe(token)
    }
    return requestHttp<UserProfile>(DIGIBANK_CONFIG.endpoints.me)
  },

  async getTransactions(): Promise<Transaction[]> {
    const token = getStoredToken()
    if (!token) throw new DigiBankApiError("Not authenticated", 401)
    if (DIGIBANK_CONFIG.useMockApi) {
      return mockEngine.getTransactions(token)
    }
    return requestHttp<Transaction[]>(DIGIBANK_CONFIG.endpoints.transactions)
  },

  async getRecipients(): Promise<RecipientDirectoryItem[]> {
    const token = getStoredToken()
    if (!token) throw new DigiBankApiError("Not authenticated", 401)
    if (DIGIBANK_CONFIG.useMockApi) {
      return mockEngine.getRecipients(token)
    }
    return requestHttp<RecipientDirectoryItem[]>(
      DIGIBANK_CONFIG.endpoints.recipients
    )
  },

  async lookupRecipient(query: string): Promise<RecipientDirectoryItem> {
    const token = getStoredToken()
    if (!token) throw new DigiBankApiError("Not authenticated", 401)
    if (DIGIBANK_CONFIG.useMockApi) {
      return mockEngine.lookupRecipient(token, query)
    }
    const params = new URLSearchParams({ accountNumber: query })
    return requestHttp<RecipientDirectoryItem>(
      `${DIGIBANK_CONFIG.endpoints.lookupRecipient}?${params.toString()}`
    )
  },

  async executeIntrabankTransfer(
    payload: IntrabankTransferPayload
  ): Promise<IntrabankTransferResult> {
    const token = getStoredToken()
    if (!token) throw new DigiBankApiError("Not authenticated", 401)
    if (DIGIBANK_CONFIG.useMockApi) {
      return mockEngine.executeIntrabankTransfer(token, payload)
    }
    return requestHttp<IntrabankTransferResult>(
      DIGIBANK_CONFIG.endpoints.intrabankTransfer,
      { method: "POST", body: JSON.stringify(payload) }
    )
  },

  async updateProfile(payload: UpdateProfilePayload): Promise<UserProfile> {
    const token = getStoredToken()
    if (!token) throw new DigiBankApiError("Not authenticated", 401)
    if (DIGIBANK_CONFIG.useMockApi) {
      return mockEngine.updateProfile(token, payload)
    }
    return requestHttp<UserProfile>(DIGIBANK_CONFIG.endpoints.updateProfile, {
      method: "PATCH",
      body: JSON.stringify(payload),
    })
  },

  async changePassword(payload: ChangePasswordPayload): Promise<void> {
    const token = getStoredToken()
    if (!token) throw new DigiBankApiError("Not authenticated", 401)
    if (DIGIBANK_CONFIG.useMockApi) {
      return mockEngine.changePassword(token, payload)
    }
    await requestHttp<void>(DIGIBANK_CONFIG.endpoints.changePassword, {
      method: "POST",
      body: JSON.stringify(payload),
    })
  },

  async changePin(payload: ChangePinPayload): Promise<void> {
    const token = getStoredToken()
    if (!token) throw new DigiBankApiError("Not authenticated", 401)
    if (DIGIBANK_CONFIG.useMockApi) {
      return mockEngine.changePin(token, payload)
    }
    await requestHttp<void>(DIGIBANK_CONFIG.endpoints.changePin, {
      method: "POST",
      body: JSON.stringify(payload),
    })
  },

  async toggleCardFreeze(frozen: boolean): Promise<UserProfile> {
    const token = getStoredToken()
    if (!token) throw new DigiBankApiError("Not authenticated", 401)
    if (DIGIBANK_CONFIG.useMockApi) {
      return mockEngine.toggleCardFreeze(token, frozen)
    }
    return requestHttp<UserProfile>(DIGIBANK_CONFIG.endpoints.toggleCardFreeze, {
      method: "PATCH",
      body: JSON.stringify({ frozen }),
    })
  },

  resetDemoData(): void {
    mockEngine.resetDemoDatabase()
  },
}
