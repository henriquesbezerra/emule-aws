/** @type {import('tailwindcss').Config} */
export default {
  content: ["./src/**/*.{astro,html,js,jsx,md,mdx,svelte,ts,tsx,vue}"],
  theme: {
    extend: {
      colors: {
        md: {
          primary: "#6750A4",
          "on-primary": "#FFFFFF",
          secondary: "#625B71",
          surface: "#FFFBFE",
          "surface-variant": "#E7E0EC",
          outline: "#79747E",
          error: "#B3261E",
        },
      },
      fontFamily: {
        sans: ["Roboto", "Inter", "system-ui", "sans-serif"],
      },
      borderRadius: {
        mdcard: "12px",
      },
      boxShadow: {
        md1: "0 1px 2px rgba(0,0,0,0.3), 0 1px 3px 1px rgba(0,0,0,0.15)",
        md2: "0 2px 6px 2px rgba(0,0,0,0.15), 0 1px 2px rgba(0,0,0,0.3)",
      },
    },
  },
  plugins: [],
}

