import { createSignal, Show } from "solid-js";
import { useNavigate, useParams } from "@solidjs/router";
import type { Budget } from "../api";
import { getBudget, updateBudget } from "../api";
import { Loading } from "../components/atoms/Loading";
import { RouterLink } from "../components/atoms/RouterLink";
import { FormField } from "../components/molecules/FormField";

const monthValue = (year: number, month: number) => `${year}-${String(month).padStart(2, "0")}`;

export default function EditBudgetPage() {
  const params = useParams<{ id: string; budgetId: string }>();
  const navigate = useNavigate();
  const [budget, setBudget] = createSignal<Budget | null>(null);
  const [category, setCategory] = createSignal("");
  const [month, setMonth] = createSignal("");
  const [amount, setAmount] = createSignal("");
  const [error, setError] = createSignal<string | null>(null);
  const [saving, setSaving] = createSignal(false);

  // the component body runs once on mount: load the budget and pre-fill the form
  void (async () => {
    const { id: accountId, budgetId } = params;
    if (!accountId || !budgetId) return;
    try {
      const b = await getBudget(accountId, budgetId);
      setBudget(b);
      setCategory(b.category);
      setMonth(monthValue(b.year, b.month));
      setAmount(b.amount);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  })();

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    const { id: accountId, budgetId } = params;
    if (!accountId || !budgetId) return;
    setSaving(true);
    try {
      const [year, monthNum] = month().split("-").map(Number);
      await updateBudget(accountId, budgetId, { category: category(), year, month: monthNum, amount: amount() });
      navigate(`/accounts/${accountId}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
      setSaving(false);
    }
  }

  return (
    <div class="card">
      <h2 class="text-xl font-semibold mb-4">Edit budget</h2>
      <Show when={error()}>
        <p role="alert" class="text-red-500">
          {error()}
        </p>
      </Show>
      <Show when={budget()} fallback={<Loading label="Loading budget..." />}>
        <form onSubmit={submit}>
          <div class="flex flex-col gap-3">
            <FormField id="budget-category" label="Category">
              <input
                id="budget-category"
                aria-label="category"
                class="input"
                required
                value={category()}
                onInput={(e) => setCategory(e.currentTarget.value)}
              />
            </FormField>
            <div class="flex gap-3">
              <FormField id="budget-month" label="Month" class="flex-1">
                <input
                  id="budget-month"
                  aria-label="month"
                  class="input"
                  type="month"
                  required
                  value={month()}
                  onInput={(e) => setMonth(e.currentTarget.value)}
                />
              </FormField>
              <FormField id="budget-amount" label="Amount" class="flex-1">
                <input
                  id="budget-amount"
                  aria-label="amount"
                  class="input"
                  type="number"
                  step="0.01"
                  min="0"
                  required
                  value={amount()}
                  onInput={(e) => setAmount(e.currentTarget.value)}
                />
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
