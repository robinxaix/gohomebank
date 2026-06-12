import { createContext, useContext, ReactNode, useState, useEffect } from 'react';

export interface BookSummary {
  title: string;
  accounts: number;
  transactions: number;
  categories: number;
  payees: number;
  tags: number;
  currencies: number;
  baseCurrency: string;
}

export interface BookProperties {
  title: string;
  baseCurrencyID: number;
  vehicleCategoryID: number;
  autoScheduleMode: number;
  autoScheduleWeekday: number;
  autoScheduleMonths: number;
  autoScheduleDays: number;
  earnByHour: number;
}

export interface BookContextType {
  bookSummary: BookSummary | null;
  isLoaded: boolean;
  isDirty: boolean;
  filePath: string;
  
  loadBook: (pathOrContent: string, filename?: string) => Promise<void>;
  saveBook: (path?: string) => Promise<void>;
  newBook: () => Promise<void>;
  closeBook: () => Promise<void>;
  getBookProperties: () => Promise<BookProperties | null>;
  setBookProperties: (props: Partial<BookProperties>) => Promise<void>;
  setFilePath: (path: string) => void;
  markDirty: () => void;
  reloadSummary: () => Promise<void>;
}

const BookContext = createContext<BookContextType | undefined>(undefined);

export function BookProvider({ children }: { children: ReactNode }) {
  const [bookSummary, setBookSummary] = useState<BookSummary | null>(null);
  const [isLoaded, setIsLoaded] = useState(false);
  const [isDirty, setIsDirty] = useState(false);
  const [filePath, setFilePathState] = useState('');

  const loadBook = async (pathOrContent: string, filename?: string) => {
    console.log('loadBook called with:', filename ? `filename: ${filename}` : `path: ${pathOrContent}`);
    try {
      let result;
      if (filename) {
        console.log('Calling LoadBookFromContent...');
        result = await (window as any)['go']['app']['BookService'].LoadBookFromContent(pathOrContent, filename);
        console.log('LoadBookFromContent result:', result);
      } else {
        console.log('Calling LoadBook...');
        result = await (window as any)['go']['app']['BookService'].LoadBook(pathOrContent);
        console.log('LoadBook result:', result);
      }
      console.log('Setting bookSummary:', result);
      setBookSummary(result as BookSummary);
      setFilePath(filename || pathOrContent);
      setIsLoaded(true);
      setIsDirty(false);
      console.log('Book state updated successfully');
    } catch (error) {
      console.error('Failed to load book:', error);
      throw error;
    }
  };

  const saveBook = async (path?: string) => {
    try {
      const savePath = path || filePath;
      if (!savePath) {
        throw new Error('No file path specified');
      }
      await (window as any)['go']['app']['BookService'].SaveBook(savePath);
      setFilePath(savePath);
      setIsDirty(false);
    } catch (error) {
      console.error('Failed to save book:', error);
      throw error;
    }
  };

  const newBook = async () => {
    try {
      const result = await (window as any)['go']['app']['BookService'].NewBook();
      setBookSummary(result as BookSummary);
      setFilePath('');
      setIsLoaded(true);
      setIsDirty(false);
    } catch (error) {
      console.error('Failed to create new book:', error);
      throw error;
    }
  };

  const closeBook = async () => {
    try {
      await (window as any)['go']['app']['BookService'].CloseBook();
      setBookSummary(null);
      setFilePath('');
      setIsLoaded(false);
      setIsDirty(false);
    } catch (error) {
      console.error('Failed to close book:', error);
      throw error;
    }
  };

  const getBookProperties = async (): Promise<BookProperties | null> => {
    try {
      const result = await (window as any)['go']['app']['BookService'].GetBookProperties();
      return result as BookProperties;
    } catch (error) {
      console.error('Failed to get book properties:', error);
      return null;
    }
  };

  const setBookProperties = async (props: Partial<BookProperties>) => {
    try {
      await (window as any)['go']['app']['BookService'].SetBookProperties(props);
      setIsDirty(true);
      if (props.title) {
        setBookSummary(prev => prev ? { ...prev, title: props.title as string } : null);
      }
    } catch (error) {
      console.error('Failed to set book properties:', error);
      throw error;
    }
  };

  const setFilePath = (path: string) => {
    setFilePathState(path);
  };

  const markDirty = () => {
    setIsDirty(true);
  };

  const reloadSummary = async () => {
    try {
      const result = await (window as any)['go']['app']['BookService'].GetBookSummary();
      setBookSummary(result as BookSummary);
    } catch (error) {
      console.error('Failed to reload summary:', error);
    }
  };

  useEffect(() => {
    const checkLoaded = async () => {
      try {
        const hasBook = await (window as any)['go']['app']['BookService'].HasBookLoaded();
        if (hasBook) {
          const result = await (window as any)['go']['app']['BookService'].GetBookSummary();
          const path = await (window as any)['go']['app']['BookService'].GetFilePath();
          const dirty = await (window as any)['go']['app']['BookService'].IsDirty();
          
          setBookSummary(result as BookSummary);
          setFilePath(path);
          setIsLoaded(true);
          setIsDirty(dirty);
        }
      } catch (error) {
        console.log('No book loaded on startup');
      }
    };
    checkLoaded();
  }, []);

  return (
    <BookContext.Provider
      value={{
        bookSummary,
        isLoaded,
        isDirty,
        filePath,
        loadBook,
        saveBook,
        newBook,
        closeBook,
        getBookProperties,
        setBookProperties,
        setFilePath,
        markDirty,
        reloadSummary,
      }}
    >
      {children}
    </BookContext.Provider>
  );
}

export function useBook() {
  const context = useContext(BookContext);
  if (context === undefined) {
    throw new Error('useBook must be used within a BookProvider');
  }
  return context;
}
