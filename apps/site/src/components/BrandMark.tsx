import { useId } from "react";

interface BrandMarkProps {
  className?: string;
  variant?: "badge" | "mono";
}

/**
 * Custom geometric brand mark for miwifi: a terminal prompt chevron (`>`)
 * radiating concentric Wi-Fi waves from a central signal dot.
 */
export function BrandMark({ className = "h-7 w-7", variant = "badge" }: BrandMarkProps) {
  const uid = useId();

  if (variant === "mono") {
    return (
      <svg viewBox="0 0 64 64" fill="none" className={className} aria-hidden="true">
        <path
          d="M15 21L26 32L15 43"
          stroke="currentColor"
          strokeWidth="4.8"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
        <circle cx="31.5" cy="32" r="2.8" fill="currentColor" />
        <path
          d="M38.1 25.2A9.5 9.5 0 0 1 38.1 38.8"
          stroke="currentColor"
          strokeOpacity="0.88"
          strokeWidth="4.4"
          strokeLinecap="round"
        />
        <path
          d="M43.7 19.4A17.5 17.5 0 0 1 43.7 44.6"
          stroke="currentColor"
          strokeOpacity="0.56"
          strokeWidth="4.4"
          strokeLinecap="round"
        />
      </svg>
    );
  }

  const bgId = `${uid}-bg`;
  const ringId = `${uid}-ring`;

  return (
    <svg viewBox="0 0 64 64" fill="none" className={className} aria-hidden="true">
      <defs>
        <linearGradient id={bgId} x1="32" y1="2" x2="32" y2="62" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#6b77e5" />
          <stop offset="100%" stopColor="#4b56bf" />
        </linearGradient>
        <linearGradient id={ringId} x1="32" y1="2" x2="32" y2="62" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#ffffff" stopOpacity="0.34" />
          <stop offset="100%" stopColor="#ffffff" stopOpacity="0.06" />
        </linearGradient>
      </defs>
      <rect x="2" y="2" width="60" height="60" rx="15" fill={`url(#${bgId})`} />
      <rect x="2.5" y="2.5" width="59" height="59" rx="14.5" stroke={`url(#${ringId})`} strokeWidth="1" />
      <path
        d="M15 21L26 32L15 43"
        stroke="#ffffff"
        strokeWidth="4.5"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <circle cx="31.5" cy="32" r="2.75" fill="#ffffff" />
      <path
        d="M38.1 25.2A9.5 9.5 0 0 1 38.1 38.8"
        stroke="#ffffff"
        strokeOpacity="0.9"
        strokeWidth="4.2"
        strokeLinecap="round"
      />
      <path
        d="M43.7 19.4A17.5 17.5 0 0 1 43.7 44.6"
        stroke="#ffffff"
        strokeOpacity="0.58"
        strokeWidth="4.2"
        strokeLinecap="round"
      />
    </svg>
  );
}
