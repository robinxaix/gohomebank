import { useState, useEffect } from 'react';
import {
  IconWallet,
  IconPlus,
  IconEdit,
  IconTrash,
  IconUsers,
  IconChevronRight,
  IconChevronDown,
  IconBuilding,
  IconCreditCard,
  IconHome,
  IconBriefcase,
} from '@tabler/icons-react';
import { useBook } from '../../lib/book';

interface Account {
  id: number;
  name: string;
  number: string;
  bankName: string;
  type: number;
  currencyID: number;
  initialAmount: string;
  minimum: string;
  maximum: string;
  position: number;
  groupID: number;
  website: string;
  notes: string;
  creditDay: number;
  remindDate: number;
  reconciled: string;
  cleared: string;
  today: string;
  total: string;
  future: string;
}

interface Group {
  id: number;
  name: string;
}

interface Currency {
  id: number;
  isoCode: string;
  name: string;
  symbol: string;
}

function AccountList() {
  const { isLoaded, markDirty, reloadSummary } = useBook();
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [groups, setGroups] = useState<Group[]>([]);
  const [currencies, setCurrencies] = useState<Currency[]>([]);
  const [selectedAccount, setSelectedAccount] = useState<Account | null>(null);
  const [expandedGroups, setExpandedGroups] = useState<Set<number>>(new Set([0]));
  const [loading, setLoading] = useState(true);
  const [showDialog, setShowDialog] = useState(false);
  const [editingAccount, setEditingAccount] = useState<Account | null>(null);
  const [formData, setFormData] = useState({
    name: '',
    number: '',
    bankName: '',
    type: 1,
    currencyID: 0,
    initial: '',
    minimum: '',
    maximum: '',
    position: 0,
    groupID: 0,
    website: '',
    notes: '',
    creditDay: 0,
    remindDate: 0,
  });

  const accountTypeIcons: Record<number, typeof IconWallet> = {
    0: IconWallet,
    1: IconBuilding,
    2: IconWallet,
    3: IconHome,
    4: IconCreditCard,
    5: IconBriefcase,
  };

  const accountTypeNames: Record<number, string> = {
    0: 'None',
    1: 'Bank',
    2: 'Cash',
    3: 'Asset',
    4: 'Credit Card',
    5: 'Liability',
  };

  useEffect(() => {
    if (!isLoaded) {
      setAccounts([]);
      setGroups([]);
      setCurrencies([]);
      setLoading(false);
      return;
    }

    const fetchData = async () => {
      setLoading(true);
      try {
        const [accResult, groupResult, currResult] = await Promise.all([
          (window as any)['go']['app']['AccountService'].GetAccounts(),
          (window as any)['go']['app']['AccountService'].GetGroups(),
          (window as any)['go']['app']['AccountService'].GetCurrencies(),
        ]);

        setAccounts(accResult as Account[]);
        setGroups([{ id: 0, name: 'Ungrouped' }, ...(groupResult as Group[])]);
        setCurrencies(currResult as Currency[]);

        if (accResult && (accResult as Account[]).length > 0) {
          setSelectedAccount((accResult as Account[])[0]);
        }
      } catch (error) {
        console.error('Failed to fetch accounts:', error);
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, [isLoaded]);

  const getAccountsByGroup = (groupID: number) => {
    return accounts.filter(acc => acc.groupID === groupID);
  };

  const handleAddAccount = () => {
    setEditingAccount(null);
    setFormData({
      name: '',
      number: '',
      bankName: '',
      type: 1,
      currencyID: 0,
      initial: '',
      minimum: '',
      maximum: '',
      position: 0,
      groupID: 0,
      website: '',
      notes: '',
      creditDay: 0,
      remindDate: 0,
    });
    setShowDialog(true);
  };

  const handleEditAccount = (account: Account) => {
    setEditingAccount(account);
    setFormData({
      name: account.name,
      number: account.number,
      bankName: account.bankName,
      type: account.type,
      currencyID: account.currencyID,
      initial: account.initialAmount,
      minimum: account.minimum,
      maximum: account.maximum,
      position: account.position,
      groupID: account.groupID,
      website: account.website,
      notes: account.notes,
      creditDay: account.creditDay,
      remindDate: account.remindDate,
    });
    setShowDialog(true);
  };

  const handleDeleteAccount = async (accountID: number) => {
    if (!window.confirm('Are you sure you want to delete this account?')) return;
    
    try {
      await (window as any)['go']['app']['AccountService'].DeleteAccount(accountID);
      markDirty();
      await reloadSummary();
      
      const updatedAccounts = accounts.filter(acc => acc.id !== accountID);
      setAccounts(updatedAccounts);
      if (selectedAccount?.id === accountID) {
        setSelectedAccount(updatedAccounts.length > 0 ? updatedAccounts[0] : null);
      }
    } catch (error) {
      console.error('Failed to delete account:', error);
    }
  };

  const handleSaveAccount = async () => {
    try {
      if (editingAccount) {
        await (window as any)['go']['app']['AccountService'].UpdateAccount(editingAccount.id, {
          name: formData.name,
          number: formData.number,
          bankName: formData.bankName,
          type: formData.type,
          currencyID: formData.currencyID,
          initial: formData.initial,
          minimum: formData.minimum,
          maximum: formData.maximum,
          position: formData.position,
          groupID: formData.groupID,
          website: formData.website,
          notes: formData.notes,
          creditDay: formData.creditDay,
          remindDate: formData.remindDate,
        });
      } else {
        const newId = Math.max(...accounts.map(a => a.id), 0) + 1;
        await (window as any)['go']['app']['AccountService'].AddAccount({
          id: newId,
          name: formData.name,
          number: formData.number,
          bankName: formData.bankName,
          type: formData.type,
          currencyID: formData.currencyID,
          initial: formData.initial,
          minimum: formData.minimum,
          maximum: formData.maximum,
          position: formData.position,
          groupID: formData.groupID,
          website: formData.website,
          notes: formData.notes,
          creditDay: formData.creditDay,
          remindDate: formData.remindDate,
        });
      }
      
      markDirty();
      await reloadSummary();
      
      const accResult = await (window as any)['go']['app']['AccountService'].GetAccounts();
      setAccounts(accResult as Account[]);
      setShowDialog(false);
    } catch (error) {
      console.error('Failed to save account:', error);
    }
  };

  const toggleGroup = (groupID: number) => {
    const newExpanded = new Set(expandedGroups);
    if (newExpanded.has(groupID)) {
      newExpanded.delete(groupID);
    } else {
      newExpanded.add(groupID);
    }
    setExpandedGroups(newExpanded);
  };

  const formatCurrency = (value: string) => {
    const num = parseFloat(value);
    return num.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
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
          <h2 className="text-2xl font-bold text-white">Accounts</h2>
          <p className="text-sm mt-1" style={{ color: '#a1a1aa' }}>Manage your bank accounts and balances</p>
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={handleAddAccount}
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
            New Account
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div 
          className="lg:col-span-1 rounded-xl overflow-hidden"
          style={{ backgroundColor: '#1a1a24', border: '1px solid #1f1f2e' }}
        >
          <div className="p-4" style={{ borderBottom: '1px solid #1f1f2e' }}>
            <h3 className="font-semibold text-white">Account List</h3>
          </div>
          
          <div className="p-2 space-y-1">
            {groups.map((group) => (
              <div key={group.id}>
                <button
                  onClick={() => toggleGroup(group.id)}
                  className="w-full flex items-center gap-2 px-3 py-2 rounded-lg text-left hover:bg-[#22222e] transition-colors"
                >
                  {expandedGroups.has(group.id) ? (
                    <IconChevronDown className="w-4 h-4" style={{ color: '#6366f1' }} />
                  ) : (
                    <IconChevronRight className="w-4 h-4" style={{ color: '#6366f1' }} />
                  )}
                  <IconUsers className="w-4 h-4" style={{ color: '#a1a1aa' }} />
                  <span className="font-medium text-white">{group.name}</span>
                  <span className="ml-auto text-sm" style={{ color: '#71717a' }}>
                    {getAccountsByGroup(group.id).length}
                  </span>
                </button>
                
                {expandedGroups.has(group.id) && getAccountsByGroup(group.id).map((account) => {
                  const Icon = accountTypeIcons[account.type] || IconWallet;
                  return (
                    <button
                      key={account.id}
                      onClick={() => setSelectedAccount(account)}
                      className="w-full flex items-center gap-3 px-3 py-2 rounded-lg text-left transition-all duration-150 ml-6"
                      style={{
                        backgroundColor: selectedAccount?.id === account.id ? 'rgba(99, 102, 241, 0.15)' : 'transparent',
                        borderLeft: selectedAccount?.id === account.id ? '3px solid #6366f1' : '3px solid transparent',
                      }}
                      onMouseEnter={(e) => {
                        if (selectedAccount?.id !== account.id) {
                          e.currentTarget.style.backgroundColor = '#22222e';
                        }
                      }}
                      onMouseLeave={(e) => {
                        if (selectedAccount?.id !== account.id) {
                          e.currentTarget.style.backgroundColor = 'transparent';
                        }
                      }}
                    >
                      <div 
                        className="w-8 h-8 rounded-lg flex items-center justify-center"
                        style={{ backgroundColor: '#111118' }}
                      >
                        <Icon className="w-4 h-4" style={{ color: '#6366f1' }} />
                      </div>
                      <div className="flex-1 min-w-0">
                        <p className="text-sm font-medium text-white truncate">{account.name}</p>
                        <p className="text-xs" style={{ color: '#71717a' }}>{account.bankName}</p>
                      </div>
                      <span className="text-sm font-semibold" style={{ color: parseFloat(account.total) >= 0 ? '#22c55e' : '#ef4444' }}>
                        {formatCurrency(account.total)}
                      </span>
                    </button>
                  );
                })}
              </div>
            ))}
          </div>
        </div>

        <div className="lg:col-span-2 space-y-6">
          {selectedAccount ? (
            <>
              <div 
                className="rounded-xl p-6"
                style={{ backgroundColor: '#1a1a24', border: '1px solid #1f1f2e' }}
              >
                <div className="flex items-center justify-between mb-6">
                  <div className="flex items-center gap-4">
                    {(() => {
                      const Icon = accountTypeIcons[selectedAccount.type] || IconWallet;
                      return (
                        <div 
                          className="w-14 h-14 rounded-xl flex items-center justify-center"
                          style={{ backgroundColor: 'rgba(99, 102, 241, 0.15)', border: '1px solid rgba(99, 102, 241, 0.2)' }}
                        >
                          <Icon className="w-7 h-7" style={{ color: '#6366f1' }} />
                        </div>
                      );
                    })()}
                    <div>
                      <h3 className="text-xl font-semibold text-white">{selectedAccount.name}</h3>
                      <p className="text-sm" style={{ color: '#71717a' }}>
                        {accountTypeNames[selectedAccount.type]} - {selectedAccount.bankName}
                      </p>
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <button
                      onClick={() => handleEditAccount(selectedAccount)}
                      className="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium transition-colors"
                      style={{ backgroundColor: '#22222e', color: '#a1a1aa' }}
                      onMouseEnter={(e) => {
                        e.currentTarget.style.backgroundColor = '#2a2a3a';
                        e.currentTarget.style.color = 'white';
                      }}
                      onMouseLeave={(e) => {
                        e.currentTarget.style.backgroundColor = '#22222e';
                        e.currentTarget.style.color = '#a1a1aa';
                      }}
                    >
                      <IconEdit className="w-4 h-4" />
                      Edit
                    </button>
                    <button
                      onClick={() => handleDeleteAccount(selectedAccount.id)}
                      className="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium transition-colors"
                      style={{ backgroundColor: 'rgba(239, 68, 68, 0.1)', color: '#ef4444' }}
                      onMouseEnter={(e) => {
                        e.currentTarget.style.backgroundColor = 'rgba(239, 68, 68, 0.2)';
                      }}
                      onMouseLeave={(e) => {
                        e.currentTarget.style.backgroundColor = 'rgba(239, 68, 68, 0.1)';
                      }}
                    >
                      <IconTrash className="w-4 h-4" />
                      Delete
                    </button>
                  </div>
                </div>

                <div className="grid grid-cols-2 md:grid-cols-5 gap-4 mb-6">
                  {[
                    { label: 'Reconciled', value: selectedAccount.reconciled, color: '#22c55e' },
                    { label: 'Cleared', value: selectedAccount.cleared, color: '#06b6d4' },
                    { label: 'Today', value: selectedAccount.today, color: '#6366f1' },
                    { label: 'Total', value: selectedAccount.total, color: '#f59e0b' },
                    { label: 'Future', value: selectedAccount.future, color: '#8b5cf6' },
                  ].map((item) => (
                    <div 
                      key={item.label}
                      className="p-4 rounded-lg text-center"
                      style={{ backgroundColor: '#111118' }}
                    >
                      <p className="text-xs mb-2" style={{ color: '#71717a' }}>{item.label}</p>
                      <p className="text-lg font-semibold" style={{ color: item.color }}>
                        {formatCurrency(item.value)}
                      </p>
                    </div>
                  ))}
                </div>

                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <div>
                    <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Account Number</label>
                    <p className="text-sm text-white">{selectedAccount.number || '-'}</p>
                  </div>
                  <div>
                    <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Currency</label>
                    <p className="text-sm text-white">
                      {currencies.find(c => c.id === selectedAccount.currencyID)?.isoCode || 'USD'}
                    </p>
                  </div>
                  <div>
                    <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Initial Amount</label>
                    <p className="text-sm text-white">{formatCurrency(selectedAccount.initialAmount)}</p>
                  </div>
                  <div>
                    <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Credit Day</label>
                    <p className="text-sm text-white">{selectedAccount.creditDay || '-'}</p>
                  </div>
                  <div>
                    <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Website</label>
                    <p className="text-sm text-white">{selectedAccount.website || '-'}</p>
                  </div>
                  <div>
                    <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Remind Date</label>
                    <p className="text-sm text-white">{selectedAccount.remindDate || '-'}</p>
                  </div>
                  <div className="md:col-span-2">
                    <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Notes</label>
                    <p className="text-sm text-white">{selectedAccount.notes || '-'}</p>
                  </div>
                </div>
              </div>
            </>
          ) : (
            <div 
              className="rounded-xl p-8 text-center"
              style={{ backgroundColor: '#1a1a24', border: '1px solid #1f1f2e' }}
            >
              <IconWallet className="w-16 h-16 mx-auto mb-4" style={{ color: '#3f3f5a' }} />
              <p style={{ color: '#71717a' }}>Select an account to view details</p>
            </div>
          )}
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
            className="w-full max-w-lg rounded-xl p-6"
            style={{ backgroundColor: '#1a1a24', border: '1px solid #1f1f2e' }}
          >
            <h3 className="text-lg font-semibold text-white mb-6">
              {editingAccount ? 'Edit Account' : 'New Account'}
            </h3>
            
            <div className="space-y-4">
              <div>
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Name</label>
                <input
                  type="text"
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  className="w-full px-4 py-2 rounded-lg"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                />
              </div>
              
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Account Type</label>
                  <select
                    value={formData.type}
                    onChange={(e) => setFormData({ ...formData, type: parseInt(e.target.value) })}
                    className="w-full px-4 py-2 rounded-lg"
                    style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                  >
                    {Object.entries(accountTypeNames).map(([key, value]) => (
                      <option key={key} value={key}>{value}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Currency</label>
                  <select
                    value={formData.currencyID}
                    onChange={(e) => setFormData({ ...formData, currencyID: parseInt(e.target.value) })}
                    className="w-full px-4 py-2 rounded-lg"
                    style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                  >
                    {currencies.map((curr) => (
                      <option key={curr.id} value={curr.id}>{curr.isoCode} - {curr.name}</option>
                    ))}
                  </select>
                </div>
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Bank Name</label>
                  <input
                    type="text"
                    value={formData.bankName}
                    onChange={(e) => setFormData({ ...formData, bankName: e.target.value })}
                    className="w-full px-4 py-2 rounded-lg"
                    style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                  />
                </div>
                <div>
                  <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Account Number</label>
                  <input
                    type="text"
                    value={formData.number}
                    onChange={(e) => setFormData({ ...formData, number: e.target.value })}
                    className="w-full px-4 py-2 rounded-lg"
                    style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                  />
                </div>
              </div>

              <div className="grid grid-cols-3 gap-4">
                <div>
                  <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Initial</label>
                  <input
                    type="text"
                    value={formData.initial}
                    onChange={(e) => setFormData({ ...formData, initial: e.target.value })}
                    className="w-full px-4 py-2 rounded-lg"
                    style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                  />
                </div>
                <div>
                  <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Minimum</label>
                  <input
                    type="text"
                    value={formData.minimum}
                    onChange={(e) => setFormData({ ...formData, minimum: e.target.value })}
                    className="w-full px-4 py-2 rounded-lg"
                    style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                  />
                </div>
                <div>
                  <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Maximum</label>
                  <input
                    type="text"
                    value={formData.maximum}
                    onChange={(e) => setFormData({ ...formData, maximum: e.target.value })}
                    className="w-full px-4 py-2 rounded-lg"
                    style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                  />
                </div>
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Group</label>
                  <select
                    value={formData.groupID}
                    onChange={(e) => setFormData({ ...formData, groupID: parseInt(e.target.value) })}
                    className="w-full px-4 py-2 rounded-lg"
                    style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                  >
                    {groups.map((group) => (
                      <option key={group.id} value={group.id}>{group.name}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Credit Day</label>
                  <input
                    type="number"
                    value={formData.creditDay || ''}
                    onChange={(e) => setFormData({ ...formData, creditDay: parseInt(e.target.value) || 0 })}
                    className="w-full px-4 py-2 rounded-lg"
                    style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                  />
                </div>
              </div>

              <div>
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Website</label>
                <input
                  type="text"
                  value={formData.website}
                  onChange={(e) => setFormData({ ...formData, website: e.target.value })}
                  className="w-full px-4 py-2 rounded-lg"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                />
              </div>

              <div>
                <label className="block text-xs mb-2" style={{ color: '#71717a' }}>Notes</label>
                <textarea
                  value={formData.notes}
                  onChange={(e) => setFormData({ ...formData, notes: e.target.value })}
                  rows={3}
                  className="w-full px-4 py-2 rounded-lg resize-none"
                  style={{ backgroundColor: '#111118', border: '1px solid #1f1f2e', color: 'white' }}
                />
              </div>
            </div>

            <div className="flex justify-end gap-3 mt-6">
              <button
                onClick={() => setShowDialog(false)}
                className="px-4 py-2 rounded-lg text-sm font-medium"
                style={{ backgroundColor: '#22222e', color: '#a1a1aa' }}
                onMouseEnter={(e) => {
                  e.currentTarget.style.backgroundColor = '#2a2a3a';
                }}
                onMouseLeave={(e) => {
                  e.currentTarget.style.backgroundColor = '#22222e';
                }}
              >
                Cancel
              </button>
              <button
                onClick={handleSaveAccount}
                className="px-4 py-2 rounded-lg text-sm font-medium"
                style={{ backgroundColor: '#6366f1', color: 'white' }}
                onMouseEnter={(e) => {
                  e.currentTarget.style.backgroundColor = '#818cf8';
                }}
                onMouseLeave={(e) => {
                  e.currentTarget.style.backgroundColor = '#6366f1';
                }}
              >
                Save
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default AccountList;
