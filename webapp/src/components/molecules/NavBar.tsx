import { createSignal, Show } from "solid-js";
import { isDark, toggleTheme } from "../../theme";
import { isAuthenticated, logout } from "../../api";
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
        <div class="flex items-center gap-4">
          <Show when={isAuthenticated()}>
            <RouterLink to="/login" onClick={logout} class="text-white hover:underline text-sm">
              Log out
            </RouterLink>
          </Show>
          <button type="button" aria-label="Toggle dark mode" class="text-white hover:underline text-sm" onClick={onToggle}>
            {dark() ? "Light mode" : "Dark mode"}
          </button>
        </div>
      </div>
    </header>
  );
}
