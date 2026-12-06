import { createSignal, For, Show } from "solid-js";
import { useNavigate, useParams } from "@solidjs/router";
import type { Investment } from "../api";
import { getInvestment, updateInvestment } from "../api";
import { Loading } from "../components/atoms/Loading";
import { RouterLink } from "../components/atoms/RouterLink";
import { FormField } from "../components/molecules/FormField";

const INVESTMENT_TYPES = ["ETF", "Savings", "TermDeposit"];
const CURRENCIES = ["USD", "EUR", "GBP"];

export default function EditInvestmentPage() {
  const params = useParams<{ id: string; investmentId: string }>();
  const navigate = useNavigate();
  const [investment, setInvestment] = createSignal<Investment | null>(null);
  const [name, setName] = createSignal("");
  const [type, setType] = createSignal(INVESTMENT_TYPES[0]);
  const [currency, setCurrency] = createSignal(CURRENCIES[0]);
  const [error, setError] = createSignal<string | null>(null);
  const [saving, setSaving] = createSignal(false);

  // the component body runs once on mount: load the investment and pre-fill the form
  void (async () => {
    const { id: accountId, investmentId } = params;
    if (!accountId || !investmentId) return;
    try {
      const inv = await getInvestment(accountId, investmentId);
      setInvestment(inv);
      setName(inv.name);
      setType(inv.type);
      setCurrency(inv.currency);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  })();

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    const { id: accountId, investmentId } = params;
    if (!accountId || !investmentId) return;
    setSaving(true);
    try {
      await updateInvestment(accountId, investmentId, { name: name(), type: type(), currency: currency() });
      navigate(`/accounts/${accountId}/investments/${investmentId}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
      setSaving(false);
    }
  }

  return (
    <div class="card">
      <h2 class="text-xl font-semibold mb-4">Edit investment</h2>
      <Show when={error()}>
        <p role="alert" class="text-red-500">
          {error()}
        </p>
      </Show>
      <Show when={investment()} fallback={<Loading label="Loading investment..." />}>
        <form onSubmit={submit}>
          <div class="flex flex-col gap-3">
            <FormField id="investment-name" label="Name">
              <input
                id="investment-name"
                aria-label="name"
                class="input"
                required
                value={name()}
                onInput={(e) => setName(e.currentTarget.value)}
              />
            </FormField>
            <div class="flex gap-3">
              <FormField id="investment-type" label="Type" class="flex-1">
                <select
                  id="investment-type"
                  aria-label="type"
                  class="input"
                  value={type()}
                  onChange={(e) => setType(e.currentTarget.value)}
                >
                  <For each={INVESTMENT_TYPES}>
                    {(t) => <option value={t}>{t}</option>}
                  </For>
                </select>
              </FormField>
              <FormField id="investment-currency" label="Currency" class="flex-1">
                <select
                  id="investment-currency"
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
              <RouterLink
                to={`/accounts/${params.id}/investments/${params.investmentId}`}
                class="link-muted self-center"
              >
                Cancel
              </RouterLink>
            </div>
          </div>
        </form>
      </Show>
    </div>
  );
}
