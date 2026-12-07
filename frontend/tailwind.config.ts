import type { Config } from "tailwindcss";

export default {
  content: ["./index.html", "./src/**/*.{vue,ts}"],
  theme: {
    extend: {
      colors: {
        canvas: "#e9efec",
        ink: "#17211e",
        muted: "#66706c",
        line: "#dde4e0",
        surface: "#fbfcfa",
        sidebar: "#f6f8f6",
        accent: "#2a9d70",
        accentDark: "#1e7c59",
      },
      fontFamily: {
        sans: ["Inter", "Noto Sans SC", "ui-sans-serif", "system-ui"],
      },
      boxShadow: {
        window: "0 22px 58px -20px rgba(0, 0, 0, 0.18)",
      },
    },
  },
  plugins: [],
} satisfies Config;
