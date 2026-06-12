import { useState, useEffect } from 'react';
import { Card, Button, Badge, Modal, TextInput } from '@mantine/core';
import { 
  IconPlus, 
  IconEdit, 
  IconTrash, 
  IconTag,
} from '@tabler/icons-react';

interface Tag {
  id: number;
  name: string;
  nbUse: number;
}

function TagList() {
  const [tags, setTags] = useState<Tag[]>([]);
  const [showDialog, setShowDialog] = useState(false);
  const [editingTag, setEditingTag] = useState<Tag | null>(null);
  const [formData, setFormData] = useState({ name: '' });

  useEffect(() => {
    loadTags();
  }, []);

  const loadTags = async () => {
    try {
      const result = await (window as any)['go']['app']['TagService'].GetTags();
      setTags(result as Tag[]);
    } catch (error) {
      console.error('Failed to load tags:', error);
    }
  };

  const handleAdd = async () => {
    try {
      await (window as any)['go']['app']['TagService'].AddTag(formData);
      setShowDialog(false);
      setFormData({ name: '' });
      loadTags();
    } catch (error) {
      console.error('Failed to add tag:', error);
    }
  };

  const handleUpdate = async () => {
    if (!editingTag) return;
    try {
      await (window as any)['go']['app']['TagService'].UpdateTag(editingTag.id, formData);
      setShowDialog(false);
      setEditingTag(null);
      setFormData({ name: '' });
      loadTags();
    } catch (error) {
      console.error('Failed to update tag:', error);
    }
  };

  const handleDelete = async (id: number) => {
    if (!window.confirm('Are you sure you want to delete this tag?')) return;
    try {
      await (window as any)['go']['app']['TagService'].DeleteTag(id);
      loadTags();
    } catch (error) {
      console.error('Failed to delete tag:', error);
    }
  };

  const openEditDialog = (tag: Tag) => {
    setEditingTag(tag);
    setFormData({ name: tag.name });
    setShowDialog(true);
  };

  const tagColors = ['blue', 'purple', 'pink', 'cyan', 'teal', 'orange', 'red', 'yellow'];

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold">Tags</h2>
          <p className="text-gray-400">Manage your tags for categorizing transactions</p>
        </div>
        <Button onClick={() => setShowDialog(true)}>
          <IconPlus className="w-4 h-4 mr-2" />
          Add Tag
        </Button>
      </div>

      <Card bg="dark.7" p="lg">
        <div className="flex flex-wrap gap-3">
          {tags.map((tag, index) => (
            <div 
              key={tag.id} 
              className="flex items-center gap-2 px-4 py-2 bg-dark-8 rounded-full hover:bg-dark-6 transition-colors group"
            >
              <IconTag className={`w-4 h-4 text-${tagColors[index % tagColors.length]}-400`} />
              <span className="font-medium">{tag.name}</span>
              {tag.nbUse > 0 && (
                <Badge variant="outline" size="xs" className="ml-1">
                  {tag.nbUse}
                </Badge>
              )}
              <div className="flex gap-1 ml-2 opacity-0 group-hover:opacity-100 transition-opacity">
                <button
                  onClick={() => openEditDialog(tag)}
                  className="p-1 hover:bg-dark-5 rounded text-gray-400 hover:text-indigo-400"
                  title="Edit"
                >
                  <IconEdit className="w-3 h-3" />
                </button>
                <button
                  onClick={() => handleDelete(tag.id)}
                  className="p-1 hover:bg-dark-5 rounded text-gray-400 hover:text-red-400"
                  title="Delete"
                >
                  <IconTrash className="w-3 h-3" />
                </button>
              </div>
            </div>
          ))}
          {tags.length === 0 && (
            <div className="text-center py-8 text-gray-400 w-full">
              <IconTag className="w-12 h-12 mx-auto mb-2 opacity-50" />
              <p>No tags yet</p>
            </div>
          )}
        </div>
      </Card>

      <Modal opened={showDialog} onClose={() => { setShowDialog(false); setEditingTag(null); }} title={editingTag ? 'Edit Tag' : 'Add Tag'}>
        <div className="space-y-4">
          <TextInput
            label="Name"
            value={formData.name}
            onChange={(e) => setFormData({ ...formData, name: e.target.value })}
            required
          />
          <Button onClick={editingTag ? handleUpdate : handleAdd} className="w-full">
            {editingTag ? 'Update Tag' : 'Add Tag'}
          </Button>
        </div>
      </Modal>
    </div>
  );
}

export default TagList;
