import { createSignal, Show } from "solid-js";
import { useNavigate, useParams } from "@solidjs/router";
import { createBudget } from "../api";
import { RouterLink } from "../components/atoms/RouterLink";
import { FormField } from "../components/molecules/FormField";

export default function NewBudgetPage() {
  const params = useParams<{ id: string }>();
  const navigate = useNavigate();
  const now = new Date();
  const [category, setCategory] = createSignal("");
  const [month, setMonth] = createSignal(`${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}`);
  const [amount, setAmount] = createSignal("");
  const [error, setError] = createSignal<string | null>(null);
  const [saving, setSaving] = createSignal(false);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    const id = params.id;
    if (!id) return;
    setSaving(true);
    try {
      const [year, monthNum] = month().split("-").map(Number);
      await createBudget(id, { category: category(), year, month: monthNum, amount: amount() });
      navigate(`/accounts/${id}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
      setSaving(false);
    }
  }

  return (
    <div class="card">
      <h2 class="text-xl font-semibold mb-4">New budget</h2>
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
          <Show when={error()}>
            <p role="alert" class="text-red-500">
              {error()}
            </p>
          </Show>
          <div class="flex gap-3">
            <button type="submit" class="btn-primary" disabled={saving()}>
              Add budget
            </button>
            <RouterLink to={`/accounts/${params.id}`} class="link-muted self-center">
              Cancel
            </RouterLink>
          </div>
        </div>
      </form>
    </div>
  );
}
