import { createSignal, For, Show } from "solid-js";
import { useNavigate, useParams } from "@solidjs/router";
import type { Account, Investment, InvestmentTransaction } from "../api";
import {
  deleteInvestment,
  deleteInvestmentTransaction,
  getInvestment,
  listAccounts,
  listInvestmentTransactions,
  updateInvestment,
} from "../api";
import { RouterLink } from "../components/atoms/RouterLink";
import { exportInvestmentTransactionsCsv } from "../csv";
import { Badge } from "../components/atoms/Badge";
import { EmptyState } from "../components/atoms/EmptyState";
import { Loading } from "../components/atoms/Loading";
import { ConfirmDialog } from "../components/molecules/ConfirmDialog";
import { ListRow } from "../components/molecules/ListRow";
import { PageHeader } from "../components/molecules/PageHeader";

export default function InvestmentDetailPage() {
  const params = useParams<{ id: string; investmentId: string }>();
  const navigate = useNavigate();
  const [investment, setInvestment] = createSignal<Investment | null>(null);
  const [transactions, setTransactions] = createSignal<InvestmentTransaction[] | null>(null);
  const [error, setError] = createSignal<string | null>(null);
  const [confirmInvestmentOpen, setConfirmInvestmentOpen] = createSignal(false);
  const [deletingInvestment, setDeletingInvestment] = createSignal(false);
  const [deletingTxId, setDeletingTxId] = createSignal<string | null>(null);
  const [confirmTxOpen, setConfirmTxOpen] = createSignal(false);
  const [deletingTx, setDeletingTx] = createSignal(false);
  const [moveOpen, setMoveOpen] = createSignal(false);
  const [accounts, setAccounts] = createSignal<Account[]>([]);
  const [targetAccountId, setTargetAccountId] = createSignal("");
  const [moving, setMoving] = createSignal(false);

  // the component body runs once on mount
  void (async () => {
    const { id: accountId, investmentId } = params;
    if (!accountId || !investmentId) return;
    try {
      const [inv, txs] = await Promise.all([
        getInvestment(accountId, investmentId),
        listInvestmentTransactions(accountId, investmentId),
      ]);
      setInvestment(inv);
      setTransactions(txs);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  })();

  async function openMove() {
    try {
      const list = await listAccounts();
      setAccounts(list.filter((a) => a.id !== params.id));
      setTargetAccountId(list.find((a) => a.id !== params.id)?.id ?? "");
      setMoveOpen(true);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  }

  async function confirmMove() {
    const { id: accountId, investmentId } = params;
    const target = targetAccountId();
    if (!accountId || !investmentId || !target) return;
    setMoving(true);
    try {
      await updateInvestment(accountId, investmentId, { account_id: target });
      navigate(`/accounts/${target}`);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setMoving(false);
      setMoveOpen(false);
    }
  }

  async function reloadTransactions() {
    const { id: accountId, investmentId } = params;
    if (!accountId || !investmentId) return;
    setTransactions(await listInvestmentTransactions(accountId, investmentId));
  }

  async function confirmDeleteInvestment() {
    const { id: accountId, investmentId } = params;
    if (!accountId || !investmentId) return;
    setDeletingInvestment(true);
    try {
      await deleteInvestment(accountId, investmentId);
      navigate(`/accounts/${accountId}`);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setDeletingInvestment(false);
      setConfirmInvestmentOpen(false);
    }
  }

  function askDeleteTransaction(tx: InvestmentTransaction) {
    setDeletingTxId(tx.id);
    setConfirmTxOpen(true);
  }

  async function confirmDeleteTransaction() {
    const { id: accountId, investmentId } = params;
    const txId = deletingTxId();
    if (!accountId || !investmentId || !txId) return;
    setDeletingTx(true);
    try {
      await deleteInvestmentTransaction(accountId, investmentId, txId);
      setConfirmTxOpen(false);
      await reloadTransactions();
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setDeletingTx(false);
      setDeletingTxId(null);
    }
  }

  return (
    <div>
      <PageHeader
        title={investment() ? investment()!.name : "Investment"}
        action={{
          to: `/accounts/${params.id}/investments/${params.investmentId}/transactions/new`,
          label: "Add transaction",
        }}
      />
      <Show when={investment()}>
        <div class="flex gap-2 items-center mb-4">
          <Badge>{investment()!.type}</Badge>
          <Badge tone="purple">{investment()!.currency}</Badge>
          <span class="font-medium">Current value: {investment()!.current_value}</span>
          <span
            class={`font-medium ${Number(investment()!.profit_loss) >= 0 ? "text-green-600" : "text-red-600"}`}
          >
            P&amp;L: {investment()!.profit_loss}
          </span>
          <RouterLink
            to={`/accounts/${params.id}/investments/${params.investmentId}/edit`}
            class="btn-secondary ml-auto"
            ariaLabel="Edit investment"
          >
            Edit
          </RouterLink>
          <button type="button" class="btn-secondary" onClick={openMove}>
            Move to account
          </button>
          <button type="button" class="btn-danger" onClick={() => setConfirmInvestmentOpen(true)}>
            Delete investment
          </button>
        </div>
      </Show>
      <ConfirmDialog
        open={confirmInvestmentOpen()}
        title="Delete investment"
        message={`Delete ${investment()?.name ?? "this investment"} and its transactions? This cannot be undone.`}
        confirmLabel="Confirm"
        busy={deletingInvestment()}
        onConfirm={confirmDeleteInvestment}
        onCancel={() => setConfirmInvestmentOpen(false)}
      />
      <Show when={error()}>
        <p role="alert" class="text-red-500">
          {error()}
        </p>
      </Show>
      <div class="flex flex-col gap-2">
        <div class="flex justify-between items-center">
          <h3 class="text-lg font-semibold">Transactions</h3>
          <button
            type="button"
            class="btn-secondary"
            onClick={() =>
              void exportInvestmentTransactionsCsv(
                params.id,
                params.investmentId,
                investment()?.name ?? "investment",
              )
            }
          >
            Export CSV
          </button>
        </div>
        <Show when={transactions()} fallback={<Loading label="Loading transactions..." />}>
          {(list) => (
            <Show when={list().length > 0} fallback={<EmptyState>No transactions yet</EmptyState>}>
              <ul class="flex flex-col gap-2">
                <For each={list()}>
                  {(tx) => (
                    <ListRow
                      left={<span class="font-medium">{tx.description || tx.type}</span>}
                      right={
                        <>
                          <Badge tone={tx.type === "Buy" || tx.type === "Deposit" ? "green" : "red"}>{tx.type}</Badge>
                          <span>
                            {tx.type === "Deposit" || tx.type === "Buy" ? "+" : tx.type === "Withdraw" || tx.type === "Sell" ? "-" : ""}
                            {tx.type === "Deposit" || tx.type === "Withdraw" ? tx.amount : `${tx.quantity} @ ${tx.price}`}
                          </span>
                          <RouterLink
                            to={`/accounts/${params.id}/investments/${params.investmentId}/transactions/${tx.id}/edit`}
                            class="link text-sm"
                            ariaLabel={`Edit transaction ${tx.description || tx.type}`}
                          >
                            Edit
                          </RouterLink>
                          <button
                            type="button"
                            class="link text-sm"
                            aria-label={`Delete transaction ${tx.description || tx.type}`}
                            onClick={() => askDeleteTransaction(tx)}
                          >
                            Delete
                          </button>
                        </>
                      }
                    />
                  )}
                </For>
              </ul>
            </Show>
          )}
        </Show>
        <RouterLink to={`/accounts/${params.id}`} class="link-muted self-start">
          Back to account
        </RouterLink>
      </div>
      <Show when={moveOpen()}>
        <div class="fixed inset-0 bg-black/50 flex items-center justify-center p-4" role="presentation">
          <div class="card bg-white dark:bg-gray-800 max-w-md w-full" role="dialog" aria-modal="true" aria-label="Move investment">
            <h3 class="text-lg font-semibold mb-2">Move investment</h3>
            <p class="text-sm text-gray-600 dark:text-gray-300 mb-4">
              Move {investment()?.name ?? "this investment"} (and its transactions) to another account.
            </p>
            <label class="block text-sm font-medium mb-1" for="move-target">
              Target account
            </label>
            <select
              id="move-target"
              aria-label="target account"
              class="input mb-4"
              value={targetAccountId()}
              onChange={(e) => setTargetAccountId(e.currentTarget.value)}
            >
              <For each={accounts()}>
                {(a) => <option value={a.id}>{a.name}</option>}
              </For>
            </select>
            <div class="flex gap-3 justify-end">
              <button type="button" class="btn-primary" disabled={moving() || !targetAccountId()} onClick={confirmMove}>
                Confirm
              </button>
              <button type="button" class="link-muted self-center" disabled={moving()} onClick={() => setMoveOpen(false)}>
                Cancel
              </button>
            </div>
          </div>
        </div>
      </Show>
      <ConfirmDialog
        open={confirmTxOpen()}
        title="Delete transaction"
        message="Delete this transaction? This cannot be undone."
        confirmLabel="Confirm"
        busy={deletingTx()}
        onConfirm={confirmDeleteTransaction}
        onCancel={() => setConfirmTxOpen(false)}
      />
    </div>
  );
}
