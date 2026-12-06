// Class-based dark mode: the `dark` class on <html> drives Tailwind's dark:
// utilities (see @custom-variant in index.css). The choice is persisted in
// localStorage and defaults to the OS preference.

function setDark(dark: boolean): void {
  document.documentElement.classList.toggle("dark", dark);
  localStorage.setItem("theme", dark ? "dark" : "light");
}

export function initTheme(): void {
  const saved = localStorage.getItem("theme");
  const dark = saved ? saved === "dark" : window.matchMedia("(prefers-color-scheme: dark)").matches;
  setDark(dark);
}

export function toggleTheme(): boolean {
  const dark = !document.documentElement.classList.contains("dark");
  setDark(dark);
  return dark;
}

export function isDark(): boolean {
  return document.documentElement.classList.contains("dark");
}
