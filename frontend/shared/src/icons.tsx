import type { SVGProps } from "react";

type IconProps = SVGProps<SVGSVGElement>;

function base(props: IconProps) {
  return {
    viewBox: "0 0 24 24",
    fill: "none",
    stroke: "currentColor",
    strokeWidth: 1.6,
    strokeLinecap: "round" as const,
    strokeLinejoin: "round" as const,
    "aria-hidden": true,
    ...props,
  };
}

export function SearchIcon(props: IconProps) {
  return (
    <svg {...base(props)}>
      <circle cx="11" cy="11" r="6.5" />
      <path d="m16 16 4 4" />
    </svg>
  );
}

export function PlusIcon(props: IconProps) {
  return (
    <svg {...base(props)}>
      <path d="M12 5v14M5 12h14" />
    </svg>
  );
}

export function RefreshIcon(props: IconProps) {
  return (
    <svg {...base(props)}>
      <path d="M20 11a8 8 0 1 0-2.3 5.7" />
      <path d="M20 4v7h-7" />
    </svg>
  );
}

export function CloseIcon(props: IconProps) {
  return (
    <svg {...base(props)}>
      <path d="m6 6 12 12M18 6 6 18" />
    </svg>
  );
}

export function ChevronRightIcon(props: IconProps) {
  return (
    <svg {...base(props)}>
      <path d="m9 5 7 7-7 7" />
    </svg>
  );
}

export function UsersIcon(props: IconProps) {
  return (
    <svg {...base(props)}>
      <circle cx="9" cy="8" r="3.2" />
      <path d="M3.5 19c.5-3.2 2.6-5 5.5-5s5 1.8 5.5 5" />
      <path d="M16 5.5a3 3 0 0 1 0 5.8M17.5 14c2 .5 3.2 2.2 3.5 5" />
    </svg>
  );
}

export function AuditIcon(props: IconProps) {
  return (
    <svg {...base(props)}>
      <path d="M6 3.5h9l3 3V20H6z" />
      <path d="M9 9h6M9 12.5h6M9 16h4" />
    </svg>
  );
}

export function RouteIcon(props: IconProps) {
  return (
    <svg {...base(props)}>
      <circle cx="5" cy="6" r="2" />
      <circle cx="19" cy="18" r="2" />
      <path d="M7 6h5a4 4 0 0 1 4 4v1a4 4 0 0 0 4 4h-1" />
    </svg>
  );
}

export function CopyIcon(props: IconProps) {
  return (
    <svg {...base(props)}>
      <rect x="8" y="8" width="11" height="11" rx="1.5" />
      <path d="M16 8V5.5A1.5 1.5 0 0 0 14.5 4h-9A1.5 1.5 0 0 0 4 5.5v9A1.5 1.5 0 0 0 5.5 16H8" />
    </svg>
  );
}

export function CheckIcon(props: IconProps) {
  return (
    <svg {...base(props)}>
      <path d="m5 12 4.5 4.5L19 7" />
    </svg>
  );
}

export function AuthMark(props: IconProps) {
  return (
    <svg {...base({ viewBox: "0 0 28 28", ...props })}>
      <path d="M14 3.5 23 7v6.2c0 5.6-3.7 9.5-9 11.3-5.3-1.8-9-5.7-9-11.3V7z" />
      <circle cx="14" cy="12" r="2.4" />
      <path d="M14 14.4v4.2" />
    </svg>
  );
}

export function ProxyMark(props: IconProps) {
  return (
    <svg {...base({ viewBox: "0 0 28 28", ...props })}>
      <circle cx="7" cy="8" r="2.6" />
      <circle cx="21" cy="20" r="2.6" />
      <path d="M9.6 8h5.2a4 4 0 0 1 4 4v1.2a4 4 0 0 0 4 4h-1.8" />
      <path d="m18.5 20-2-2M18.5 20l-2 2" />
    </svg>
  );
}
