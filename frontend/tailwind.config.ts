import type { Config } from "tailwindcss";

// Design system for the "research console" aesthetic: a deep ink background,
// warm parchment text, and a single signal-amber accent reserved for citations
// and grounded state. Colors are exposed as CSS variables in globals.css so the
// palette lives in one place.
const config: Config = {
  content: ["./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        ink: {
          900: "var(--ink-900)",
          800: "var(--ink-800)",
          700: "var(--ink-700)",
          600: "var(--ink-600)",
        },
        parchment: "var(--parchment)",
        muted: "var(--muted)",
        faint: "var(--faint)",
        signal: "var(--signal)",
        "signal-dim": "var(--signal-dim)",
        cite: "var(--cite)",
        abstain: "var(--abstain)",
        line: "var(--line)",
      },
      fontFamily: {
        // Distinctive pairing: a grotesque display + a humanist mono for the
        // "technical document" feel. Loaded via next/font in layout.tsx.
        display: ["var(--font-display)", "ui-sans-serif", "system-ui"],
        mono: ["var(--font-mono)", "ui-monospace", "monospace"],
      },
      keyframes: {
        "fade-up": {
          "0%": { opacity: "0", transform: "translateY(8px)" },
          "100%": { opacity: "1", transform: "translateY(0)" },
        },
        "cursor-blink": {
          "0%, 49%": { opacity: "1" },
          "50%, 100%": { opacity: "0" },
        },
        shimmer: {
          "100%": { transform: "translateX(100%)" },
        },
      },
      animation: {
        "fade-up": "fade-up 0.5s cubic-bezier(0.22, 1, 0.36, 1) both",
        "cursor-blink": "cursor-blink 1.1s steps(1) infinite",
        shimmer: "shimmer 1.6s infinite",
      },
    },
  },
  plugins: [],
};

export default config;
