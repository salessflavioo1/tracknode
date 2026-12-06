import type { ReactElement } from 'react'
import './BrandMark.css'

/** Marca TrackNode do protótipo (hexágono com selo de verificação). */
export function BrandMark(): ReactElement {
  return (
    <span className="brand">
      <svg className="brand__symbol" viewBox="0 0 64 64" aria-hidden="true" focusable="false">
        <defs>
          <linearGradient id="brand-gradient" x1="8" y1="4" x2="56" y2="60" gradientUnits="userSpaceOnUse">
            <stop offset="0" stopColor="#3B7BFF" />
            <stop offset="1" stopColor="#1645E0" />
          </linearGradient>
        </defs>
        <path d="M32 6 54.52 19v26L32 58 9.48 45V19Z" fill="url(#brand-gradient)" stroke="url(#brand-gradient)" strokeWidth="6" strokeLinejoin="round" />
        <path d="m17 33 10 10 13.99-15.54" fill="none" stroke="#fff" strokeWidth="5" strokeLinecap="round" strokeLinejoin="round" />
        <circle cx="17" cy="33" r="4.5" fill="#fff" />
        <circle cx="27" cy="43" r="4.5" fill="#fff" />
        <path d="M38.5 23a6.5 6.5 0 1 1 13 0 6.5 6.5 0 1 1-13 0Zm3.9 0a2.6 2.6 0 1 1 5.2 0 2.6 2.6 0 1 1-5.2 0Z" fill="#fff" fillRule="evenodd" />
      </svg>
      <span className="brand__name">
        Track<span className="brand__accent">Node</span>
      </span>
    </span>
  )
}
