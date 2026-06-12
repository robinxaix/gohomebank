import { useState, useEffect } from 'react';
import { Card, Button, Badge, Modal, TextInput, Select, NumberInput } from '@mantine/core';
import { 
  IconPlus, 
  IconEdit, 
  IconTrash, 
  IconCalendar,
  IconRepeat,
  IconClock,
} from '@tabler/icons-react';

interface Favorite {
  id: number;
  amount: string;
  accountID: number;
  accountName: string;
  dstAccountID: number;
  dstAccountName: string;
  paymode: number;
  payeeID: number;
  payeeName: string;
  categoryID: number;
  categoryName: string;
  memo: string;
  number: string;
  tags: string;
  isScheduled: boolean;
  nextDate: number;
  every: number;
  unit: number;
  limit: number;
  weekend: number;
  dayGap: number;
  ordinal: number;
  weekday: number;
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

const recurrenceUnits = [
  { value: '0', label: 'None' },
  { value: '1', label: 'Daily' },
  { value: '2', label: 'Weekly' },
  { value: '3', label: 'Monthly' },
  { value: '4', label: 'Yearly' },
];

function ScheduledList() {
  const [favorites, setFavorites] = useState<Favorite[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [payees, setPayees] = useState<Payee[]>([]);
  const [showDialog, setShowDialog] = useState(false);
  const [editingItem, setEditingItem] = useState<Favorite | null>(null);
  const [postDate, setPostDate] = useState(new Date());

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      const [favs, accs, cats, pays] = await Promise.all([
        (window as any)['go']['app']['FavoriteService'].GetFavorites(),
        (window as any)['go']['app']['AccountService'].GetAccounts(),
        (window as any)['go']['app']['CategoryService'].GetCategories(),
        (window as any)['go']['app']['PayeeService'].GetPayees(),
      ]);
      setFavorites(favs as Favorite[]);
      setAccounts(accs as Account[]);
      setCategories(cats as Category[]);
      setPayees(pays as Payee[]);
    } catch (error) {
      console.error('Failed to load data:', error);
    }
  };

  const handleAdd = () => {
    setEditingItem(null);
    setShowDialog(true);
  };

  const handleEdit = (item: Favorite) => {
    setEditingItem(item);
    setShowDialog(true);
  };

  const handleDelete = async (id: number) => {
    if (!confirm('Are you sure you want to delete this scheduled transaction?')) return;
    try {
      await (window as any)['go']['app']['FavoriteService'].DeleteFavorite(id);
      loadData();
    } catch (error) {
      console.error('Failed to delete:', error);
    }
  };

  const handleSave = async () => {
    try {
      const data: Record<string, any> = {
        amount: (document.getElementById('amount') as HTMLInputElement)?.value || '',
        accountID: parseInt((document.getElementById('account') as HTMLSelectElement)?.value || '0'),
        dstAccountID: parseInt((document.getElementById('dstAccount') as HTMLSelectElement)?.value || '0'),
        paymode: parseInt((document.getElementById('paymode') as HTMLSelectElement)?.value || '0'),
        payeeID: parseInt((document.getElementById('payee') as HTMLSelectElement)?.value || '0'),
        categoryID: parseInt((document.getElementById('category') as HTMLSelectElement)?.value || '0'),
        memo: (document.getElementById('memo') as HTMLInputElement)?.value || '',
        number: (document.getElementById('number') as HTMLInputElement)?.value || '',
        tags: (document.getElementById('tags') as HTMLInputElement)?.value || '',
        nextDate: parseInt((document.getElementById('nextDate') as HTMLInputElement)?.value || '0'),
        every: parseInt((document.getElementById('every') as HTMLInputElement)?.value || '1'),
        unit: parseInt((document.getElementById('unit') as HTMLSelectElement)?.value || '0'),
        limit: parseInt((document.getElementById('limit') as HTMLInputElement)?.value || '0'),
      };

      if (editingItem) {
        await (window as any)['go']['app']['FavoriteService'].UpdateFavorite(editingItem.id, data);
      } else {
        await (window as any)['go']['app']['FavoriteService'].AddFavorite(data);
      }
      setShowDialog(false);
      loadData();
    } catch (error) {
      console.error('Failed to save:', error);
    }
  };

  const handlePostScheduled = async () => {
    const ordinalDate = dateToOrdinal(postDate);
    try {
      await (window as any)['go']['app']['FavoriteService'].PostScheduledTransactions(ordinalDate);
      loadData();
      alert('Scheduled transactions have been posted successfully');
    } catch (error) {
      console.error('Failed to post scheduled transactions:', error);
    }
  };

  const dateToOrdinal = (date: Date): number => {
    const start = new Date(1, 0, 1);
    const diff = date.getTime() - start.getTime();
    return Math.floor(diff / (1000 * 60 * 60 * 24)) + 1;
  };

  const formatOrdinalDate = (ordinal: number): string => {
    if (ordinal === 0) return 'N/A';
    const start = new Date(1, 0, 1);
    const date = new Date(start.getTime() + (ordinal - 1) * 24 * 60 * 60 * 1000);
    return date.toLocaleDateString();
  };

  const scheduledFavorites = favorites.filter(f => f.isScheduled);
  const templateFavorites = favorites.filter(f => !f.isScheduled);

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold">Scheduled Transactions</h2>
          <p className="text-gray-400">Manage recurring transactions and templates</p>
        </div>
        <Button onClick={handleAdd}>
          <IconPlus className="w-4 h-4 mr-2" />
          Add Scheduled Transaction
        </Button>
      </div>

      <Card bg="dark.7" p="lg">
        <h3 className="font-semibold mb-4 flex items-center gap-2">
          <IconClock className="w-5 h-5" />
          Post Scheduled Transactions
        </h3>
        <div className="flex items-center gap-4">
          <div className="flex-1">
            <label className="text-sm font-medium text-gray-400 mb-1 block">Post Date</label>
            <input
              type="date"
              value={postDate.toISOString().split('T')[0]}
              onChange={(e) => setPostDate(new Date(e.target.value))}
              className="w-full px-3 py-2 bg-dark-8 border border-dark-6 rounded-lg text-white"
            />
          </div>
          <Button onClick={handlePostScheduled} className="mt-5">
            <IconCalendar className="w-4 h-4 mr-2" />
            Post Now
          </Button>
        </div>
      </Card>

      {scheduledFavorites.length > 0 && (
        <Card bg="dark.7" p="lg">
          <h3 className="font-semibold mb-4 flex items-center gap-2">
            <IconRepeat className="w-5 h-5" />
            Scheduled ({scheduledFavorites.length})
          </h3>
          <div className="space-y-3">
            {scheduledFavorites.map((item) => (
              <div 
                key={item.id} 
                className="bg-dark-8 rounded-lg p-4 flex items-center justify-between hover:bg-dark-7 transition-colors"
              >
                <div className="flex-1">
                  <div className="flex items-center gap-3">
                    <span className="font-medium text-white">{item.amount}</span>
                    <Badge color="indigo" variant="light">{item.accountName}</Badge>
                    {item.isScheduled && (
                      <Badge color="green" variant="light">Scheduled</Badge>
                    )}
                  </div>
                  <div className="text-sm text-gray-400 mt-1">
                    {item.payeeName || item.memo || 'No description'}
                  </div>
                  <div className="text-xs text-gray-500 mt-1">
                    Next: {formatOrdinalDate(item.nextDate)} | Every: {item.every} {recurrenceUnits.find(r => r.value === String(item.unit))?.label}
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <Button size="sm" onClick={() => handleEdit(item)}>
                    <IconEdit className="w-4 h-4" />
                  </Button>
                  <Button size="sm" color="red" onClick={() => handleDelete(item.id)}>
                    <IconTrash className="w-4 h-4" />
                  </Button>
                </div>
              </div>
            ))}
          </div>
        </Card>
      )}

      {templateFavorites.length > 0 && (
        <Card bg="dark.7" p="lg">
          <h3 className="font-semibold mb-4">Templates ({templateFavorites.length})</h3>
          <div className="space-y-3">
            {templateFavorites.map((item) => (
              <div 
                key={item.id} 
                className="bg-dark-8 rounded-lg p-4 flex items-center justify-between hover:bg-dark-7 transition-colors"
              >
                <div className="flex-1">
                  <div className="flex items-center gap-3">
                    <span className="font-medium text-white">{item.amount}</span>
                    <Badge color="gray" variant="light">{item.accountName}</Badge>
                  </div>
                  <div className="text-sm text-gray-400 mt-1">
                    {item.payeeName || item.memo || 'No description'}
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <Button size="sm" onClick={() => handleEdit(item)}>
                    <IconEdit className="w-4 h-4" />
                  </Button>
                  <Button size="sm" color="red" onClick={() => handleDelete(item.id)}>
                    <IconTrash className="w-4 h-4" />
                  </Button>
                </div>
              </div>
            ))}
          </div>
        </Card>
      )}

      {favorites.length === 0 && (
        <Card bg="dark.7" p="lg">
          <div className="text-center text-gray-400 py-8">
            <IconCalendar className="w-12 h-12 mx-auto mb-4 opacity-50" />
            <p>No scheduled transactions or templates yet</p>
            <p className="text-sm mt-2">Click "Add Scheduled Transaction" to create one</p>
          </div>
        </Card>
      )}

      <Modal opened={showDialog} onClose={() => setShowDialog(false)} title={editingItem ? 'Edit Scheduled Transaction' : 'Add Scheduled Transaction'}>
        <div className="space-y-4">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="text-sm font-medium text-gray-400 mb-1 block">Amount</label>
              <TextInput id="amount" defaultValue={editingItem?.amount} />
            </div>
            <div>
              <label className="text-sm font-medium text-gray-400 mb-1 block">Account</label>
              <Select
                id="account"
                data={accounts.map(a => ({ value: a.id.toString(), label: a.name }))}
                defaultValue={editingItem?.accountID.toString()}
              />
            </div>
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="text-sm font-medium text-gray-400 mb-1 block">Payee</label>
              <Select
                id="payee"
                data={payees.map(p => ({ value: p.id.toString(), label: p.name }))}
                defaultValue={editingItem?.payeeID.toString()}
              />
            </div>
            <div>
              <label className="text-sm font-medium text-gray-400 mb-1 block">Category</label>
              <Select
                id="category"
                data={categories.map(c => ({ value: c.id.toString(), label: c.name }))}
                defaultValue={editingItem?.categoryID.toString()}
              />
            </div>
          </div>
          <div>
            <label className="text-sm font-medium text-gray-400 mb-1 block">Memo</label>
            <TextInput id="memo" defaultValue={editingItem?.memo} />
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="text-sm font-medium text-gray-400 mb-1 block">Recurrence</label>
              <Select
                id="unit"
                data={recurrenceUnits}
                defaultValue={editingItem?.unit.toString() || '0'}
              />
            </div>
            <div>
              <label className="text-sm font-medium text-gray-400 mb-1 block">Every</label>
              <NumberInput id="every" defaultValue={editingItem?.every || 1} min={1} />
            </div>
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="text-sm font-medium text-gray-400 mb-1 block">Next Date (ordinal)</label>
              <NumberInput id="nextDate" defaultValue={editingItem?.nextDate || 0} />
            </div>
            <div>
              <label className="text-sm font-medium text-gray-400 mb-1 block">Limit (0=unlimited)</label>
              <NumberInput id="limit" defaultValue={editingItem?.limit || 0} min={0} />
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setShowDialog(false)}>Cancel</Button>
            <Button onClick={handleSave}>Save</Button>
          </div>
        </div>
      </Modal>
    </div>
  );
}

export default ScheduledList;