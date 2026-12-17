import { createSignal, For, Show } from "solid-js";
import { useNavigate, useParams } from "@solidjs/router";
import type { Movement } from "../api";
import { getMovement, updateMovement } from "../api";
import { Loading } from "../components/atoms/Loading";
import { RouterLink } from "../components/atoms/RouterLink";
import { FormField } from "../components/molecules/FormField";

const MOVEMENT_TYPES = ["Credit", "Debit"];

export default function EditMovementPage() {
  const params = useParams<{ id: string; movementId: string }>();
  const navigate = useNavigate();
  const [movement, setMovement] = createSignal<Movement | null>(null);
  const [description, setDescription] = createSignal("");
  const [amount, setAmount] = createSignal("");
  const [type, setType] = createSignal(MOVEMENT_TYPES[0]);
  const [category, setCategory] = createSignal("");
  const [error, setError] = createSignal<string | null>(null);
  const [saving, setSaving] = createSignal(false);

  // the component body runs once on mount: load the movement and pre-fill the form
  void (async () => {
    const { id: accountId, movementId } = params;
    if (!accountId || !movementId) return;
    try {
      const m = await getMovement(accountId, movementId);
      setMovement(m);
      setDescription(m.description);
      setAmount(m.value);
      setType(m.type);
      setCategory(m.category);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  })();

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    const { id: accountId, movementId } = params;
    if (!accountId || !movementId) return;
    setSaving(true);
    try {
      await updateMovement(accountId, movementId, {
        description: description(),
        value: amount(),
        type: type(),
        category: category().trim(),
      });
      navigate(`/accounts/${accountId}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
      setSaving(false);
    }
  }

  return (
    <div class="card">
      <h2 class="text-xl font-semibold mb-4">Edit movement</h2>
      <Show when={error()}>
        <p role="alert" class="text-red-500">
          {error()}
        </p>
      </Show>
      <Show when={movement()} fallback={<Loading label="Loading movement..." />}>
        <form onSubmit={submit}>
          <div class="flex flex-col gap-3">
            <FormField id="movement-description" label="Description">
              <input
                id="movement-description"
                aria-label="description"
                class="input"
                required
                value={description()}
                onInput={(e) => setDescription(e.currentTarget.value)}
              />
            </FormField>
            <div class="flex gap-3">
              <FormField id="movement-amount" label="Amount" class="flex-1">
                <input
                  id="movement-amount"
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
              <FormField id="movement-type" label="Movement type" class="flex-1">
                <select
                  id="movement-type"
                  aria-label="movement type"
                  class="input"
                  value={type()}
                  onChange={(e) => setType(e.currentTarget.value)}
                >
                  <For each={MOVEMENT_TYPES}>
                    {(t) => <option value={t}>{t}</option>}
                  </For>
                </select>
              </FormField>
            </div>
            <FormField id="movement-category" label="Category (optional)">
              <input
                id="movement-category"
                aria-label="category"
                class="input"
                value={category()}
                onInput={(e) => setCategory(e.currentTarget.value)}
              />
            </FormField>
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
