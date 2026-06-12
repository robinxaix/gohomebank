import { useState, useEffect } from 'react';
import { Card, Button, Badge, Modal, TextInput, Select } from '@mantine/core';
import { 
  IconPlus, 
  IconEdit, 
  IconTrash, 
  IconWand,
} from '@tabler/icons-react';

interface Assignment {
  id: number;
  flags: number;
  position: number;
  field: number;
  search: string;
  notes: string;
  payeeID: number;
  categoryID: number;
  paymode: number;
  amount: string;
  tags: string;
}

interface Category {
  id: number;
  name: string;
}

interface Payee {
  id: number;
  name: string;
}

function AssignmentList() {
  const [assignments, setAssignments] = useState<Assignment[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [payees, setPayees] = useState<Payee[]>([]);
  const [showDialog, setShowDialog] = useState(false);
  const [editingAssignment, setEditingAssignment] = useState<Assignment | null>(null);
  const [formData, setFormData] = useState({ 
    search: '', 
    field: 0, 
    payeeID: 0, 
    categoryID: 0, 
    paymode: 0, 
    amount: '', 
    tags: '', 
    notes: '',
    flags: 0 
  });

  useEffect(() => {
    loadAssignments();
    loadCategories();
    loadPayees();
  }, []);

  const loadAssignments = async () => {
    try {
      const result = await (window as any)['go']['app']['AssignmentService'].GetAssignments();
      setAssignments(result as Assignment[]);
    } catch (error) {
      console.error('Failed to load assignments:', error);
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

  const loadPayees = async () => {
    try {
      const result = await (window as any)['go']['app']['PayeeService'].GetPayees();
      setPayees(result as Payee[]);
    } catch (error) {
      console.error('Failed to load payees:', error);
    }
  };

  const handleAdd = async () => {
    try {
      await (window as any)['go']['app']['AssignmentService'].AddAssignment(formData);
      setShowDialog(false);
      resetForm();
      loadAssignments();
    } catch (error) {
      console.error('Failed to add assignment:', error);
    }
  };

  const handleUpdate = async () => {
    if (!editingAssignment) return;
    try {
      await (window as any)['go']['app']['AssignmentService'].UpdateAssignment(editingAssignment.id, formData);
      setShowDialog(false);
      setEditingAssignment(null);
      resetForm();
      loadAssignments();
    } catch (error) {
      console.error('Failed to update assignment:', error);
    }
  };

  const handleDelete = async (id: number) => {
    if (!window.confirm('Are you sure you want to delete this assignment?')) return;
    try {
      await (window as any)['go']['app']['AssignmentService'].DeleteAssignment(id);
      loadAssignments();
    } catch (error) {
      console.error('Failed to delete assignment:', error);
    }
  };

  const resetForm = () => {
    setFormData({ 
      search: '', 
      field: 0, 
      payeeID: 0, 
      categoryID: 0, 
      paymode: 0, 
      amount: '', 
      tags: '', 
      notes: '',
      flags: 0 
    });
  };

  const openEditDialog = (assignment: Assignment) => {
    setEditingAssignment(assignment);
    setFormData({ 
      search: assignment.search, 
      field: assignment.field, 
      payeeID: assignment.payeeID, 
      categoryID: assignment.categoryID, 
      paymode: assignment.paymode, 
      amount: assignment.amount, 
      tags: assignment.tags, 
      notes: assignment.notes,
      flags: assignment.flags
    });
    setShowDialog(true);
  };

  const getFieldLabel = (field: number) => {
    const fields: Record<number, string> = {
      0: 'Payee',
      1: 'Memo',
      2: 'Number',
    };
    return fields[field] || 'Unknown';
  };

  const getCategoryName = (categoryID: number) => {
    if (categoryID === 0) return '(None)';
    const cat = categories.find(c => c.id === categoryID);
    return cat ? cat.name : '(Unknown)';
  };

  const getPayeeName = (payeeID: number) => {
    if (payeeID === 0) return '(None)';
    const payee = payees.find(p => p.id === payeeID);
    return payee ? payee.name : '(Unknown)';
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold">Auto-Assignments</h2>
          <p className="text-gray-400">Automatically assign categories/payees based on transaction patterns</p>
        </div>
        <Button onClick={() => setShowDialog(true)}>
          <IconPlus className="w-4 h-4 mr-2" />
          Add Assignment
        </Button>
      </div>

      <Card bg="dark.7" p="lg">
        <div className="overflow-x-auto">
          <table className="w-full">
            <thead>
              <tr className="border-b border-dark-5">
                <th className="text-left py-3 px-4 font-medium text-gray-400">Search Pattern</th>
                <th className="text-left py-3 px-4 font-medium text-gray-400">Field</th>
                <th className="text-left py-3 px-4 font-medium text-gray-400">Payee</th>
                <th className="text-left py-3 px-4 font-medium text-gray-400">Category</th>
                <th className="text-left py-3 px-4 font-medium text-gray-400">Actions</th>
              </tr>
            </thead>
            <tbody>
              {assignments.map((assignment) => (
                <tr key={assignment.id} className="border-b border-dark-6 hover:bg-dark-6">
                  <td className="py-3 px-4">
                    <div className="flex items-center gap-3">
                      <IconWand className="w-4 h-4 text-green-400" />
                      <span className="font-medium">{assignment.search}</span>
                    </div>
                  </td>
                  <td className="py-3 px-4">
                    <Badge variant="outline" size="sm">
                      {getFieldLabel(assignment.field)}
                    </Badge>
                  </td>
                  <td className="py-3 px-4">
                    <span className="text-sm">{getPayeeName(assignment.payeeID)}</span>
                  </td>
                  <td className="py-3 px-4">
                    <Badge variant="outline" size="sm" color="indigo">
                      {getCategoryName(assignment.categoryID)}
                    </Badge>
                  </td>
                  <td className="py-3 px-4">
                    <div className="flex justify-end gap-2">
                      <button
                        onClick={() => openEditDialog(assignment)}
                        className="p-1.5 hover:bg-dark-5 rounded text-gray-400 hover:text-indigo-400"
                        title="Edit"
                      >
                        <IconEdit className="w-4 h-4" />
                      </button>
                      <button
                        onClick={() => handleDelete(assignment.id)}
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
          {assignments.length === 0 && (
            <div className="text-center py-8 text-gray-400">
              <IconWand className="w-12 h-12 mx-auto mb-2 opacity-50" />
              <p>No auto-assignments yet</p>
              <p className="text-sm mt-1">Create rules to automatically categorize transactions</p>
            </div>
          )}
        </div>
      </Card>

      <Modal opened={showDialog} onClose={() => { setShowDialog(false); setEditingAssignment(null); }} title={editingAssignment ? 'Edit Assignment' : 'Add Assignment'} size="lg">
        <div className="space-y-4">
          <TextInput
            label="Search Pattern"
            value={formData.search}
            onChange={(e) => setFormData({ ...formData, search: e.target.value })}
            placeholder="Enter text to match in transactions"
            required
          />
          <Select
            label="Field to Match"
            data={[
              { value: '0', label: 'Payee' },
              { value: '1', label: 'Memo' },
              { value: '2', label: 'Number' },
            ]}
            value={String(formData.field)}
            onChange={(value) => setFormData({ ...formData, field: parseInt(value || '0') })}
          />
          <Select
            label="Assign Payee"
            data={[
              { value: '0', label: '(None)' },
              ...payees.map(p => ({ value: String(p.id), label: p.name }))
            ]}
            value={String(formData.payeeID)}
            onChange={(value) => setFormData({ ...formData, payeeID: parseInt(value || '0') })}
          />
          <Select
            label="Assign Category"
            data={[
              { value: '0', label: '(None)' },
              ...categories.map(c => ({ value: String(c.id), label: c.name }))
            ]}
            value={String(formData.categoryID)}
            onChange={(value) => setFormData({ ...formData, categoryID: parseInt(value || '0') })}
          />
          <Select
            label="Assign Pay Mode"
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
          <TextInput
            label="Amount (optional)"
            value={formData.amount}
            onChange={(e) => setFormData({ ...formData, amount: e.target.value })}
            placeholder="Fixed amount for matched transactions"
          />
          <TextInput
            label="Tags (optional)"
            value={formData.tags}
            onChange={(e) => setFormData({ ...formData, tags: e.target.value })}
            placeholder="Tags separated by space"
          />
          <TextInput
            label="Notes (optional)"
            value={formData.notes}
            onChange={(e) => setFormData({ ...formData, notes: e.target.value })}
          />
          <Button onClick={editingAssignment ? handleUpdate : handleAdd} className="w-full">
            {editingAssignment ? 'Update Assignment' : 'Add Assignment'}
          </Button>
        </div>
      </Modal>
    </div>
  );
}

export default AssignmentList;
