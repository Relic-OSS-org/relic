type LogoMarkProps = { size: number };

export function LogoMark({ size }: LogoMarkProps) {
  return (
    <svg aria-hidden="true" width={size} height={size} viewBox="0 0 32 32">
      <rect width="32" height="32" rx="8" fill="#2B59FF" />
      <g transform="translate(16 16.4) scale(.72) translate(-16 -16)">
        <rect x="9.5" y="3" width="13" height="4.6" rx="1.8" fill="#FFFFFF" />
        <path
          d="M10.5 8.6h11v1.2c0 .9.5 1.6 1.2 2.1A7 7 0 0 1 26 18v5.5a5.5 5.5 0 0 1-5.5 5.5h-9A5.5 5.5 0 0 1 6 23.5V18a7 7 0 0 1 3.3-6.1c.7-.5 1.2-1.2 1.2-2.1z"
          fill="#FFFFFF"
        />
        <circle cx="19.6" cy="16.2" r="2.6" fill="#FFC83D" />
        <path
          d="M6 24.2l5.1-5a1.5 1.5 0 0 1 2.1 0l8.9 9.2a5.5 5.5 0 0 1-1.6.6h-9A5.5 5.5 0 0 1 6 23.5z"
          fill="#2B59FF"
        />
      </g>
    </svg>
  );
}

export function Check({ size = 18, color = '#12A877', width = 2.6 }: { size?: number; color?: string; width?: number }) {
  return (
    <svg
      aria-hidden="true"
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke={color}
      strokeWidth={width}
      strokeLinecap="round"
      strokeLinejoin="round"
      style={{ flex: '0 0 auto' }}
    >
      <path d="M20 6 9 17l-5-5" />
    </svg>
  );
}
