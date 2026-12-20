import { createSignal, Show } from "solid-js";
import { useNavigate } from "@solidjs/router";
import { register, setUnauthorizedHandler } from "../api";
import { RouterLink } from "../components/atoms/RouterLink";
import { FormField } from "../components/molecules/FormField";

export default function RegisterPage() {
  const navigate = useNavigate();
  const [email, setEmail] = createSignal("");
  const [password, setPassword] = createSignal("");
  const [error, setError] = createSignal<string | null>(null);
  const [busy, setBusy] = createSignal(false);

  // the register page is public: no 401 redirect handler here
  setUnauthorizedHandler(null);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      await register(email(), password());
      navigate("/login");
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
      setBusy(false);
    }
  }

  return (
    <div class="card">
      <h2 class="text-xl font-semibold mb-4">Register</h2>
      <form onSubmit={submit}>
        <div class="flex flex-col gap-3">
          <FormField id="register-email" label="Email">
            <input
              id="register-email"
              type="email"
              aria-label="email"
              class="input"
              required
              value={email()}
              onInput={(e) => setEmail(e.currentTarget.value)}
            />
          </FormField>
          <FormField id="register-password" label="Password">
            <input
              id="register-password"
              type="password"
              aria-label="password"
              class="input"
              required
              minlength={8}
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
              Register
            </button>
            <RouterLink to="/login" class="link-muted">
              Already have an account? Log in
            </RouterLink>
          </div>
        </div>
      </form>
    </div>
  );
}
