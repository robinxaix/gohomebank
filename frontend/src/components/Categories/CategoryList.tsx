import { useState, useEffect } from 'react';
import { Card, Button, Badge, Modal, TextInput, Select } from '@mantine/core';
import { 
  IconPlus, 
  IconEdit, 
  IconTrash, 
  IconChevronRight, 
  IconChevronDown,
  IconFolder,
  IconFolderOpen,
} from '@tabler/icons-react';

interface Category {
  id: number;
  name: string;
  parentID: number;
  flags: number;
  nbUse: number;
  budgets?: Record<number, string>;
  children?: Category[];
}

interface BudgetFormData {
  categoryID: number;
  month: number;
  amount: string;
}

function CategoryList() {
  const [categories, setCategories] = useState<Category[]>([]);
  const [expandedCategories, setExpandedCategories] = useState<Set<number>>(new Set());
  const [showDialog, setShowDialog] = useState(false);
  const [editingCategory, setEditingCategory] = useState<Category | null>(null);
  const [formData, setFormData] = useState({ name: '', parentID: 0 });
  const [showBudgetDialog, setShowBudgetDialog] = useState(false);
  const [budgetFormData, setBudgetFormData] = useState<BudgetFormData>({ categoryID: 0, month: 0, amount: '' });

  useEffect(() => {
    loadCategories();
  }, []);

  const loadCategories = async () => {
    try {
      const result = await (window as any)['go']['app']['CategoryService'].GetCategories();
      const catList = result as Category[];
      const tree = buildTree(catList);
      setCategories(tree);
    } catch (error) {
      console.error('Failed to load categories:', error);
    }
  };

  const buildTree = (categories: Category[]): Category[] => {
    const map = new Map<number, Category>();
    const roots: Category[] = [];

    categories.forEach(cat => {
      map.set(cat.id, { ...cat, children: [] });
    });

    categories.forEach(cat => {
      const node = map.get(cat.id)!;
      if (cat.parentID === 0) {
        roots.push(node);
      } else {
        const parent = map.get(cat.parentID);
        if (parent) {
          parent.children = parent.children || [];
          parent.children.push(node);
        }
      }
    });

    return roots;
  };

  const handleAdd = async () => {
    try {
      await (window as any)['go']['app']['CategoryService'].AddCategory(formData);
      setShowDialog(false);
      setFormData({ name: '', parentID: 0 });
      loadCategories();
    } catch (error) {
      console.error('Failed to add category:', error);
    }
  };

  const handleUpdate = async () => {
    if (!editingCategory) return;
    try {
      await (window as any)['go']['app']['CategoryService'].UpdateCategory(editingCategory.id, formData);
      setShowDialog(false);
      setEditingCategory(null);
      setFormData({ name: '', parentID: 0 });
      loadCategories();
    } catch (error) {
      console.error('Failed to update category:', error);
    }
  };

  const handleDelete = async (id: number) => {
    if (!window.confirm('Are you sure you want to delete this category?')) return;
    try {
      await (window as any)['go']['app']['CategoryService'].DeleteCategory(id);
      loadCategories();
    } catch (error) {
      console.error('Failed to delete category:', error);
    }
  };

  const handleSetBudget = async () => {
    try {
      await (window as any)['go']['app']['CategoryService'].SetCategoryBudget(
        budgetFormData.categoryID,
        budgetFormData.month,
        budgetFormData.amount
      );
      setShowBudgetDialog(false);
      setBudgetFormData({ categoryID: 0, month: 0, amount: '' });
      loadCategories();
    } catch (error) {
      console.error('Failed to set budget:', error);
    }
  };

  const toggleExpand = (id: number) => {
    const newExpanded = new Set(expandedCategories);
    if (newExpanded.has(id)) {
      newExpanded.delete(id);
    } else {
      newExpanded.add(id);
    }
    setExpandedCategories(newExpanded);
  };

  const openBudgetDialog = (categoryID: number) => {
    setBudgetFormData({ categoryID, month: new Date().getMonth(), amount: '' });
    setShowBudgetDialog(true);
  };

  const renderCategoryTree = (items: Category[], level: number = 0) => {
    return items.map((category) => (
      <div key={category.id}>
        <div 
          className="flex items-center justify-between py-2 px-3 rounded hover:bg-dark-6 cursor-pointer"
          style={{ paddingLeft: `${level * 20 + 12}px` }}
        >
          <div className="flex items-center gap-3">
            {category.children && category.children.length > 0 && (
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  toggleExpand(category.id);
                }}
                className="p-1 hover:bg-dark-5 rounded"
              >
                {expandedCategories.has(category.id) ? (
                  <IconChevronDown className="w-4 h-4 text-gray-400" />
                ) : (
                  <IconChevronRight className="w-4 h-4 text-gray-400" />
                )}
              </button>
            )}
            {!category.children || category.children.length === 0 ? (
              <IconFolder className="w-4 h-4 text-yellow-500" />
            ) : expandedCategories.has(category.id) ? (
              <IconFolderOpen className="w-4 h-4 text-yellow-500" />
            ) : (
              <IconFolder className="w-4 h-4 text-yellow-500" />
            )}
            <span className="font-medium">{category.name}</span>
            {category.nbUse > 0 && (
              <Badge variant="outline" size="xs" color="gray">
                {category.nbUse}
              </Badge>
            )}
          </div>
          <div className="flex gap-1">
            <button
              onClick={(e) => {
                e.stopPropagation();
                openBudgetDialog(category.id);
              }}
              className="p-1.5 hover:bg-dark-5 rounded text-gray-400 hover:text-indigo-400"
              title="Set Budget"
            >
              <IconEdit className="w-3.5 h-3.5" />
            </button>
            <button
              onClick={(e) => {
                e.stopPropagation();
                handleDelete(category.id);
              }}
              className="p-1.5 hover:bg-dark-5 rounded text-gray-400 hover:text-red-400"
              title="Delete"
            >
              <IconTrash className="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
        {category.children && category.children.length > 0 && expandedCategories.has(category.id) && (
          <div>{renderCategoryTree(category.children, level + 1)}</div>
        )}
      </div>
    ));
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold">Categories</h2>
          <p className="text-gray-400">Manage categories with tree structure and budgets</p>
        </div>
        <Button onClick={() => setShowDialog(true)}>
          <IconPlus className="w-4 h-4 mr-2" />
          Add Category
        </Button>
      </div>

      <Card bg="dark.7" p="lg">
        <div className="space-y-1">
          {categories.length === 0 ? (
            <div className="text-center py-8 text-gray-400">
              <IconFolder className="w-12 h-12 mx-auto mb-2 opacity-50" />
              <p>No categories yet</p>
            </div>
          ) : (
            renderCategoryTree(categories)
          )}
        </div>
      </Card>

      <Modal opened={showDialog} onClose={() => { setShowDialog(false); setEditingCategory(null); }} title={editingCategory ? 'Edit Category' : 'Add Category'}>
        <div className="space-y-4">
          <TextInput
            label="Name"
            value={formData.name}
            onChange={(e) => setFormData({ ...formData, name: e.target.value })}
            required
          />
          <Select
            label="Parent Category"
            data={[
              { value: '0', label: '(None)' },
              ...categories.flatMap(c => [{ value: String(c.id), label: c.name }])
            ]}
            value={String(formData.parentID)}
            onChange={(value) => setFormData({ ...formData, parentID: parseInt(value || '0') })}
          />
          <Button onClick={editingCategory ? handleUpdate : handleAdd} className="w-full">
            {editingCategory ? 'Update Category' : 'Add Category'}
          </Button>
        </div>
      </Modal>

      <Modal opened={showBudgetDialog} onClose={() => setShowBudgetDialog(false)} title="Set Budget">
        <div className="space-y-4">
          <Select
            label="Month"
            data={[
              { value: '0', label: 'January' },
              { value: '1', label: 'February' },
              { value: '2', label: 'March' },
              { value: '3', label: 'April' },
              { value: '4', label: 'May' },
              { value: '5', label: 'June' },
              { value: '6', label: 'July' },
              { value: '7', label: 'August' },
              { value: '8', label: 'September' },
              { value: '9', label: 'October' },
              { value: '10', label: 'November' },
              { value: '11', label: 'December' },
            ]}
            value={String(budgetFormData.month)}
            onChange={(value) => setBudgetFormData({ ...budgetFormData, month: parseInt(value || '0') })}
          />
          <TextInput
            label="Budget Amount"
            value={budgetFormData.amount}
            onChange={(e) => setBudgetFormData({ ...budgetFormData, amount: e.target.value })}
            placeholder="e.g., 1000.00"
          />
          <Button onClick={handleSetBudget} className="w-full">
            Set Budget
          </Button>
        </div>
      </Modal>
    </div>
  );
}

export default CategoryList;
