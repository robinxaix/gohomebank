import { useRef, useCallback } from 'react';
import {
  IconFilePlus,
  IconFolderOpen,
  IconDownload,
  IconUpload,
  IconX,
} from '@tabler/icons-react';
import { useBook } from '../lib/book';

interface FileMenuProps {
  onOpen: () => void;
}

export default function FileMenu({ onOpen }: FileMenuProps) {
  const { isLoaded, isDirty, filePath, loadBook, saveBook, newBook, closeBook, setFilePath } = useBook();
  const openFileInputRef = useRef<HTMLInputElement>(null);

  const handleNew = async () => {
    if (isDirty && isLoaded) {
      if (!window.confirm('You have unsaved changes. Are you sure you want to create a new book?')) {
        return;
      }
    }
    await newBook();
    onOpen();
  };

  const handleFileSelect = useCallback(async (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) {
      console.log('No file selected');
      return;
    }

    console.log('File selected:', file.name);
    const reader = new FileReader();
    reader.onload = async (e) => {
      const content = e.target?.result as string;
      console.log('File content length:', content?.length);
      try {
        await loadBook(content, file.name);
        console.log('Book loaded successfully');
        onOpen();
      } catch (error) {
        console.error('Error loading book:', error);
      }
    };
    reader.onerror = (error) => {
      console.error('FileReader error:', error);
    };
    reader.readAsText(file);
    
    if (openFileInputRef.current) {
      openFileInputRef.current.value = '';
    }
  }, [loadBook, onOpen]);

  const handleOpen = () => {
    if (isDirty && isLoaded) {
      if (!window.confirm('You have unsaved changes. Are you sure you want to open another file?')) {
        return;
      }
    }
    openFileInputRef.current?.click();
  };

  const handleSave = async () => {
    if (!isLoaded) return;
    
    if (!filePath) {
      await handleSaveAs();
      return;
    }
    
    await saveBook(filePath);
  };

  const handleSaveAs = async () => {
    if (!isLoaded) return;
    
    const content = await (window as any)['go']['app']['BookService'].SaveBookToString();
    const blob = new Blob([content], { type: 'application/xml' });
    const url = URL.createObjectURL(blob);
    
    const a = document.createElement('a');
    a.href = url;
    a.download = filePath?.split('/').pop() || 'my-finances.xhb';
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
    
    const newPath = `download://${a.download}`;
    setFilePath(newPath);
  };

  const handleClose = async () => {
    if (isDirty && isLoaded) {
      if (!window.confirm('You have unsaved changes. Are you sure you want to close?')) {
        return;
      }
    }
    await closeBook();
    onOpen();
  };

  const getFileName = () => {
    if (!filePath) return '(New Book)';
    const parts = filePath.split('/');
    return parts[parts.length - 1];
  };

  return (
    <div className="flex items-center gap-2">
      <input
        ref={openFileInputRef}
        type="file"
        accept=".xhb"
        onChange={handleFileSelect}
        className="hidden"
      />

      <button
        onClick={handleNew}
        className="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium transition-all duration-200"
        style={{
          backgroundColor: 'transparent',
          border: '1px solid #1f1f2e',
          color: '#a1a1aa',
        }}
        onMouseEnter={(e) => {
          e.currentTarget.style.backgroundColor = '#22222e';
          e.currentTarget.style.borderColor = '#6366f1';
        }}
        onMouseLeave={(e) => {
          e.currentTarget.style.backgroundColor = 'transparent';
          e.currentTarget.style.borderColor = '#1f1f2e';
        }}
      >
        <IconFilePlus className="w-4 h-4" />
        New
      </button>

      <button
        onClick={handleOpen}
        className="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium transition-all duration-200"
        style={{
          backgroundColor: 'transparent',
          border: '1px solid #1f1f2e',
          color: '#a1a1aa',
        }}
        onMouseEnter={(e) => {
          e.currentTarget.style.backgroundColor = '#22222e';
          e.currentTarget.style.borderColor = '#6366f1';
        }}
        onMouseLeave={(e) => {
          e.currentTarget.style.backgroundColor = 'transparent';
          e.currentTarget.style.borderColor = '#1f1f2e';
        }}
      >
        <IconFolderOpen className="w-4 h-4" />
        Open
      </button>

      <button
        onClick={handleSave}
        disabled={!isLoaded}
        className="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium transition-all duration-200"
        style={{
          backgroundColor: isDirty && isLoaded ? '#6366f1' : 'transparent',
          border: isDirty && isLoaded ? '1px solid #818cf8' : '1px solid #1f1f2e',
          color: isDirty && isLoaded ? 'white' : '#71717a',
          opacity: isLoaded ? 1 : 0.5,
          cursor: isLoaded ? 'pointer' : 'not-allowed',
        }}
        onMouseEnter={(e) => {
          if (isLoaded) {
            e.currentTarget.style.backgroundColor = isDirty ? '#818cf8' : '#22222e';
          }
        }}
        onMouseLeave={(e) => {
          if (isLoaded) {
            e.currentTarget.style.backgroundColor = isDirty ? '#6366f1' : 'transparent';
          }
        }}
      >
        <IconDownload className="w-4 h-4" />
        Save
      </button>

      <button
        onClick={handleSaveAs}
        disabled={!isLoaded}
        className="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium transition-all duration-200"
        style={{
          backgroundColor: 'transparent',
          border: '1px solid #1f1f2e',
          color: isLoaded ? '#a1a1aa' : '#71717a',
          opacity: isLoaded ? 1 : 0.5,
          cursor: isLoaded ? 'pointer' : 'not-allowed',
        }}
        onMouseEnter={(e) => {
          if (isLoaded) {
            e.currentTarget.style.backgroundColor = '#22222e';
            e.currentTarget.style.borderColor = '#6366f1';
          }
        }}
        onMouseLeave={(e) => {
          if (isLoaded) {
            e.currentTarget.style.backgroundColor = 'transparent';
            e.currentTarget.style.borderColor = '#1f1f2e';
          }
        }}
      >
        <IconUpload className="w-4 h-4" />
        Save As
      </button>

      <button
        onClick={handleClose}
        disabled={!isLoaded}
        className="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium transition-all duration-200"
        style={{
          backgroundColor: 'transparent',
          border: '1px solid #1f1f2e',
          color: isLoaded ? '#ef4444' : '#71717a',
          opacity: isLoaded ? 1 : 0.5,
          cursor: isLoaded ? 'pointer' : 'not-allowed',
        }}
        onMouseEnter={(e) => {
          if (isLoaded) {
            e.currentTarget.style.backgroundColor = 'rgba(239, 68, 68, 0.1)';
            e.currentTarget.style.borderColor = '#ef4444';
          }
        }}
        onMouseLeave={(e) => {
          if (isLoaded) {
            e.currentTarget.style.backgroundColor = 'transparent';
            e.currentTarget.style.borderColor = '#1f1f2e';
          }
        }}
      >
        <IconX className="w-4 h-4" />
        Close
      </button>

      <div className="ml-4 flex items-center gap-2 px-3 py-2 rounded-lg" style={{ backgroundColor: '#1a1a24' }}>
        <div className="w-2 h-2 rounded-full" style={{ backgroundColor: isLoaded ? '#22c55e' : '#71717a' }}></div>
        <span className="text-sm" style={{ color: '#a1a1aa' }}>
          {getFileName()}
          {isDirty && isLoaded && <span className="ml-2" style={{ color: '#f59e0b' }}>*</span>}
        </span>
      </div>
    </div>
  );
}