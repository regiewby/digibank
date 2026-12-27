import { AppShell } from "@/components/banking/app-shell"

export default function BankingLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return <AppShell>{children}</AppShell>
}
