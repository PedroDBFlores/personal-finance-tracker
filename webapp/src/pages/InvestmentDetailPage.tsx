import { createSignal, For, Show } from "solid-js";
import { useNavigate, useParams } from "@solidjs/router";
import type { Investment, InvestmentTransaction } from "../api";
import { deleteInvestment, deleteInvestmentTransaction, getInvestment, listInvestmentTransactions } from "../api";
import { RouterLink } from "../components/atoms/RouterLink";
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
        <h3 class="text-lg font-semibold">Transactions</h3>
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
