import { createSignal } from "solid-js";
import { isDark, toggleTheme } from "../../theme";
import { RouterLink } from "../atoms/RouterLink";

export function NavBar() {
  const [dark, setDark] = createSignal(isDark());

  function onToggle() {
    setDark(toggleTheme());
  }

  return (
    <header class="bg-brand-500 text-white">
      <div class="max-w mx-auto px-4 py-3 flex items-center justify-between">
        <RouterLink to="/" class="text-lg font-semibold text-white hover:underline">
          Personal Finance Tracker
        </RouterLink>
        <button type="button" aria-label="Toggle dark mode" class="text-white hover:underline text-sm" onClick={onToggle}>
          {dark() ? "Light mode" : "Dark mode"}
        </button>
      </div>
    </header>
  );
}
