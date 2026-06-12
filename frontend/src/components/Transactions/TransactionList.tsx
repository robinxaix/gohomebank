import { useState, useEffect } from 'react';
import {
  IconPlus,
  IconEdit,
  IconTrash,
  IconArrowLeftRight,
  IconCheck,
  IconCircleCheck,
  IconCircleX,
  IconSearch,
  IconFilter,
  IconChevronDown,
} from '@tabler/icons-react';
import { useBook } from '../../lib/book';

interface Transaction {
  index: number;
  date: number;
  amount: string;
  accountID: number;
  dstAccountID: number;
  paymode: number;
  status: number;
  flags: number;
  payeeID: number;
  categoryID: number;
  memo: string;
  number: string;
  tags: string;
  hasSplits: boolean;
  splitCount: number;
}

interface Account {
  id: number;
  name: string;
}

interface Category {
  id: number;
  name: string;
}

interface Payee {
  id: number;
  name: string;
}

interface Split {
  index: number;
  categoryID: number;
  amount: string;
  memo: string;
  position: number;
}

function TransactionList() {
  const { isLoaded, markDirty, reloadSummary } = useBook();
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [payees, setPayees] = useState<Payee[]>([]);
  const [selectedAccount, setSelectedAccount] = useState<number>(0);
  const [searchQuery, setSearchQuery] = useState('');
  const [loading, setLoading] = useState(true);
  const [showDialog, setShowDialog] = useState(false);
  const [editingTransaction, setEditingTransaction] = useState<Transaction | null>(null);
  const [selectedTransactionIndex, setSelectedTransactionIndex] = useState<number | null>(null);
  const [splits, setSplits] = useState<Split[]>([]);

  const [formData, setFormData] = useState({
    date: '',
    amount: '',
    accountID: 0,
    dstAccountID: 0,
    paymode: 0,
    status: 0,
    flags: 0,
    payeeID: 0,
    categoryID: 0,
    memo: '',
    number: '',
    tags: '',
  });

  const statusNames: Record<number, string> = {
    0: 'None',
    1: 'Cleared',
    2: 'Reconciled',
    3: 'Void',
  };

  const paymodeNames: Record<number, string> = {
    0: 'None',
    1: 'Cash',
    2: 'Check',
    3: 'Card',
    4: 'Transfer',
    5: 'Debit',
    6: 'Standing Order',
    7: 'Direct Debit',
    8: 'Salary',
    9: 'Interest',
    10: 'Fee',
  };

  useEffect(() => {
    if (!isLoaded) {
      setTransactions([]);
      setAccounts([]);
      setCategories([]);
      setPayees([]);
      setLoading(false);
      return;
    }

    const fetchData = async () => {
      setLoading(true);
      try {
        const [txnResult, accResult, catResult, payResult] = await Promise.all([
          (window as any)['go']['app']['TransactionService'].GetTransactions(),
          (window as any)['go']['app']['AccountService'].GetAccounts(),
          (window as any)['go']['app']['CategoryService'].GetCategories(),
          (window as any)['go']['app']['PayeeService'].GetPayees(),
        ]);

        setTransactions(txnResult as Transaction[]);
        setAccounts([{ id: 0, name: 'All Accounts' }, ...(accResult as Account[])]);
        setCategories([{ id: 0, name: 'Uncategorized' }, ...(catResult as Category[])]);
        setPayees([{ id: 0, name: 'No Payee' }, ...(payResult as Payee[])]);
      } catch (error) {
        console.error('Failed to fetch transactions:', error);
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, [isLoaded]);

  useEffect(() => {
    if (selectedTransactionIndex !== null && editingTransaction) {
      const fetchSplits = async () => {
        try {
          const result = await (window as any)['go']['app']['TransactionService'].GetSplits(selectedTransactionIndex);
          setSplits(result as Split[]);
        } catch (error) {
          console.error('Failed to fetch splits:', error);
        }
      };
      fetchSplits();
    }
  }, [selectedTransactionIndex, editingTransaction]);

  const filteredTransactions = transactions.filter((txn) => {
    const matchesAccount = selectedAccount === 0 || txn.accountID === selectedAccount || txn.dstAccountID === selectedAccount;
    const matchesSearch = searchQuery === '' || 
      txn.memo.toLowerCase().includes(searchQuery.toLowerCase()) ||
      txn.number.toLowerCase().includes(searchQuery.toLowerCase()) ||
      txn.tags.toLowerCase().includes(searchQuery.toLowerCase());
    return matchesAccount && matchesSearch;
  });

  const formatDate = (dateInt: number) => {
    const dateStr = dateInt.toString().padStart(8, '0');
    return `${dateStr.substring(4, 6)}/${dateStr.substring(6, 8)}/${dateStr.substring(0, 4)}`;
  };

  const getStatusIcon = (status: number) => {
    switch (status) {
      case 1:
        return <IconCheck className="w-4 h-4" style={{ color: '#06b6d4' }} />;
      case 2:
        return <IconCircleCheck className="w-4 h-4" style={{ color: '#22c55e' }} />;
      case 3:
        return <IconCircleX className="w-4 h-4" style={{ color: '#ef4444' }} />;
      default:
        return null;
    }
  };

  const getAccountName = (id: number) => {
    return accounts.find((acc) => acc.id === id)?.name || 'Unknown';
  };

  const getCategoryName = (id: number) => {
    return categories.find((cat) => cat.id === id)?.name || 'Uncategorized';
  };

  const getPayeeName = (id: number) => {
    return payees.find((pay) => pay.id === id)?.name || 'No Payee';
  };

  const handleAddTransaction = () => {
    const today = new Date();
    const dateStr = `${today.getFullYear()}${String(today.getMonth() + 1).padStart(2, '0')}${String(today.getDate()).padStart(2, '0')}`;
    
    setEditingTransaction(null);
    setSelectedTransactionIndex(null);
    setSplits([]);
    setFormData({
      date: dateStr,
      amount: '',
      accountID: 0,
      dstAccountID: 0,
      paymode: 0,
      status: 0,
      flags: 0,
      payeeID: 0,
      categoryID: 0,
      memo: '',
      number: '',
      tags: '',
    });
    setShowDialog(true);
  };

  const handleEditTransaction = (transaction: Transaction) => {
    setEditingTransaction(transaction);
    setSelectedTransactionIndex(transaction.index);
    setFormData({
      date: transaction.date.toString().padStart(8, '0'),
      amount: transaction.amount,
      accountID: transaction.accountID,
      dstAccountID: transaction.dstAccountID,
      paymode: transaction.paymode,
      status: transaction.status,
      flags: transaction.flags,
      payeeID: transaction.payeeID,
      categoryID: transaction.categoryID,
      memo: transaction.memo,
      number: transaction.number,
      tags: transaction.tags,
    });
    setShowDialog(true);
  };

  const handleDeleteTransaction = async (index: number) => {
    if (!window.confirm('Are you sure you want to delete this transaction?')) return;
    
    try {
      await (window as any)['go']['app']['TransactionService'].DeleteTransaction(index);
      markDirty();
      await reloadSummary();
      
      const txnResult = await (window as any)['go']['app']['TransactionService'].GetTransactions();
      setTransactions(txnResult as Transaction[]);
    } catch (error) {
      console.error('Failed to delete transaction:', error);
    }
  };

  const handleToggleStatus = async (index: number) => {
    try {
      await (window as any)['go']['app']['TransactionService'].ToggleStatus(index);
      markDirty();
      
      const txnResult = await (window as any)['go']['app']['TransactionService'].GetTransactions();
      setTransactions(txnResult as Transaction[]);
    } catch (error) {
      console.error('Failed to toggle status:', error);
    }
  };

  const handleSaveTransaction = async () => {
    try {
      const data = {
        date: parseInt(formData.date),
        amount: formData.amount,
        accountID: formData.accountID,
        dstAccountID: formData.dstAccountID,
        paymode: formData.paymode,
        status: formData.status,
        flags: formData.flags,
        payeeID: formData.payeeID,
        categoryID: formData.categoryID,
        memo: formData.memo,
        number: formData.number,
        tags: formData.tags,
      };

      if (editingTransaction) {
        await (window as any)['go']['app']['TransactionService'].UpdateTransaction(editingTransaction.index, data);
      } else {
        await (window as any)['go']['app']['TransactionService'].AddTransaction(data);
      }
      
      markDirty();
      await reloadSummary();
      
      const txnResult = await (window as any)['go']['app']['TransactionService'].GetTransactions();
      setTransactions(txnResult as Transaction[]);
      setShowDialog(false);
    } catch (error) {
      console.error('Failed to save transaction:', error);
    }
  };

  const handleAddTransfer = async () => {
    if (!window.confirm('Are you sure you want to create this transfer?')) return;
    
    try {
      await (window as any)['go']['app']['TransactionService'].AddTransfer({
        srcAccountID: formData.accountID,
        dstAccountID: formData.dstAccountID,
        amount: formData.amount,
        date: parseInt(formData.date),
        payeeID: formData.payeeID,
        memo: formData.memo,
        number: formData.number,
        tags: formData.tags,
      });
      
      markDirty();
      await reloadSummary();
      
      const txnResult = await (window as any)['go']['app']['TransactionService'].GetTransactions();
      setTransactions(txnResult as Transaction[]);
      setShowDialog(false);
    } catch (error) {
      console.error('Failed to create transfer:', error);
    }
  };

  const addSplit = () => {
    setSplits([...splits, { index: splits.length, categoryID: 0, amount: '', memo: '', position: splits.length }]);
  };

  const updateSplit = (index: number, field: string, value: string | number) => {
    const updatedSplits = [...splits];
    if (field === 'categoryID') {
      updatedSplits[index] = { ...updatedSplits[index], categoryID: Number(value) };
    } else if (field === 'amount') {
      updatedSplits[index] = { ...updatedSplits[index], amount: value as string };
    } else if (field === 'memo') {
      updatedSplits[index] = { ...updatedSplits[index], memo: value as string };
    }
    setSplits(updatedSplits);
  };

  const removeSplit = (index: number) => {
    setSplits(splits.filter((_, i) => i !== index));
  };



  if (!isLoaded) {
    return (
      <div className="flex items-center justify-center h-64">
        <p style={{ color: '#71717a' }}>Please load a book first</p>
      </div>
    );
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="w-8 h-8 border-4 border-indigo-500 border-t-transparent rounded-full animate-spin"></div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold text-white">Transactions</h2>
          <p className="text-sm mt-1" style={{ color: '#a1a1aa' }}>View and manage your transactions</p>
        </div>
        <div className="flex items-center gap-3">
          <button
            onClick={handleAddTransaction}
            className="flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-medium transition-all duration-200"
            style={{
              backgroundColor: '#6366f1',
              border: '1px solid #818cf8',
              color: 'white',
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.backgroundColor = '#818cf8';
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.backgroundColor = '#6366f1';
            }}
          >
            <IconPlus className="w-4 h-4" />
            New Transaction
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div className="relative">
          <IconFilter className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4" style={{ color: '#71717a' }} />
          <select
            value={selectedAccount}
            onChange={(e) => setSelectedAccount(parseInt(e.target.value))}
            className="w-full pl-10 pr-10 py-2 rounded-lg appearance-none cursor-pointer"
            style={{ backgroundColor: '#1a1a24', border: '1px solid #1f1f2e', color: 'white' }}
          >
            {accounts.map((acc) => (
              <option key={acc.id} value={acc.id}>{acc.name}</option>
            ))}
          </select>
          <IconChevronDown className="absolute right-3 top-1/2 -translate-y-1/2 w-4 h-4 pointer-events-none" style={{ color: '#71717a' }} />
        </div>

        <div className="relative">
          <IconSearch className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4" style={{ color: '#71717a' }} />
          <input
            type="text"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search transactions..."
            className="w-full pl-10 pr-4 py-2 rounded-lg"
            style={{ backgroundColor: '#1a1a24', border: '1px solid #1f1f2e', color: 'white' }}
          />
        </div>

        <div className="flex items-center justify-end gap-2 text-sm" style={{ color: '#71717a' }}>
          <span>{filteredTransactions.length} transactions</span>
        </div>
      </div>

      <div 
        className="rounded-xl overflow-hidden"
        style={{ backgroundColor: '#1a1a24', border: '1px solid #1f1f2e' }}
      >
        <div className="overflow-x-auto">
          <table className="w-full">
            <thead>
              <tr style={{ borderBottom: '1px solid #1f1f2e' }}>
                <th className="text-left py-3 px-4 text-xs font-semibold uppercase tracking-wider" style={{ color: '#71717a' }}>Status</th>
                <th className="text-left py-3 px-4 text-xs font-semibold uppercase tracking-wider" style={{ color: '#71717a' }}>Date</th>
                <th className="text-left py-3 px-4 text-xs font-semibold uppercase tracking-wider" style={{ color: '#71717a' }}>Account</th>
                <th className="text-left py-3 px-4 text-xs font-semibold uppercase tracking-wider" style={{ color: '#71717a' }}>Payee</th>
                <th className="text-left py-3 px-4 text-xs font-semibold uppercase tracking-wider" style={{ color: '#71717a' }}>Category</th>
                <th className="text-left py-3 px-4 text-xs font-semibold uppercase tracking-wider" style={{ color: '#71717a' }}>Memo</th>
                <th className="text-left py-3 px-4 text-xs font-semibold uppercase tracking-wider" style={{ color: '#71717a' }}>Tags</th>
                <th className="text-right py-3 px-4 text-xs font-semibold uppercase tracking-wider" style={{ color: '#71717a' }}>Amount</th>
                <th className="text-right py-3 px-4 text-xs font-semibold uppercase tracking-wider" style={{ color: '#71717a' }}>Actions</th>
              </tr>
            </thead>
            <tbody>
              {filteredTransactions.length === 0 ? (
                <tr>
                  <td colSpan={9} className="py-8 text-center" style={{ color: '#71717a' }}>
                    No transactions found
                  </td>
                </tr>
              ) : (
                filteredTransactions.map((txn) => (
                  <tr 
                    key={txn.index}
                    style={{ 
                      borderBottom: '1px solid #1f1f2e',
                      backgroundColor: selectedTransactionIndex === txn.index ? 'rgba(99, 102, 241, 0.05)' : 'transparent',
                    }}
                    onMouseEnter={(e) => {
                      e.currentTarget.style.backgroundColor = 'rgba(99, 102, 241, 0.05)';
                    }}
                    onMouseLeave={(e) => {
                      e.currentTarget.style.backgroundColor = selectedTransactionIndex === txn.index ? 'rgba(99, 102, 241, 0.05)' : 'transparent';
                    }}
                  >
                    <td className="py-3 px-4">
                      <button
                        onClick={() => handleToggleStatus(txn.index)}
                        className="p-1 rounded hover:bg-[#22222e] transition-colors"
                      >
                        {getStatusIcon(txn.status)}
                      </button>
                    </td>
                    <td className="py-3 px-4 text-sm" style={{ color: '#a1a1aa' }}>
                      {formatDate(txn.date)}
                    </td>
                    <td className="py-3 px-4">
                      <div className="flex items-center gap-2">
                        <span className="text-sm font-medium text-white">{getAccountName(txn.accountID)}</span>
                        {txn.dstAccountID !== 0 && (
                          <IconArrowLeftRight className="w-4 h-4" style={{ color: '#6366f1' }} />
                        )}
                        {txn.dstAccountID !== 0 && (
                          <span className="text-sm" style={{ color: '#a1a1aa' }}>{getAccountName(txn.dstAccountID)}</span>
                        )}
                      </div>
                    </td>
                    <td className="py-3 px-4">
                      <span className="text-sm" style={{ color: '#a1a1aa' }}>{getPayeeName(txn.payeeID)}</span>
                    </td>
                    <td className="py-3 px-4">
                      <span className="text-sm" style={{ color: '#a1a1aa' }}>{getCategoryName(txn.categoryID)}</span>
                      {txn.hasSplits && (
                        <span className="ml-2 text-xs px-2 py-0.5 rounded" style={{ backgroundColor: 'rgba(99, 102, 241, 0.2)', color: '#818cf8' }}>
                          {txn.splitCount} splits
                        </span>
                      )}
                    </td>
                    <td className="py-3 px-4">
                      <span className="text-sm truncate max-w-[150px]" style={{ color: '#a1a1aa' }}>{txn.memo}</span>
                    </td>
                    <td className="py-3 px-4">
                      <span className="text-sm" style={{ color: '#a1a1aa' }}>{txn.tags || '-'}</span>
                    </td>
                    <td className="py-3 px-4 text-right">
                      <span className="text-sm font-semibold" style={{ color: parseFloat(txn.amount) >= 0 ? '#22c55e' : '#ef4444' }}>
                        {parseFloat(txn.amount) >= 0 ? '+' : ''}{txn.amount}
                      </span>
                    </td>
                    <td className="py-3 px-4">
                      <div className="flex items-center justify-end gap-1">
                        <button
                          onClick={() => handleEditTransaction(txn)}
                          className="p-1.5 rounded hover:bg-[#22222e] transition-colors"
                          style={{ color: '#a1a1aa' }}
                        >
                          <IconEdit className="w-4 h-4" />
                        </button>
                        <button
                          onClick={() => handleDeleteTransaction(txn.index)}
                          className="p-1.5 rounded hover:bg-[#22222e] transition-colors"
                          style={{ color: '#ef4444' }}
                        >
                          <IconTrash className="w-4 h-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {showDialog && (
        <div 
          className="fixed inset-0 flex items-center justify-center z-50"
          style={{ backgroundColor: 'rgba(0, 0, 0, 0.7)' }}
          onClick={(e) => {
            if (e.target === e.currentTarget) setShowDialog(false);
          }}
        >
          <div 
            className="w-full max-w-2xl max-h-[90vh] overflow-y-auto rounded-xl p-6"
            style={{ backgroundColor: '#1a1a24', border: '1px solid #1f1f2e' }}
          >
            <h3 className="text-lg font-semibold text-white mb-6">
              {editingTransaction ? 'Edit Transaction' : 'New Transaction'}
            </h3>
            
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
              <div>
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Date</label>
                <input
                  type="text"
                  value={formData.date}
                  onChange={(e) => setFormData({ ...formData, date: e.target.value })}
                  placeholder="YYYYMMDD"
                  className="w-full px-4 py-2 rounded-lg"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                />
              </div>

              <div>
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Amount</label>
                <input
                  type="text"
                  value={formData.amount}
                  onChange={(e) => setFormData({ ...formData, amount: e.target.value })}
                  className="w-full px-4 py-2 rounded-lg"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                />
              </div>

              <div>
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Account</label>
                <select
                  value={formData.accountID}
                  onChange={(e) => setFormData({ ...formData, accountID: parseInt(e.target.value) })}
                  className="w-full px-4 py-2 rounded-lg"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                >
                  {accounts.filter((acc) => acc.id !== 0).map((acc) => (
                    <option key={acc.id} value={acc.id}>{acc.name}</option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>To Account (Transfer)</label>
                <select
                  value={formData.dstAccountID}
                  onChange={(e) => setFormData({ ...formData, dstAccountID: parseInt(e.target.value) })}
                  className="w-full px-4 py-2 rounded-lg"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                >
                  <option value={0}>None</option>
                  {accounts.filter((acc) => acc.id !== 0 && acc.id !== formData.accountID).map((acc) => (
                    <option key={acc.id} value={acc.id}>{acc.name}</option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Paymode</label>
                <select
                  value={formData.paymode}
                  onChange={(e) => setFormData({ ...formData, paymode: parseInt(e.target.value) })}
                  className="w-full px-4 py-2 rounded-lg"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                >
                  {Object.entries(paymodeNames).map(([key, value]) => (
                    <option key={key} value={key}>{value}</option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Status</label>
                <select
                  value={formData.status}
                  onChange={(e) => setFormData({ ...formData, status: parseInt(e.target.value) })}
                  className="w-full px-4 py-2 rounded-lg"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                >
                  {Object.entries(statusNames).map(([key, value]) => (
                    <option key={key} value={key}>{value}</option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Payee</label>
                <select
                  value={formData.payeeID}
                  onChange={(e) => setFormData({ ...formData, payeeID: parseInt(e.target.value) })}
                  className="w-full px-4 py-2 rounded-lg"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                >
                  {payees.map((payee) => (
                    <option key={payee.id} value={payee.id}>{payee.name}</option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Category</label>
                <select
                  value={formData.categoryID}
                  onChange={(e) => setFormData({ ...formData, categoryID: parseInt(e.target.value) })}
                  className="w-full px-4 py-2 rounded-lg"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                >
                  {categories.map((cat) => (
                    <option key={cat.id} value={cat.id}>{cat.name}</option>
                  ))}
                </select>
              </div>

              <div className="md:col-span-2">
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Memo</label>
                <input
                  type="text"
                  value={formData.memo}
                  onChange={(e) => setFormData({ ...formData, memo: e.target.value })}
                  className="w-full px-4 py-2 rounded-lg"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                />
              </div>

              <div className="md:col-span-2">
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Tags</label>
                <input
                  type="text"
                  value={formData.tags}
                  onChange={(e) => setFormData({ ...formData, tags: e.target.value })}
                  placeholder="tag1, tag2"
                  className="w-full px-4 py-2 rounded-lg"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                />
              </div>
            </div>

            {editingTransaction && editingTransaction.hasSplits && (
              <div className="mt-6 pt-6 border-t border-[#1f1f2e]">
                <div className="flex items-center justify-between mb-4">
                  <h4 className="font-medium text-white">Splits</h4>
                  <button
                    onClick={addSplit}
                    className="flex items-center gap-1 text-sm"
                    style={{ color: '#6366f1' }}
                  >
                    <IconPlus className="w-4 h-4" />
                    Add Split
                  </button>
                </div>
                <div className="space-y-3">
                  {splits.map((split, index) => (
                    <div key={index} className="flex items-center gap-3">
                      <select
                        value={split.categoryID}
                        onChange={(e) => updateSplit(index, 'categoryID', e.target.value)}
                        className="flex-1 px-3 py-2 rounded-lg"
                        style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                      >
                        {categories.map((cat) => (
                          <option key={cat.id} value={cat.id}>{cat.name}</option>
                        ))}
                      </select>
                      <input
                        type="text"
                        value={split.amount}
                        onChange={(e) => updateSplit(index, 'amount', e.target.value)}
                        placeholder="Amount"
                        className="w-32 px-3 py-2 rounded-lg"
                        style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                      />
                      <input
                        type="text"
                        value={split.memo}
                        onChange={(e) => updateSplit(index, 'memo', e.target.value)}
                        placeholder="Memo"
                        className="flex-1 px-3 py-2 rounded-lg"
                        style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                      />
                      <button
                        onClick={() => removeSplit(index)}
                        className="p-2 rounded-lg"
                        style={{ backgroundColor: 'rgba(239, 68, 68, 0.1)', color: '#ef4444' }}
                      >
                        <IconTrash className="w-4 h-4" />
                      </button>
                    </div>
                  ))}
                </div>
              </div>
            )}

            <div className="flex justify-end gap-3 mt-6">
              <button
                onClick={() => setShowDialog(false)}
                className="px-4 py-2 rounded-lg text-sm font-medium"
                style={{ backgroundColor: '#22222e', color: '#a1a1aa' }}
              >
                Cancel
              </button>
              {formData.dstAccountID !== 0 && !editingTransaction && (
                <button
                  onClick={handleAddTransfer}
                  className="px-4 py-2 rounded-lg text-sm font-medium"
                  style={{ backgroundColor: '#06b6d4', color: 'white' }}
                >
                  Create Transfer
                </button>
              )}
              <button
                onClick={handleSaveTransaction}
                className="px-4 py-2 rounded-lg text-sm font-medium"
                style={{ backgroundColor: '#6366f1', color: 'white' }}
              >
                {editingTransaction ? 'Update' : 'Create'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default TransactionList;
