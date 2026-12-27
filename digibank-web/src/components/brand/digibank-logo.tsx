import { cn } from "@/lib/utils";

interface DigiBankLogoProps {
  className?: string;
  showSubtitle?: boolean;
  size?: "sm" | "md" | "lg";
}

export function DigiBankLogo({
  className,
  showSubtitle = false,
  size = "md",
}: DigiBankLogoProps) {
  const iconSize =
    size === "sm" ? "size-8" : size === "lg" ? "size-11" : "size-9";
  const textSize =
    size === "sm" ? "text-base" : size === "lg" ? "text-xl" : "text-lg";

  return (
    <div
      className={cn("inline-flex items-center gap-2.5 select-none", className)}
    >
      <div
        className={cn(
          "relative flex items-center justify-center rounded-xl bg-gradient-to-br from-cyan-400 via-sky-500 to-indigo-600 p-[1px] shadow-lg shadow-cyan-500/20",
          iconSize,
        )}
      >
        <div className="flex size-full items-center justify-center rounded-[11px] bg-slate-950/90">
          <svg
            viewBox="0 0 24 24"
            fill="none"
            className="size-5"
            aria-hidden="true"
          >
            <path
              d="M4.5 7.5L12 3.5L19.5 7.5V16.5L12 20.5L4.5 16.5V7.5Z"
              stroke="url(#dbk-grad)"
              strokeWidth="1.75"
              strokeLinejoin="round"
            />
            <path
              d="M8.5 10H13.2C14.7 10 15.7 10.9 15.7 12.2C15.7 13.5 14.7 14.4 13.2 14.4H8.5V10Z"
              fill="url(#dbk-grad)"
              fillOpacity="0.9"
            />
            <circle cx="16.5" cy="8.2" r="1.3" fill="#34d399" />
            <defs>
              <linearGradient
                id="dbk-grad"
                x1="4.5"
                y1="3.5"
                x2="19.5"
                y2="20.5"
                gradientUnits="userSpaceOnUse"
              >
                <stop stopColor="#38e8ff" />
                <stop offset="0.55" stopColor="#60a5fa" />
                <stop offset="1" stopColor="#818cf8" />
              </linearGradient>
            </defs>
          </svg>
        </div>
      </div>

      <div className="flex flex-col leading-none">
        <span
          className={cn(
            "font-heading font-bold tracking-tight text-foreground",
            textSize,
          )}
        >
          DIGI<span className="text-cyan-400">BANK</span>
        </span>
      </div>
    </div>
  );
}
