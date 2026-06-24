import type { Metadata } from "next";
import { Fraunces, JetBrains_Mono } from "next/font/google";
import "./globals.css";

// Distinctive pairing: Fraunces is a characterful "old-style" display serif with
// optical sizing — it gives the headings an editorial, almost-printed quality
// that suits a knowledge tool. JetBrains Mono carries the technical/console
// voice for body, labels, and citations.
const display = Fraunces({
  subsets: ["latin"],
  weight: ["400", "500", "600", "700"],
  style: ["normal", "italic"],
  variable: "--font-display",
  display: "swap",
});

const mono = JetBrains_Mono({
  subsets: ["latin"],
  weight: ["400", "500", "700"],
  variable: "--font-mono",
  display: "swap",
});

export const metadata: Metadata = {
  title: "RAG Knowledge Assistant — grounded answers with citations",
  description:
    "Ask questions over your own documents. Every answer is grounded in retrieved passages, cites its sources, and honestly says 'I don't know' when the corpus can't support an answer.",
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en" className={`${display.variable} ${mono.variable}`}>
      <body className="bg-console grain min-h-screen font-mono antialiased">
        {children}
      </body>
    </html>
  );
}
