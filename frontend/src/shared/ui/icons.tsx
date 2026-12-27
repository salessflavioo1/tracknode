import type { ReactElement, SVGProps } from 'react'

type IconProps = Readonly<{ size?: number } & Omit<SVGProps<SVGSVGElement>, 'width' | 'height'>>

const base = (size: number, props: Omit<IconProps, 'size'>) => ({
  width: size,
  height: size,
  viewBox: '0 0 24 24',
  fill: 'none',
  stroke: 'currentColor',
  strokeLinecap: 'round' as const,
  strokeLinejoin: 'round' as const,
  'aria-hidden': true,
  focusable: false,
  ...props,
})

export const CheckIcon = ({ size = 24, strokeWidth = 2.6, ...p }: IconProps): ReactElement => (
  <svg {...base(size, { strokeWidth, ...p })}><path d="M5 12.5 10 17.5 19.5 7" /></svg>
)
export const ClockIcon = ({ size = 24, strokeWidth = 2.4, ...p }: IconProps): ReactElement => (
  <svg {...base(size, { strokeWidth, ...p })}><circle cx="12" cy="12" r="8.5" /><path d="M12 7.5V12l3 2" /></svg>
)
export const WarningIcon = ({ size = 24, strokeWidth = 2.6, ...p }: IconProps): ReactElement => (
  <svg {...base(size, { strokeWidth, ...p })}><path d="M12 3.5 21.5 20h-19z" /><path d="M12 10v4.5" /><path d="M12 17.4v.1" /></svg>
)
export const CrossIcon = ({ size = 24, strokeWidth = 3.4, ...p }: IconProps): ReactElement => (
  <svg {...base(size, { strokeWidth, ...p })}><path d="M6 6 18 18M18 6 6 18" /></svg>
)
export const SearchOffIcon = ({ size = 24, strokeWidth = 2.4, ...p }: IconProps): ReactElement => (
  <svg {...base(size, { strokeWidth, ...p })}><circle cx="11" cy="11" r="6.5" /><path d="m16 16 4.5 4.5" /><path d="m9 9 4 4M13 9l-4 4" /></svg>
)
export const RefreshIcon = ({ size = 18, strokeWidth = 2.4, ...p }: IconProps): ReactElement => (
  <svg {...base(size, { strokeWidth, ...p })}><path d="M20 12a8 8 0 1 1-2.5-5.8" /><path d="M20 4v5h-5" /></svg>
)
export const InfoIcon = ({ size = 24, strokeWidth = 2.4, ...p }: IconProps): ReactElement => (
  <svg {...base(size, { strokeWidth, ...p })}><circle cx="12" cy="12" r="8.5" /><path d="M12 11v5.5" /><path d="M12 7.6v.1" /></svg>
)
export const ImageIcon = ({ size = 24, strokeWidth = 2, ...p }: IconProps): ReactElement => (
  <svg {...base(size, { strokeWidth, ...p })}><rect x="3" y="4" width="18" height="16" rx="2.5" /><circle cx="8.5" cy="9.5" r="1.5" /><path d="m4 18 5-5 3.5 3.5L16 13l4.5 4.5" /></svg>
)
