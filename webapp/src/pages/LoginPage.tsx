import { createSignal, Show } from "solid-js";
import { useNavigate } from "@solidjs/router";
import { login, setUnauthorizedHandler } from "../api";
import { RouterLink } from "../components/atoms/RouterLink";
import { FormField } from "../components/molecules/FormField";

export default function LoginPage() {
  const navigate = useNavigate();
  const [email, setEmail] = createSignal("");
  const [password, setPassword] = createSignal("");
  const [error, setError] = createSignal<string | null>(null);
  const [busy, setBusy] = createSignal(false);

  // the login page is public: no 401 redirect handler here
  setUnauthorizedHandler(null);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      await login(email(), password());
      navigate("/");
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
      setBusy(false);
    }
  }

  return (
    <div class="card">
      <h2 class="text-xl font-semibold mb-4">Log in</h2>
      <form onSubmit={submit}>
        <div class="flex flex-col gap-3">
          <FormField id="login-email" label="Email">
            <input
              id="login-email"
              type="email"
              aria-label="email"
              class="input"
              required
              value={email()}
              onInput={(e) => setEmail(e.currentTarget.value)}
            />
          </FormField>
          <FormField id="login-password" label="Password">
            <input
              id="login-password"
              type="password"
              aria-label="password"
              class="input"
              required
              value={password()}
              onInput={(e) => setPassword(e.currentTarget.value)}
            />
          </FormField>
          <Show when={error()}>
            <p role="alert" class="text-red-500">
              {error()}
            </p>
          </Show>
          <div class="flex gap-3 items-center">
            <button type="submit" class="btn-primary" disabled={busy()}>
              Log in
            </button>
            <RouterLink to="/register" class="link-muted">
              Need an account? Register
            </RouterLink>
          </div>
        </div>
      </form>
    </div>
  );
}
