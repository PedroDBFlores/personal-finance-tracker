import { createSignal } from "solid-js";

const API_URL = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

// --- auth token ---

const TOKEN_KEY = "token";

// currentToken is a plain variable so getToken() is always synchronous and
// up to date (Solid 2.0 flushes signal writes on a microtask, which would make
// reads right after setToken/clearToken stale). tokenSignal exists only so
// components (e.g. the NavBar logout link) react to login/logout.
let currentToken: string | null = localStorage.getItem(TOKEN_KEY);
const [tokenSignal, setTokenSignal] = createSignal<string | null>(currentToken);

export function getToken(): string | null {
  return currentToken;
}

// Reactive read for components; tracks the token signal.
export function isAuthenticated(): boolean {
  return tokenSignal() !== null;
}

export function setToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token);
  currentToken = token;
  setTokenSignal(token);
}

export function clearToken(): void {
  localStorage.removeItem(TOKEN_KEY);
  currentToken = null;
  setTokenSignal(null);
}

// Called when a data request comes back 401 (e.g. an expired token): the token
// is cleared and this handler runs, so the app can send the user to /login.
// Set by the route guard; null on the public auth pages.
let onUnauthorized: (() => void) | null = null;

export function setUnauthorizedHandler(handler: (() => void) | null): void {
  onUnauthorized = handler;
}

export interface LoginResponse {
  token: string;
}

export interface RegisterResponse {
  id: string;
  email: string;
}

export async function login(email: string, password: string): Promise<void> {
  const res = await request<LoginResponse>("/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
  setToken(res.token);
}

export function register(email: string, password: string): Promise<RegisterResponse> {
  return request<RegisterResponse>("/auth/register", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

export function logout(): void {
  clearToken();
}

export interface Account {
  id: string;
  name: string;
  type: string;
  currency: string;
  created_at: string;
}

export interface CreateAccountInput {
  name: string;
  type: string;
  currency: string;
}

export type UpdateAccountInput = Partial<CreateAccountInput>;

export interface Movement {
  id: string;
  account_id: string;
  description: string;
  value: string; // decimal string, e.g. "25.99"
  type: string;
  date: string;
  category: string; // empty when uncategorized
}

export interface CreateMovementInput {
  description: string;
  value: string;
  type: string;
  category?: string;
}

export type UpdateMovementInput = Partial<CreateMovementInput>;

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers: Record<string, string> = { "Content-Type": "application/json" };
  const token = getToken();
  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }
  const res = await fetch(`${API_URL}${path}`, {
    ...init,
    headers: { ...headers, ...(init?.headers as Record<string, string> | undefined) },
  });
  if (res.status === 401 && !path.startsWith("/auth/")) {
    // expired/invalid token on a data request: drop it and surface the login prompt
    clearToken();
    onUnauthorized?.();
  }
  if (!res.ok) {
    let message = `request failed with status ${res.status}`;
    try {
      const body = await res.json();
      if (body?.error) message = body.error;
    } catch {
      // keep default message
    }
    throw new ApiError(res.status, message);
  }
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

export function listAccounts(): Promise<Account[]> {
  return request<Account[]>("/accounts");
}

export function getAccount(id: string): Promise<Account> {
  return request<Account>(`/accounts/${id}`);
}

export interface AccountBalance {
  account_id: string;
  currency: string;
  movements_balance: string; // decimal string, e.g. "974.01"
  investments_balance: string; // decimal string, e.g. "1000.00"
  total_balance: string; // decimal string, e.g. "1974.01"
}

export function getAccountBalance(accountId: string): Promise<AccountBalance> {
  return request<AccountBalance>(`/accounts/${accountId}/balance`);
}

export function createAccount(input: CreateAccountInput): Promise<Account> {
  return request<Account>("/accounts", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function updateAccount(id: string, input: UpdateAccountInput): Promise<void> {
  return request<void>(`/accounts/${id}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

export function deleteAccount(id: string): Promise<void> {
  return request<void>(`/accounts/${id}`, { method: "DELETE" });
}

export function listMovements(accountId: string): Promise<Movement[]> {
  return request<Movement[]>(`/accounts/${accountId}/movements`);
}

export function getMovement(accountId: string, id: string): Promise<Movement> {
  return request<Movement>(`/accounts/${accountId}/movements/${id}`);
}

export function updateMovement(accountId: string, id: string, input: UpdateMovementInput): Promise<void> {
  return request<void>(`/accounts/${accountId}/movements/${id}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

export function deleteMovement(accountId: string, id: string): Promise<void> {
  return request<void>(`/accounts/${accountId}/movements/${id}`, { method: "DELETE" });
}

export function createMovement(accountId: string, input: CreateMovementInput): Promise<Movement> {
  return request<Movement>(`/accounts/${accountId}/movements`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export interface MovementMonth {
  year: number;
  month: number; // 1-based
}

export function listMovementMonths(accountId: string): Promise<MovementMonth[]> {
  return request<MovementMonth[]>(`/accounts/${accountId}/movements/months`);
}

export function listMovementsByMonth(accountId: string, year: number, month: number): Promise<Movement[]> {
  return request<Movement[]>(`/accounts/${accountId}/movements/by-month/${year}/${month}`);
}

export interface Investment {
  id: string;
  account_id: string;
  name: string;
  type: string;
  current_value: string; // decimal string, e.g. "760.00"
  profit_loss: string; // decimal string, e.g. "200.00" or "-50.00"
  currency: string;
  purchase_date: string;
  maturity_date?: string | null;
}

export interface CreateInvestmentInput {
  name: string;
  type: string;
  currency: string;
}

export type UpdateInvestmentInput = Partial<CreateInvestmentInput> & { account_id?: string };

export interface InvestmentTransaction {
  id: string;
  investment_id: string;
  type: string;
  amount: string; // decimal string, e.g. "500.00"
  quantity: string; // decimal string, e.g. "10"
  price: string; // decimal string, e.g. "100.00"
  date: string;
  description: string;
}

export interface CreateInvestmentTransactionInput {
  type: string;
  amount: string;
  quantity: string;
  price: string;
  description: string;
}

export type UpdateInvestmentTransactionInput = Partial<CreateInvestmentTransactionInput>;

export function listInvestments(accountId: string): Promise<Investment[]> {
  return request<Investment[]>(`/accounts/${accountId}/investments`);
}

export function getInvestment(accountId: string, id: string): Promise<Investment> {
  return request<Investment>(`/accounts/${accountId}/investments/${id}`);
}

export function createInvestment(accountId: string, input: CreateInvestmentInput): Promise<Investment> {
  return request<Investment>(`/accounts/${accountId}/investments`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function updateInvestment(accountId: string, id: string, input: UpdateInvestmentInput): Promise<void> {
  return request<void>(`/accounts/${accountId}/investments/${id}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

export function deleteInvestment(accountId: string, id: string): Promise<void> {
  return request<void>(`/accounts/${accountId}/investments/${id}`, { method: "DELETE" });
}

export function listInvestmentTransactions(accountId: string, investmentId: string): Promise<InvestmentTransaction[]> {
  return request<InvestmentTransaction[]>(`/accounts/${accountId}/investments/${investmentId}/transactions`);
}

export function createInvestmentTransaction(
  accountId: string,
  investmentId: string,
  input: CreateInvestmentTransactionInput,
): Promise<InvestmentTransaction> {
  return request<InvestmentTransaction>(`/accounts/${accountId}/investments/${investmentId}/transactions`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function getInvestmentTransaction(
  accountId: string,
  investmentId: string,
  id: string,
): Promise<InvestmentTransaction> {
  return request<InvestmentTransaction>(`/accounts/${accountId}/investments/${investmentId}/transactions/${id}`);
}

export function updateInvestmentTransaction(
  accountId: string,
  investmentId: string,
  id: string,
  input: UpdateInvestmentTransactionInput,
): Promise<void> {
  return request<void>(`/accounts/${accountId}/investments/${investmentId}/transactions/${id}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

export function deleteInvestmentTransaction(accountId: string, investmentId: string, id: string): Promise<void> {
  return request<void>(`/accounts/${accountId}/investments/${investmentId}/transactions/${id}`, { method: "DELETE" });
}

export interface Budget {
  id: string;
  account_id: string;
  category: string;
  year: number;
  month: number; // 1-based
  amount: string; // decimal string, e.g. "400.00"
}

export interface CreateBudgetInput {
  category: string;
  year: number;
  month: number;
  amount: string;
}

export type UpdateBudgetInput = Partial<CreateBudgetInput>;

export function listBudgets(accountId: string): Promise<Budget[]> {
  return request<Budget[]>(`/accounts/${accountId}/budgets`);
}

export function getBudget(accountId: string, id: string): Promise<Budget> {
  return request<Budget>(`/accounts/${accountId}/budgets/${id}`);
}

export function createBudget(accountId: string, input: CreateBudgetInput): Promise<Budget> {
  return request<Budget>(`/accounts/${accountId}/budgets`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function updateBudget(accountId: string, id: string, input: UpdateBudgetInput): Promise<void> {
  return request<void>(`/accounts/${accountId}/budgets/${id}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

export function deleteBudget(accountId: string, id: string): Promise<void> {
  return request<void>(`/accounts/${accountId}/budgets/${id}`, { method: "DELETE" });
}
