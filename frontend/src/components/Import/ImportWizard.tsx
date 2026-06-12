import { useState, useRef, useCallback } from 'react';
import { Card, Button, Badge, Stepper, Alert, Table } from '@mantine/core';
import { 
  IconUpload, 
  IconFileText, 
  IconCheck, 
  IconSettings,
  IconAlertCircle,
  IconHelpCircle,
  IconEye,
} from '@tabler/icons-react';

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

interface TransactionPreview {
  date: string;
  amount: string;
  payee: string;
  memo: string;
  category?: string;
  type?: string;
  number?: string;
}

function ImportWizard() {
  const [step, setStep] = useState(1);
  const [selectedFile, setSelectedFile] = useState<string | null>(null);
  const [fileName, setFileName] = useState<string | null>(null);
  const [fileType, setFileType] = useState<string | null>(null);
  const [accountID, setAccountID] = useState<number>(0);
  const [payeeID, setPayeeID] = useState<number>(0);
  const [categoryID, setCategoryID] = useState<number>(0);
  const [importResult, setImportResult] = useState<{
    imported: number;
    skipped: number;
    errors: number;
  } | null>(null);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [payees, setPayees] = useState<Payee[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [previewData, setPreviewData] = useState<TransactionPreview[]>([]);
  const [isPreviewing, setIsPreviewing] = useState(false);
  const [fileContent, setFileContent] = useState<string | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const loadDictionaries = async () => {
    try {
      const [accs, cats, pays] = await Promise.all([
        (window as any)['go']['app']['AccountService'].GetAccounts(),
        (window as any)['go']['app']['CategoryService'].GetCategories(),
        (window as any)['go']['app']['PayeeService'].GetPayees(),
      ]);
      setAccounts(accs as Account[]);
      setCategories(cats as Category[]);
      setPayees(pays as Payee[]);
    } catch (err) {
      console.error('Failed to load dictionaries:', err);
    }
  };

  const handleFileSelect = useCallback(async (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) return;

    setFileName(file.name);
    setSelectedFile(file.name);
    setError(null);
    setPreviewData([]);
    setIsPreviewing(false);

    const reader = new FileReader();
    reader.onload = async (e) => {
      const content = e.target?.result as string;
      setFileContent(content);

      const ext = file.name.split('.').pop()?.toUpperCase();
      if (ext === 'OFX' || ext === 'QIF' || ext === 'CSV') {
        setFileType(ext);
      } else {
        try {
          const detectedType = await (window as any)['go']['app']['ImportService'].DetectFileType(file.name);
          setFileType(detectedType);
        } catch (err) {
          setError('Failed to detect file type');
          console.error('Detection error:', err);
        }
      }
    };
    reader.readAsText(file);

    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
  }, []);

  const handlePreview = async () => {
    if (!fileContent || !fileName) return;
    setError(null);
    setIsPreviewing(true);

    try {
      const transactions = await (window as any)['go']['app']['ImportService'].PreviewImportFileContent(fileContent, fileName);
      setPreviewData(transactions as TransactionPreview[]);
    } catch (err: any) {
      setError(err.message || 'Failed to preview file');
      console.error('Preview error:', err);
    }
  };

  const handleImport = async () => {
    if (!fileContent || !fileName) return;
    setError(null);

    try {
      const result = await (window as any)['go']['app']['ImportService'].ImportFileContent(
        fileContent,
        fileName,
        accountID,
        payeeID,
        categoryID
      );
      setImportResult({
        imported: result.imported,
        skipped: result.skipped,
        errors: result.errors,
      });
      setStep(4);
    } catch (err: any) {
      setError(err.message || 'Failed to import file');
      console.error('Import error:', err);
    }
  };

  const handleReset = () => {
    setStep(1);
    setSelectedFile(null);
    setFileName(null);
    setFileType(null);
    setAccountID(0);
    setPayeeID(0);
    setCategoryID(0);
    setImportResult(null);
    setError(null);
    setPreviewData([]);
    setIsPreviewing(false);
    setFileContent(null);
  };

  const getFileTypeColor = () => {
    switch (fileType) {
      case 'OFX': return 'green';
      case 'QIF': return 'blue';
      case 'CSV': return 'orange';
      default: return 'gray';
    }
  };

  const formatAmount = (amount: string) => {
    const num = parseFloat(amount);
    if (isNaN(num)) return amount;
    return num.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  };

  return (
    <div className="space-y-6">
      <input
        ref={fileInputRef}
        type="file"
        accept=".ofx,.qif,.csv"
        onChange={handleFileSelect}
        className="hidden"
      />

      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold">Import Transactions</h2>
          <p className="text-gray-400">Import financial data from OFX, QIF, or CSV files</p>
        </div>
      </div>

      <Stepper active={step} onStepClick={setStep}>
        <Stepper.Step label="Select File" description="Choose your file">
          <IconFileText className="w-5 h-5" />
        </Stepper.Step>
        <Stepper.Step label="Options" description="Configure import">
          <IconSettings className="w-5 h-5" />
        </Stepper.Step>
        <Stepper.Step label="Review" description="Preview and import">
          <IconEye className="w-5 h-5" />
        </Stepper.Step>
        <Stepper.Step label="Complete" description="Import finished">
          <IconCheck className="w-5 h-5" />
        </Stepper.Step>
      </Stepper>

      <Card bg="dark.7" p="lg">
        {step === 1 && (
          <div className="space-y-6">
            <div className="text-center py-8">
              <div 
                className="w-20 h-20 mx-auto rounded-full bg-indigo-500/20 flex items-center justify-center mb-4"
              >
                <IconUpload className="w-10 h-10 text-indigo-400" />
              </div>
              <h3 className="text-xl font-semibold mb-2">Select a File</h3>
              <p className="text-gray-400">Choose OFX, QIF, or CSV file to import</p>
            </div>

            <Button onClick={() => fileInputRef.current?.click()} className="w-full py-8" style={{ backgroundColor: 'transparent', border: '2px dashed #3f3f5a' }}>
              <IconUpload className="w-8 h-8 mx-auto mb-3 text-gray-400" />
              <p className="text-gray-300">Click to browse files</p>
              <p className="text-sm text-gray-500 mt-1">Supported: OFX, QIF, CSV</p>
            </Button>

            {selectedFile && (
              <div className="bg-dark-8 rounded-lg p-4 flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className="w-10 h-10 rounded-lg bg-indigo-500/20 flex items-center justify-center">
                    <IconFileText className="w-5 h-5 text-indigo-400" />
                  </div>
                  <div>
                    <p className="font-medium text-white">{fileName}</p>
                    <p className="text-sm text-gray-400">
                      Detected type: <Badge color={getFileTypeColor()}>{fileType}</Badge>
                    </p>
                  </div>
                </div>
                <Button 
                  variant="outline" 
                  size="sm" 
                  onClick={() => {
                    setSelectedFile(null);
                    setFileName(null);
                    setFileType(null);
                    setPreviewData([]);
                    setIsPreviewing(false);
                    setFileContent(null);
                  }}
                >
                  Remove
                </Button>
              </div>
            )}

            {selectedFile && !isPreviewing && (
              <Button onClick={handlePreview} variant="outline" className="w-full">
                <IconEye className="w-4 h-4 mr-2" />
                Preview Transactions
              </Button>
            )}

            {isPreviewing && previewData.length > 0 && (
              <div className="bg-dark-8 rounded-lg p-4">
                <h4 className="font-medium text-white mb-3 flex items-center gap-2">
                  <IconEye className="w-4 h-4" />
                  Preview ({previewData.length} transactions)
                </h4>
                <div className="overflow-x-auto">
                  <Table>
                    <thead>
                      <tr>
                        <th className="text-left text-gray-400 text-sm">Date</th>
                        <th className="text-left text-gray-400 text-sm">Payee</th>
                        <th className="text-left text-gray-400 text-sm">Category</th>
                        <th className="text-left text-gray-400 text-sm">Memo</th>
                        <th className="text-right text-gray-400 text-sm">Amount</th>
                      </tr>
                    </thead>
                    <tbody>
                      {previewData.slice(0, 50).map((txn, index) => (
                        <tr key={index} className="border-t border-dark-6">
                          <td className="text-white text-sm">{txn.date}</td>
                          <td className="text-white text-sm">{txn.payee || '-'}</td>
                          <td className="text-gray-400 text-sm">{txn.category || '-'}</td>
                          <td className="text-gray-400 text-sm">{txn.memo || '-'}</td>
                          <td className={`text-right text-sm font-medium ${parseFloat(txn.amount) >= 0 ? 'text-green-400' : 'text-red-400'}`}>
                            {formatAmount(txn.amount)}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </Table>
                  {previewData.length > 50 && (
                    <p className="text-sm text-gray-500 mt-2">
                      Showing first 50 of {previewData.length} transactions
                    </p>
                  )}
                </div>
              </div>
            )}

            {error && (
              <Alert color="red" icon={<IconAlertCircle className="w-5 h-5" />}>
                {error}
              </Alert>
            )}

            <div className="flex justify-end">
              <Button 
                onClick={() => {
                  loadDictionaries();
                  setStep(2);
                }}
                disabled={!selectedFile}
              >
                Next
              </Button>
            </div>
          </div>
        )}

        {step === 2 && (
          <div className="space-y-6">
            <h3 className="text-xl font-semibold">Import Options</h3>
            
            <div>
              <label className="text-sm font-medium text-gray-400 mb-2 block">Default Account</label>
              <select
                value={accountID}
                onChange={(e) => setAccountID(parseInt(e.target.value))}
                className="w-full px-3 py-2 bg-dark-8 border border-dark-6 rounded-lg text-white"
              >
                <option value="0">Select an account</option>
                {accounts.map((acc) => (
                  <option key={acc.id} value={acc.id}>{acc.name}</option>
                ))}
              </select>
              <p className="text-xs text-gray-500 mt-1">
                Transactions without an account will be assigned to this account
              </p>
            </div>

            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className="text-sm font-medium text-gray-400 mb-2 block">Default Payee</label>
                <select
                  value={payeeID}
                  onChange={(e) => setPayeeID(parseInt(e.target.value))}
                  className="w-full px-3 py-2 bg-dark-8 border border-dark-6 rounded-lg text-white"
                >
                  <option value="0">No default payee</option>
                  {payees.map((pay) => (
                    <option key={pay.id} value={pay.id}>{pay.name}</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="text-sm font-medium text-gray-400 mb-2 block">Default Category</label>
                <select
                  value={categoryID}
                  onChange={(e) => setCategoryID(parseInt(e.target.value))}
                  className="w-full px-3 py-2 bg-dark-8 border border-dark-6 rounded-lg text-white"
                >
                  <option value="0">No default category</option>
                  {categories.map((cat) => (
                    <option key={cat.id} value={cat.id}>{cat.name}</option>
                  ))}
                </select>
              </div>
            </div>

            <div className="flex justify-between">
              <Button variant="outline" onClick={() => setStep(1)}>Back</Button>
              <Button onClick={() => setStep(3)}>Next</Button>
            </div>
          </div>
        )}

        {step === 3 && (
          <div className="space-y-6">
            <h3 className="text-xl font-semibold">Review Import</h3>
            
            <div className="bg-dark-8 rounded-lg p-4 space-y-3">
              <div className="flex justify-between">
                <span className="text-gray-400">File:</span>
                <span className="text-white">{fileName}</span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-400">File Type:</span>
                <Badge color={getFileTypeColor()}>{fileType}</Badge>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-400">Default Account:</span>
                <span className="text-white">
                  {accounts.find((a) => a.id === accountID)?.name || 'None'}
                </span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-400">Default Payee:</span>
                <span className="text-white">
                  {payees.find((p) => p.id === payeeID)?.name || 'None'}
                </span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-400">Default Category:</span>
                <span className="text-white">
                  {categories.find((c) => c.id === categoryID)?.name || 'None'}
                </span>
              </div>
              {previewData.length > 0 && (
                <div className="pt-3 border-t border-dark-6">
                  <div className="flex justify-between">
                    <span className="text-gray-400">Transactions to import:</span>
                    <span className="text-white font-medium">{previewData.length}</span>
                  </div>
                </div>
              )}
            </div>

            {previewData.length > 0 && (
              <div className="bg-dark-8 rounded-lg p-4">
                <h4 className="font-medium text-white mb-3 flex items-center gap-2">
                  <IconEye className="w-4 h-4" />
                  Preview (First 10 transactions)
                </h4>
                <div className="overflow-x-auto">
                  <Table>
                    <thead>
                      <tr>
                        <th className="text-left text-gray-400 text-sm">Date</th>
                        <th className="text-left text-gray-400 text-sm">Payee</th>
                        <th className="text-right text-gray-400 text-sm">Amount</th>
                      </tr>
                    </thead>
                    <tbody>
                      {previewData.slice(0, 10).map((txn, index) => (
                        <tr key={index} className="border-t border-dark-6">
                          <td className="text-white text-sm">{txn.date}</td>
                          <td className="text-white text-sm">{txn.payee || '-'}</td>
                          <td className={`text-right text-sm font-medium ${parseFloat(txn.amount) >= 0 ? 'text-green-400' : 'text-red-400'}`}>
                            {formatAmount(txn.amount)}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </Table>
                </div>
              </div>
            )}

            <Alert color="yellow" icon={<IconHelpCircle className="w-5 h-5" />}>
              Please review the import settings carefully. Once imported, transactions can be edited or deleted individually.
            </Alert>

            {error && (
              <Alert color="red" icon={<IconAlertCircle className="w-5 h-5" />}>
                {error}
              </Alert>
            )}

            <div className="flex justify-between">
              <Button variant="outline" onClick={() => setStep(2)}>Back</Button>
              <Button onClick={handleImport} className="bg-green-500 hover:bg-green-600">
                Import Transactions
              </Button>
            </div>
          </div>
        )}

        {step === 4 && importResult && (
          <div className="space-y-6">
            <div className="text-center py-8">
              <div 
                className="w-20 h-20 mx-auto rounded-full bg-green-500/20 flex items-center justify-center mb-4"
              >
                <IconCheck className="w-10 h-10 text-green-400" />
              </div>
              <h3 className="text-xl font-semibold mb-2">Import Complete</h3>
              <p className="text-gray-400">Your transactions have been imported successfully</p>
            </div>

            <div className="grid grid-cols-3 gap-4">
              <Card bg="dark.8" p="4" className="text-center">
                <p className="text-3xl font-bold text-green-400">{importResult.imported}</p>
                <p className="text-sm text-gray-400 mt-1">Imported</p>
              </Card>
              <Card bg="dark.8" p="4" className="text-center">
                <p className="text-3xl font-bold text-yellow-400">{importResult.skipped}</p>
                <p className="text-sm text-gray-400 mt-1">Skipped</p>
              </Card>
              <Card bg="dark.8" p="4" className="text-center">
                <p className="text-3xl font-bold text-red-400">{importResult.errors}</p>
                <p className="text-sm text-gray-400 mt-1">Errors</p>
              </Card>
            </div>

            {importResult.errors > 0 && (
              <Alert color="yellow" icon={<IconAlertCircle className="w-5 h-5" />}>
                Some transactions failed to import. Please check the file format and try again.
              </Alert>
            )}

            <div className="flex justify-end">
              <Button onClick={handleReset}>Import Another File</Button>
            </div>
          </div>
        )}
      </Card>
    </div>
  );
}

export default ImportWizard;