import { createSignal, For, Show } from "solid-js";
import { useNavigate, useParams } from "@solidjs/router";
import type { Account } from "../api";
import { getAccount, updateAccount } from "../api";
import { Loading } from "../components/atoms/Loading";
import { RouterLink } from "../components/atoms/RouterLink";
import { FormField } from "../components/molecules/FormField";

const ACCOUNT_TYPES = ["Bank", "Brokerage", "CreditCard"];
const CURRENCIES = ["USD", "EUR", "GBP"];

export default function EditAccountPage() {
  const params = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [account, setAccount] = createSignal<Account | null>(null);
  const [name, setName] = createSignal("");
  const [type, setType] = createSignal(ACCOUNT_TYPES[0]);
  const [currency, setCurrency] = createSignal(CURRENCIES[0]);
  const [error, setError] = createSignal<string | null>(null);
  const [saving, setSaving] = createSignal(false);

  // the component body runs once on mount: load the account and pre-fill the form
  void (async () => {
    const id = params.id;
    if (!id) return;
    try {
      const a = await getAccount(id);
      setAccount(a);
      setName(a.name);
      setType(a.type);
      setCurrency(a.currency);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  })();

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    const id = params.id;
    if (!id) return;
    setSaving(true);
    try {
      await updateAccount(id, { name: name(), type: type(), currency: currency() });
      navigate(`/accounts/${id}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
      setSaving(false);
    }
  }

  return (
    <div class="card">
      <h2 class="text-xl font-semibold mb-4">Edit account</h2>
      <Show when={error()}>
        <p role="alert" class="text-red-500">
          {error()}
        </p>
      </Show>
      <Show when={account()} fallback={<Loading label="Loading account..." />}>
        <form onSubmit={submit}>
          <div class="flex flex-col gap-3">
            <FormField id="account-name" label="Name">
              <input
                id="account-name"
                aria-label="name"
                class="input"
                required
                value={name()}
                onInput={(e) => setName(e.currentTarget.value)}
              />
            </FormField>
            <div class="flex gap-3">
              <FormField id="account-type" label="Type" class="flex-1">
                <select
                  id="account-type"
                  aria-label="type"
                  class="input"
                  value={type()}
                  onChange={(e) => setType(e.currentTarget.value)}
                >
                  <For each={ACCOUNT_TYPES}>
                    {(t) => <option value={t}>{t}</option>}
                  </For>
                </select>
              </FormField>
              <FormField id="account-currency" label="Currency" class="flex-1">
                <select
                  id="account-currency"
                  aria-label="currency"
                  class="input"
                  value={currency()}
                  onChange={(e) => setCurrency(e.currentTarget.value)}
                >
                  <For each={CURRENCIES}>
                    {(c) => <option value={c}>{c}</option>}
                  </For>
                </select>
              </FormField>
            </div>
            <div class="flex gap-3">
              <button type="submit" class="btn-primary" disabled={saving()}>
                Save
              </button>
              <RouterLink to={`/accounts/${params.id}`} class="link-muted self-center">
                Cancel
              </RouterLink>
            </div>
          </div>
        </form>
      </Show>
    </div>
  );
}
