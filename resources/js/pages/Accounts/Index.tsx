import { useEffect, useState, type ChangeEvent } from 'react';
import { Form, Link } from '@inertiajs/react';

interface Account {
    id: number;
    name: string;
    balance: string;
    currency: string;
}

interface Transaction {
    id: number;
    reference: string;
    account_name: string;
    currency: string;
    operation: string;
    description: string;
    amount: string;
    direction: '+' | '−';
    created_at: string;
}

interface Props {
    accounts: Account[];
    transactions: Transaction[];
    totalAccounts: number;
    totalTransactions: number;
    totalBalance: string;
    email: string;
    status?: string;
}

const panel = 'rounded-2xl border border-slate-200 bg-white shadow-sm shadow-slate-200/60';
const input = 'mt-2 w-full rounded-lg border border-slate-200 bg-slate-50 px-3 py-2.5 text-sm text-slate-900 outline-none placeholder:text-slate-400 focus:border-indigo-500 focus:ring-2 focus:ring-indigo-100';


function newOperationKey() {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') return crypto.randomUUID();
    return `${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

function readOperationKey(storageKey: string) {
    try {
        const stored = window.sessionStorage.getItem(storageKey);
        if (stored) return stored;
        const next = newOperationKey();
        window.sessionStorage.setItem(storageKey, next);
        return next;
    } catch {
        return newOperationKey();
    }
}

function rotateOperationKey(storageKey: string, update: (key: string) => void) {
    const next = newOperationKey();
    try { window.sessionStorage.setItem(storageKey, next); } catch { /* session storage may be unavailable */ }
    update(next);
}

export default function Index({ accounts, transactions, totalAccounts, totalTransactions, totalBalance, email, status }: Props) {
    const [showNewAccount, setShowNewAccount] = useState(false);

    return (
        <div className="min-h-screen bg-slate-50 text-slate-900">
            <header className="border-b border-slate-200 bg-white">
                <div className="mx-auto flex max-w-[1500px] items-center justify-between gap-4 px-5 py-3 sm:px-8">
                    <Link href="/" className="flex items-center gap-3 text-slate-900 no-underline">
                        <span className="grid size-9 place-items-center rounded-xl bg-indigo-600 text-lg text-white" aria-hidden="true">▤</span>
                        <span>
                            <span className="block text-sm font-bold leading-tight">Double-Entry Ledger</span>
                            <span className="block text-[10px] text-slate-500">Your personal ledger</span>
                        </span>
                    </Link>
                    <div className="flex items-center gap-3">
                        <span className="hidden text-xs text-slate-500 sm:inline">{email}</span>
                        <Form action="/logout" method="post">
                            <button type="submit" className="rounded-lg border border-slate-200 px-3 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50">Sign out</button>
                        </Form>
                    </div>
                </div>
            </header>

            <main className="mx-auto max-w-[1500px] px-5 py-6 sm:px-8 sm:py-9">
                {status && <p role="status" className="mb-5 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">{status}</p>}

                <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
                    <div>
                        <p className="text-xs font-semibold uppercase tracking-[0.16em] text-indigo-600">Overview</p>
                        <h1 className="mt-1 text-2xl font-bold tracking-tight text-slate-950 sm:text-3xl">Good to see you</h1>
                        <p className="mt-1 text-sm text-slate-500">Here’s what’s happening with your accounts.</p>
                    </div>
                    <p className="text-xs text-slate-500">Ledger activity at a glance</p>
                </div>

                <section aria-label="Ledger summary" className="grid gap-3 sm:grid-cols-3">
                    <SummaryCard label="Total Accounts" value={String(totalAccounts)} icon="▰" />
                    <SummaryCard label="Total Balance" value={totalBalance} icon="◉" />
                    <SummaryCard label="Transactions" value={String(totalTransactions)} icon="↔" />
                </section>

                <div className="mt-4 grid items-start gap-4 lg:grid-cols-[minmax(0,1.7fr)_minmax(290px,0.8fr)]">
                    <div className="space-y-4">
                        <section className={`${panel} p-4 sm:p-5`}>
                            <div className="flex flex-wrap items-center justify-between gap-3">
                                <h2 className="flex items-center gap-2 text-base font-bold text-slate-900"><span className="text-indigo-600">▰</span> My Accounts</h2>
                                <button type="button" onClick={() => setShowNewAccount((shown) => !shown)} className="rounded-lg bg-indigo-600 px-3 py-2 text-xs font-semibold text-white hover:bg-indigo-500">
                                    {showNewAccount ? 'Close' : '+ New Account'}
                                </button>
                            </div>

                            {showNewAccount && (
                                <Form action="/accounts" method="post" className="mt-4 grid gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 sm:grid-cols-[1fr_140px_auto] sm:items-end">
                                    {({ errors, processing }) => (
                                        <>
                                            <div>
                                                <label htmlFor="new-account-name" className="text-xs font-medium text-slate-600">Account name</label>
                                                <input id="new-account-name" name="name" required maxLength={255} className={input} placeholder="e.g. Savings" />
                                                {errors.name && <p className="mt-1 text-xs text-rose-600">{errors.name}</p>}
                                            </div>
                                            <div>
                                                <label htmlFor="new-account-currency" className="text-xs font-medium text-slate-600">Currency</label>
                                                <input id="new-account-currency" name="currency" defaultValue="USD" required minLength={3} maxLength={3} className={input} />
                                                {errors.currency && <p className="mt-1 text-xs text-rose-600">{errors.currency}</p>}
                                            </div>
                                            <button type="submit" disabled={processing} className="rounded-lg bg-indigo-600 px-4 py-2.5 text-xs font-semibold text-white hover:bg-indigo-500 disabled:opacity-60">Create</button>
                                        </>
                                    )}
                                </Form>
                            )}

                            {accounts.length === 0 ? (
                                <div className="mt-4 rounded-xl border border-dashed border-slate-300 bg-slate-50 px-4 py-8 text-center">
                                    <p className="font-semibold text-slate-800">No accounts yet</p>
                                    <p className="mt-1 text-sm text-slate-500">Create your first account to start using the ledger.</p>
                                </div>
                            ) : (
                                <ul className="mt-4 space-y-2.5">
                                    {accounts.map((account) => (
                                        <li key={account.id} className="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-slate-200 bg-white px-4 py-4 transition hover:border-indigo-200 hover:shadow-sm">
                                            <div className="min-w-0">
                                                <p className="truncate text-sm font-semibold text-slate-800"><span className="mr-2 text-indigo-500">▰</span>{account.name}</p>
                                                <p className="mt-1 text-[10px] text-slate-500">Account {account.id} · {account.currency}</p>
                                            </div>
                                            <p className="text-lg font-bold tabular-nums text-emerald-600">{account.currency} {account.balance}</p>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </section>

                        <section className={`${panel} p-4 sm:p-5`}>
                            <h2 className="flex items-center gap-2 text-base font-bold text-slate-900"><span className="text-indigo-600">◴</span> Transaction History</h2>
                            {transactions.length === 0 ? (
                                <p className="mt-4 rounded-xl bg-slate-50 px-4 py-6 text-center text-sm text-slate-500">Your transactions will appear here.</p>
                            ) : (
                                <ul className="mt-4 space-y-2">
                                    {transactions.map((transaction) => {
                                        const incoming = transaction.direction === '+';
                                        return (
                                            <li key={transaction.id} className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-slate-200 bg-white px-3 py-3 sm:px-4">
                                                <div className="flex min-w-0 items-center gap-3">
                                                    <span className={`grid size-8 shrink-0 place-items-center rounded-full text-sm font-bold ${incoming ? 'bg-emerald-50 text-emerald-600' : 'bg-rose-50 text-rose-600'}`} aria-hidden="true">
                                                        {incoming ? '↓' : '↑'}
                                                    </span>
                                                    <div className="min-w-0">
                                                        <p className="text-xs font-semibold text-slate-800">{transaction.operation} · {transaction.account_name}</p>
                                                        <p className="mt-1 truncate text-[10px] text-slate-500">
                                                            {new Date(transaction.created_at).toLocaleString()} {transaction.description && `· ${transaction.description}`}
                                                        </p>
                                                    </div>
                                                </div>
                                                <div className="text-right">
                                                    <p className={`text-sm font-bold tabular-nums ${incoming ? 'text-emerald-600' : 'text-rose-600'}`}>
                                                        {transaction.direction}{transaction.currency} {transaction.amount}
                                                    </p>
                                                    <p className="mt-1 text-[9px] text-slate-400">{transaction.reference}</p>
                                                </div>
                                            </li>
                                        );
                                    })}
                                </ul>
                            )}
                        </section>
                    </div>

                    <div className="space-y-4">
                        <OperationPanel title="Deposit" subtitle="Add funds to an account" accent="emerald" action="/deposit" button="Deposit Funds" accounts={accounts} />
                        <OperationPanel title="Withdraw" subtitle="Remove funds from an account" accent="rose" action="/withdraw" button="Withdraw Funds" accounts={accounts} />
                        <TransferPanel accounts={accounts} />
                    </div>
                </div>
            </main>
        </div>
    );
}

function SummaryCard({ label, value, icon }: { label: string; value: string; icon: string }) {
    return (
        <div className={`${panel} flex min-h-24 items-center justify-between gap-4 px-4 py-4 sm:px-5`}>
            <div className="min-w-0">
                <p className="text-[11px] font-medium text-slate-500">{label}</p>
                <p className="mt-1 truncate text-xl font-bold tabular-nums text-slate-950">{value}</p>
            </div>
            <span className="grid size-10 place-items-center rounded-xl bg-indigo-50 text-xl font-bold text-indigo-600" aria-hidden="true">{icon}</span>
        </div>
    );
}

function OperationPanel({
    title,
    subtitle,
    accent,
    action,
    button,
    accounts,
}: {
    title: string;
    subtitle: string;
    accent: 'emerald' | 'rose';
    action: string;
    button: string;
    accounts: Account[];
}) {
    const positive = accent === 'emerald';
    const [accountID, setAccountID] = useState('');
    const [amount, setAmount] = useState('');
    const [description, setDescription] = useState('');
    const [idempotencyKey, setIdempotencyKey] = useState('');
    const storageKey = `ledger:operation:${action}`;
    useEffect(() => setIdempotencyKey(readOperationKey(storageKey)), [storageKey]);
    const renewIdempotencyKey = () => rotateOperationKey(storageKey, setIdempotencyKey);
    const selectedAccount = accounts.find((account) => String(account.id) === accountID);

    return (
        <section className={`${panel} overflow-hidden`}>
            <div className={`flex items-center gap-3 border-b border-slate-100 px-4 py-4 ${positive ? 'bg-emerald-50/70' : 'bg-rose-50/70'}`}>
                <span className={`grid size-10 place-items-center rounded-xl bg-white text-lg shadow-sm ${positive ? 'text-emerald-600' : 'text-rose-600'}`} aria-hidden="true">{positive ? '↓' : '↑'}</span>
                <div>
                    <h2 className={`text-sm font-bold ${positive ? 'text-emerald-800' : 'text-rose-800'}`}>{title}</h2>
                    <p className="mt-0.5 text-[11px] text-slate-500">{subtitle}</p>
                </div>
            </div>
            {accounts.length === 0 ? (
                <p className="m-4 rounded-xl bg-slate-50 px-3 py-4 text-xs text-slate-500">Create an account first to use {title.toLowerCase()}.</p>
            ) : (
                <Form action={action} method="post" onSuccess={() => { renewIdempotencyKey(); setAmount(''); setDescription(''); }} onError={() => renewIdempotencyKey()} className="space-y-4 p-4">
                    {({ errors, processing }) => (
                        <>
                            <input type="hidden" name="idempotency_key" value={idempotencyKey} />
                            {errors.idempotency_key && <p className="text-xs text-rose-600">{errors.idempotency_key}</p>}
                            <div>
                                <label className="text-xs font-semibold text-slate-700" htmlFor={`${title.toLowerCase()}-account`}>Account</label>
                                <select
                                    id={`${title.toLowerCase()}-account`}
                                    name="account_id"
                                    required
                                    value={accountID}
                                    onChange={(event: ChangeEvent<HTMLSelectElement>) => setAccountID(event.target.value)}
                                    className={input}
                                >
                                    <option value="" disabled>Select an account</option>
                                    {accounts.map((account) => <option key={account.id} value={account.id}>{account.name} · {account.currency}</option>)}
                                </select>
                                {errors.account_id && <p className="mt-1 text-xs text-rose-600">{errors.account_id}</p>}
                            </div>

                            {selectedAccount && (
                                <div className="flex items-center justify-between rounded-xl border border-slate-100 bg-slate-50 px-3 py-2.5">
                                    <span className="text-xs text-slate-500">{positive ? 'Current balance' : 'Available to withdraw'}</span>
                                    <span className="text-xs font-bold tabular-nums text-slate-800">{selectedAccount.currency} {selectedAccount.balance}</span>
                                </div>
                            )}

                            <div>
                                <label className="text-xs font-semibold text-slate-700" htmlFor={`${title.toLowerCase()}-amount`}>Amount {selectedAccount && `(${selectedAccount.currency})`}</label>
                                <input
                                    id={`${title.toLowerCase()}-amount`}
                                    name="amount"
                                    type="number"
                                    min="0.0001"
                                    step="0.0001"
                                    required
                                    value={amount}
                                    onChange={(event: ChangeEvent<HTMLInputElement>) => setAmount(event.target.value)}
                                    placeholder="0.00"
                                    className={input}
                                />
                                {errors.amount && <p className="mt-1 text-xs text-rose-600">{errors.amount}</p>}
                            </div>

                            <div>
                                <label className="text-xs font-semibold text-slate-700" htmlFor={`${title.toLowerCase()}-description`}>Note <span className="font-normal text-slate-400">(optional)</span></label>
                                <input id={`${title.toLowerCase()}-description`} name="description" maxLength={255} value={description} onChange={(event: ChangeEvent<HTMLInputElement>) => setDescription(event.target.value)} placeholder="What is this for?" className={input} />
                                {errors.description && <p className="mt-1 text-xs text-rose-600">{errors.description}</p>}
                            </div>

                            <button type="submit" disabled={processing || !idempotencyKey} className={`w-full rounded-lg px-3 py-3 text-sm font-bold text-white transition disabled:cursor-wait disabled:opacity-60 ${positive ? 'bg-emerald-600 hover:bg-emerald-500' : 'bg-rose-600 hover:bg-rose-500'}`}>
                                {processing ? 'Recording…' : button}
                            </button>
                        </>
                    )}
                </Form>
            )}
        </section>
    );
}

function TransferPanel({ accounts }: { accounts: Account[] }) {
    const [fromAccountID, setFromAccountID] = useState('');
    const [toAccountID, setToAccountID] = useState('');
    const [amount, setAmount] = useState('');
    const [description, setDescription] = useState('');
    const [idempotencyKey, setIdempotencyKey] = useState('');
    const storageKey = 'ledger:operation:/transfer';
    useEffect(() => setIdempotencyKey(readOperationKey(storageKey)), [storageKey]);
    const renewIdempotencyKey = () => rotateOperationKey(storageKey, setIdempotencyKey);
    const sourceAccount = accounts.find((account) => String(account.id) === fromAccountID);
    const compatibleAccounts = sourceAccount
        ? accounts.filter((account) => account.id !== sourceAccount.id && account.currency === sourceAccount.currency)
        : [];

    return (
        <section className={`${panel} overflow-hidden`}>
            <div className="flex items-center gap-3 border-b border-slate-100 bg-indigo-50/70 px-4 py-4">
                <span className="grid size-10 place-items-center rounded-xl bg-white text-lg text-indigo-600 shadow-sm" aria-hidden="true">↔</span>
                <div>
                    <h2 className="text-sm font-bold text-indigo-800">Transfer</h2>
                    <p className="mt-0.5 text-[11px] text-slate-500">Move money between your accounts.</p>
                </div>
            </div>
            {accounts.length < 2 ? (
                <p className="m-4 rounded-xl bg-slate-50 px-3 py-4 text-xs text-slate-500">Create a second account to make a transfer.</p>
            ) : (
                <Form action="/transfer" method="post" onSuccess={() => { renewIdempotencyKey(); setAmount(''); setDescription(''); setToAccountID(''); }} onError={() => renewIdempotencyKey()} className="space-y-4 p-4">
                    {({ errors, processing }) => (
                        <>
                            <input type="hidden" name="idempotency_key" value={idempotencyKey} />
                            {errors.idempotency_key && <p className="text-xs text-rose-600">{errors.idempotency_key}</p>}
                            <div>
                                <label className="text-xs font-semibold text-slate-700" htmlFor="from-account">From account</label>
                                <select
                                    id="from-account"
                                    name="from_account_id"
                                    required
                                    value={fromAccountID}
                                    onChange={(event: ChangeEvent<HTMLSelectElement>) => {
                                        const nextID = event.target.value;
                                        const nextSource = accounts.find((account) => String(account.id) === nextID);
                                        const currentDestination = accounts.find((account) => String(account.id) === toAccountID);
                                        setFromAccountID(nextID);
                                        if (
                                            !nextSource ||
                                            !currentDestination ||
                                            nextSource.id === currentDestination.id ||
                                            nextSource.currency !== currentDestination.currency
                                        ) {
                                            setToAccountID('');
                                        }
                                    }}
                                    className={input}
                                >
                                    <option value="" disabled>Choose source account</option>
                                    {accounts.map((account) => <option key={account.id} value={account.id}>{account.name} · {account.currency} {account.balance}</option>)}
                                </select>
                                {errors.from_account_id && <p className="mt-1 text-xs text-rose-600">{errors.from_account_id}</p>}
                            </div>

                            {sourceAccount && (
                                <div className="rounded-xl border border-indigo-100 bg-indigo-50/60 px-3 py-2.5">
                                    <p className="text-[11px] text-slate-500">Available in {sourceAccount.name}</p>
                                    <p className="mt-0.5 text-sm font-bold tabular-nums text-slate-800">{sourceAccount.currency} {sourceAccount.balance}</p>
                                </div>
                            )}

                            <div>
                                <label className="text-xs font-semibold text-slate-700" htmlFor="to-account">To account</label>
                                <select
                                    id="to-account"
                                    name="to_account_id"
                                    required
                                    value={toAccountID}
                                    onChange={(event: ChangeEvent<HTMLSelectElement>) => setToAccountID(event.target.value)}
                                    disabled={!sourceAccount || compatibleAccounts.length === 0}
                                    className={input}
                                >
                                    <option value="" disabled>{sourceAccount ? 'Choose destination account' : 'Choose a source account first'}</option>
                                    {compatibleAccounts.map((account) => <option key={account.id} value={account.id}>{account.name} · {account.currency} {account.balance}</option>)}
                                </select>
                                {sourceAccount && compatibleAccounts.length === 0 && <p className="mt-1 text-xs text-amber-700">No other account uses {sourceAccount.currency}. Transfers require matching currencies.</p>}
                                {errors.to_account_id && <p className="mt-1 text-xs text-rose-600">{errors.to_account_id}</p>}
                            </div>

                            <div>
                                <label className="text-xs font-semibold text-slate-700" htmlFor="transfer-amount">Amount {sourceAccount && `(${sourceAccount.currency})`}</label>
                                <input
                                    id="transfer-amount"
                                    name="amount"
                                    type="number"
                                    min="0.0001"
                                    step="0.0001"
                                    required
                                    value={amount}
                                    onChange={(event: ChangeEvent<HTMLInputElement>) => setAmount(event.target.value)}
                                    placeholder="0.00"
                                    className={input}
                                />
                                {errors.amount && <p className="mt-1 text-xs text-rose-600">{errors.amount}</p>}
                            </div>

                            <div>
                                <label className="text-xs font-semibold text-slate-700" htmlFor="transfer-description">Note <span className="font-normal text-slate-400">(optional)</span></label>
                                <input id="transfer-description" name="description" maxLength={255} value={description} onChange={(event: ChangeEvent<HTMLInputElement>) => setDescription(event.target.value)} placeholder="What is this for?" className={input} />
                                {errors.description && <p className="mt-1 text-xs text-rose-600">{errors.description}</p>}
                            </div>

                            <button type="submit" disabled={processing || !idempotencyKey || compatibleAccounts.length === 0} className="w-full rounded-lg bg-indigo-600 px-3 py-3 text-sm font-bold text-white transition hover:bg-indigo-500 disabled:cursor-not-allowed disabled:opacity-50">
                                {processing ? 'Transferring…' : 'Transfer Funds'}
                            </button>
                        </>
                    )}
                </Form>
            )}
        </section>
    );
}
