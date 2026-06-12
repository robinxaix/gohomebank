import { useState } from 'react';
import { Button, Card } from '@mantine/core';

export default function TestFileSelect() {
  const [selectedFile, setSelectedFile] = useState<string>('');
  const [fileContent, setFileContent] = useState<string>('');

  const handleFileChange = async (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (file) {
      setSelectedFile(file.name);
      
      const reader = new FileReader();
      reader.onload = (e) => {
        setFileContent(e.target?.result as string);
      };
      reader.readAsText(file);
    }
  };

  return (
    <Card bg="dark.7" p="lg">
      <h3 className="text-lg font-semibold mb-4">Test File Selection</h3>
      
      <input
        type="file"
        id="file-input"
        onChange={handleFileChange}
        accept=".xhb,.ofx,.qif,.csv"
        className="hidden"
      />
      
      <Button
        onClick={() => document.getElementById('file-input')?.click()}
        className="mb-4"
      >
        Select File
      </Button>
      
      {selectedFile && (
        <div className="space-y-4">
          <p className="text-sm text-gray-400">Selected: {selectedFile}</p>
          
          <div className="bg-dark-8 rounded-lg p-4 max-h-60 overflow-auto">
            <pre className="text-xs text-gray-300 whitespace-pre-wrap">{fileContent}</pre>
          </div>
        </div>
      )}
    </Card>
  );
}