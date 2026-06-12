import { useState, useEffect } from 'react';
import { Card, Button, Badge, Modal, TextInput, Select, Textarea } from '@mantine/core';
import { 
  IconPlus, 
  IconEdit, 
  IconTrash, 
  IconUser,
} from '@tabler/icons-react';

interface Payee {
  id: number;
  name: string;
  flags: number;
  categoryID: number;
  paymode: number;
  notes: string;
  nbUse: number;
}

interface Category {
  id: number;
  name: string;
}

function PayeeList() {
  const [payees, setPayees] = useState<Payee[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [showDialog, setShowDialog] = useState(false);
  const [editingPayee, setEditingPayee] = useState<Payee | null>(null);
  const [formData, setFormData] = useState({ name: '', categoryID: 0, paymode: 0, notes: '' });

  useEffect(() => {
    loadPayees();
    loadCategories();
  }, []);

  const loadPayees = async () => {
    try {
      const result = await (window as any)['go']['app']['PayeeService'].GetPayees();
      setPayees(result as Payee[]);
    } catch (error) {
      console.error('Failed to load payees:', error);
    }
  };

  const loadCategories = async () => {
    try {
      const result = await (window as any)['go']['app']['CategoryService'].GetCategories();
      setCategories(result as Category[]);
    } catch (error) {
      console.error('Failed to load categories:', error);
    }
  };

  const handleAdd = async () => {
    try {
      await (window as any)['go']['app']['PayeeService'].AddPayee(formData);
      setShowDialog(false);
      setFormData({ name: '', categoryID: 0, paymode: 0, notes: '' });
      loadPayees();
    } catch (error) {
      console.error('Failed to add payee:', error);
    }
  };

  const handleUpdate = async () => {
    if (!editingPayee) return;
    try {
      await (window as any)['go']['app']['PayeeService'].UpdatePayee(editingPayee.id, formData);
      setShowDialog(false);
      setEditingPayee(null);
      setFormData({ name: '', categoryID: 0, paymode: 0, notes: '' });
      loadPayees();
    } catch (error) {
      console.error('Failed to update payee:', error);
    }
  };

  const handleDelete = async (id: number) => {
    if (!window.confirm('Are you sure you want to delete this payee?')) return;
    try {
      await (window as any)['go']['app']['PayeeService'].DeletePayee(id);
      loadPayees();
    } catch (error) {
      console.error('Failed to delete payee:', error);
    }
  };

  const openEditDialog = (payee: Payee) => {
    setEditingPayee(payee);
    setFormData({ name: payee.name, categoryID: payee.categoryID, paymode: payee.paymode, notes: payee.notes });
    setShowDialog(true);
  };

  const getPaymodeLabel = (paymode: number) => {
    const paymodes: Record<number, string> = {
      0: 'None',
      1: 'Cash',
      2: 'Card',
      3: 'Check',
      4: 'Transfer',
      5: 'Debit',
      6: 'Standing Order',
      7: 'Direct Debit',
    };
    return paymodes[paymode] || 'Unknown';
  };

  const getCategoryName = (categoryID: number) => {
    if (categoryID === 0) return '(None)';
    const cat = categories.find(c => c.id === categoryID);
    return cat ? cat.name : '(Unknown)';
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold">Payees</h2>
          <p className="text-gray-400">Manage your payees and their default categories</p>
        </div>
        <Button onClick={() => setShowDialog(true)}>
          <IconPlus className="w-4 h-4 mr-2" />
          Add Payee
        </Button>
      </div>

      <Card bg="dark.7" p="lg">
        <div className="overflow-x-auto">
          <table className="w-full">
            <thead>
              <tr className="border-b border-dark-5">
                <th className="text-left py-3 px-4 font-medium text-gray-400">Name</th>
                <th className="text-left py-3 px-4 font-medium text-gray-400">Category</th>
                <th className="text-left py-3 px-4 font-medium text-gray-400">Pay Mode</th>
                <th className="text-left py-3 px-4 font-medium text-gray-400">Usage</th>
                <th className="text-right py-3 px-4 font-medium text-gray-400">Actions</th>
              </tr>
            </thead>
            <tbody>
              {payees.map((payee) => (
                <tr key={payee.id} className="border-b border-dark-6 hover:bg-dark-6">
                  <td className="py-3 px-4">
                    <div className="flex items-center gap-3">
                      <IconUser className="w-4 h-4 text-blue-400" />
                      <span className="font-medium">{payee.name}</span>
                    </div>
                  </td>
                  <td className="py-3 px-4">
                    <Badge variant="outline" size="sm">
                      {getCategoryName(payee.categoryID)}
                    </Badge>
                  </td>
                  <td className="py-3 px-4">
                    <Badge variant="outline" size="sm" color="gray">
                      {getPaymodeLabel(payee.paymode)}
                    </Badge>
                  </td>
                  <td className="py-3 px-4">
                    <span className="text-sm text-gray-400">{payee.nbUse} times</span>
                  </td>
                  <td className="py-3 px-4">
                    <div className="flex justify-end gap-2">
                      <button
                        onClick={() => openEditDialog(payee)}
                        className="p-1.5 hover:bg-dark-5 rounded text-gray-400 hover:text-indigo-400"
                        title="Edit"
                      >
                        <IconEdit className="w-4 h-4" />
                      </button>
                      <button
                        onClick={() => handleDelete(payee.id)}
                        className="p-1.5 hover:bg-dark-5 rounded text-gray-400 hover:text-red-400"
                        title="Delete"
                      >
                        <IconTrash className="w-4 h-4" />
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {payees.length === 0 && (
            <div className="text-center py-8 text-gray-400">
              <IconUser className="w-12 h-12 mx-auto mb-2 opacity-50" />
              <p>No payees yet</p>
            </div>
          )}
        </div>
      </Card>

      <Modal opened={showDialog} onClose={() => { setShowDialog(false); setEditingPayee(null); }} title={editingPayee ? 'Edit Payee' : 'Add Payee'}>
        <div className="space-y-4">
          <TextInput
            label="Name"
            value={formData.name}
            onChange={(e) => setFormData({ ...formData, name: e.target.value })}
            required
          />
          <Select
            label="Default Category"
            data={[
              { value: '0', label: '(None)' },
              ...categories.map(c => ({ value: String(c.id), label: c.name }))
            ]}
            value={String(formData.categoryID)}
            onChange={(value) => setFormData({ ...formData, categoryID: parseInt(value || '0') })}
          />
          <Select
            label="Pay Mode"
            data={[
              { value: '0', label: 'None' },
              { value: '1', label: 'Cash' },
              { value: '2', label: 'Card' },
              { value: '3', label: 'Check' },
              { value: '4', label: 'Transfer' },
              { value: '5', label: 'Debit' },
              { value: '6', label: 'Standing Order' },
              { value: '7', label: 'Direct Debit' },
            ]}
            value={String(formData.paymode)}
            onChange={(value) => setFormData({ ...formData, paymode: parseInt(value || '0') })}
          />
          <Textarea
            label="Notes"
            value={formData.notes}
            onChange={(e) => setFormData({ ...formData, notes: e.target.value })}
          />
          <Button onClick={editingPayee ? handleUpdate : handleAdd} className="w-full">
            {editingPayee ? 'Update Payee' : 'Add Payee'}
          </Button>
        </div>
      </Modal>
    </div>
  );
}

export default PayeeList;
