export const DIGIBANK_CONFIG = {
  apiBaseUrl:
    process.env.NEXT_PUBLIC_API_BASE_URL?.replace(/\/+$/, "") ||
    "http://localhost:8080/api/v1",
  useMockApi:
    process.env.NEXT_PUBLIC_USE_MOCK_API !== "false",
  endpoints: {
    register: "/auth/register",
    login: "/auth/login",
    me: "/accounts/me",
    updateProfile: "/accounts/me/profile",
    changePassword: "/accounts/me/password",
    changePin: "/accounts/me/pin",
    toggleCardFreeze: "/accounts/me/card/freeze",
    lookupRecipient: "/transfers/intrabank/lookup",
    intrabankTransfer: "/transfers/intrabank",
    recipients: "/transfers/recipients",
    transactions: "/transactions",
  },
} as const

export const DEMO_CREDENTIALS = {
  email: "alex@digibank.io",
  password: "Password123!",
  pin: "123456",
  accountNumber: "DBK-8842-1094",
} as const

export const AVATAR_GRADIENTS = [
  { id: "cyan", label: "Cyber Cyan", value: "from-cyan-400 via-sky-500 to-indigo-600" },
  { id: "emerald", label: "Quantum Emerald", value: "from-emerald-400 via-teal-500 to-cyan-600" },
  { id: "violet", label: "Plasma Violet", value: "from-violet-400 via-purple-500 to-fuchsia-600" },
  { id: "amber", label: "Solar Gold", value: "from-amber-400 via-orange-500 to-rose-500" },
  { id: "rose", label: "Neon Crimson", value: "from-rose-400 via-pink-500 to-indigo-600" },
] as const
