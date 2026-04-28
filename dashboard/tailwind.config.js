/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{js,jsx}"],
  theme: {
    extend: {
      colors: {
        surface: "#09111d",
        panel: "#101b29",
        ink: "#e6edf7",
        accent: "#4fd1c5",
        signal: "#f6c760"
      },
      boxShadow: {
        panel: "0 10px 40px rgba(4, 10, 22, 0.32)"
      }
    }
  },
  plugins: []
};
