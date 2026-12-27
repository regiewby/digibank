# DigiBank Web Client

A modern, futuristic digital banking web client built with **Next.js (App Router)**, **TypeScript**, **Tailwind CSS v4**, and **shadcn/ui** — designed for portfolio showcase and ready to connect to a live `digibank` backend API.

## MVP Features

- **Register (`/register`)**: Live holographic virtual card preview, password strength meter, automated `DBK-XXXX-XXXX` account provisioning, and 6-digit transaction PIN setup.
- **Login (`/login`)**: Authenticate with email, username, or account number, plus a one-click demo vault login for quick portfolio previews.
- **Dashboard (`/dashboard`)**: Interactive balance vault with privacy toggle, holographic virtual card with instant lock switch, cashflow pulse visualization, quick intrabank contacts, and searchable ledger with digital receipts.
- **Intrabank Transfer (`/transfer`)**: Real-time DigiBank recipient lookup & verification, zero-fee settlement, quick amount chips, 6-digit PIN authorization dialog, and copyable/downloadable digital receipts.
- **Edit Profile (`/profile`)**: Update personal identity details and avatar accent, rotate password or 6-digit transfer PIN, toggle card lock & notifications, and inspect API client endpoints.

## Demo Sandbox Credentials

Out of the box, the app runs in **Interactive Sandbox Mode** (`NEXT_PUBLIC_USE_MOCK_API=true`) backed by `localStorage`:

- **Email**: `alex@digibank.io`
- **Password**: `Password123!`
- **Transfer PIN**: `123456`
- **Account Number**: `DBK-8842-1094`
- **Currency**: Indonesian Rupiah (`IDR` / `Rp`) with `Rp 48.500.000` seeded demo balance (new registrations receive `Rp 5.000.000` starter balance)

## Connecting to Your Live `digibank` Backend

1. Copy `.env.example` to `.env.local`:
   ```bash
   cp .env.example .env.local
   ```
2. Set `NEXT_PUBLIC_USE_MOCK_API=false` and point `NEXT_PUBLIC_API_BASE_URL` to your backend server (e.g. `http://localhost:8080/api/v1`).
3. Customize endpoint paths or payload shapes in `src/lib/digibank/config.ts` and `src/lib/digibank/api-client.ts`.

## Getting Started

```bash
npm install
npm run dev
```

Open [http://localhost:3000](http://localhost:3000) to view the application.
