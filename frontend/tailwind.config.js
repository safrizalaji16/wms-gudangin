import defaultTheme from "tailwindcss/defaultTheme";

export default {
  content: ["./index.html", "./src/**/*.{js,jsx}"],
  theme: {
    extend: {
      fontFamily: { sans: ['"Inter Variable"', ...defaultTheme.fontFamily.sans] },
    },
  },
  plugins: [],
};
