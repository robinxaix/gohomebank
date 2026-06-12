import { useEffect, useState } from 'react';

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

export default function Dashboard() {
  const [bookSummary, setBookSummary] = useState<BookSummary | null>(null);
  const [filePath, setFilePath] = useState('');
  const [isLoaded, setIsLoaded] = useState(false);
  const [isLoading, setIsLoading] = useState(true);

  // 安全获取 Go 服务，等待 Wails runtime 就绪
  const getBookService = () => {
    const w = window as any;
    if (!w.go || !w.go.app || !w.go.app.BookService) {
      console.warn('Dashboard - Wails runtime not ready yet');
      return null;
    }
    return w.go.app.BookService;
  };

  // 组件挂载时从后端获取数据
  useEffect(() => {
    const loadData = async () => {
      setIsLoading(true);
      try {
        const svc = getBookService();
        if (!svc) {
          console.warn('Dashboard - BookService not available, retrying...');
          // Wails runtime 可能还没就绪，延迟重试
          await new Promise(r => setTimeout(r, 500));
          const svc2 = getBookService();
          if (!svc2) {
            console.warn('Dashboard - BookService still not available, showing empty state');
            setIsLoading(false);
            return;
          }
          // 重试后可用，继续执行
          const hasBook = await svc2.HasBookLoaded();
          if (hasBook) {
            const summary = await svc2.GetBookSummary();
            const path = await svc2.GetFilePath();
            setBookSummary(summary as BookSummary);
            setFilePath(path);
            setIsLoaded(true);
          }
          setIsLoading(false);
          return;
        }

        console.log('Dashboard - loading data from backend...');
        
        // 检查是否有 Book 加载
        const hasBook = await svc.HasBookLoaded();
        console.log('Dashboard - HasBookLoaded:', hasBook);
        
        if (hasBook) {
          // 获取 Book 摘要
          const summary = await (window as any)['go']['app']['BookService'].GetBookSummary();
          console.log('Dashboard - GetBookSummary result:', summary);
          
          // 获取文件路径
          const path = await (window as any)['go']['app']['BookService'].GetFilePath();
          console.log('Dashboard - GetFilePath result:', path);
          
          setBookSummary(summary as BookSummary);
          setFilePath(path);
          setIsLoaded(true);
        } else {
          setBookSummary(null);
          setFilePath('');
          setIsLoaded(false);
        }
      } catch (error) {
        console.error('Dashboard - failed to load data:', error);
        setBookSummary(null);
        setFilePath('');
        setIsLoaded(false);
      } finally {
        setIsLoading(false);
      }
    };

    loadData();
  }, []);

  // 显示加载状态
  if (isLoading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '200px' }}>
        <div style={{ 
          width: '40px', 
          height: '40px', 
          border: '3px solid #333', 
          borderTopColor: '#22c55e', 
          borderRadius: '50%', 
          animation: 'spin 1s linear infinite' 
        }}></div>
        <style>{`
          @keyframes spin {
            to { transform: rotate(360deg); }
          }
        `}</style>
      </div>
    );
  }

  if (!isLoaded) {
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: '24px' }}>
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <div>
            <h2 style={{ fontSize: '24px', fontWeight: 'bold', color: 'white', margin: '0' }}>Dashboard</h2>
            <p style={{ fontSize: '14px', marginTop: '4px', color: '#a1a1aa' }}>Welcome to GoHomeBank!</p>
          </div>
        </div>
        <div style={{ borderRadius: '12px', padding: '32px', textAlign: 'center', backgroundColor: '#1a1a24', border: '1px solid #1f1f2e' }}>
          <h3 style={{ fontSize: '20px', fontWeight: '600', color: 'white', margin: '0 0 8px' }}>No Book Loaded</h3>
          <p style={{ fontSize: '14px', color: '#71717a' }}>
            Click "Open" in the top menu to load a HomeBank file, or "New" to create a new one.
          </p>
        </div>
      </div>
    );
  }

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '24px' }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <div>
          <h2 style={{ fontSize: '24px', fontWeight: 'bold', color: 'white', margin: '0' }}>Dashboard</h2>
          <p style={{ fontSize: '14px', marginTop: '4px', color: '#a1a1aa' }}>Welcome back! Here's your financial overview.</p>
        </div>
      </div>

      <div style={{ borderRadius: '12px', padding: '32px', textAlign: 'center', backgroundColor: '#1a1a24', border: '1px solid #1f1f2e' }}>
        <h3 style={{ fontSize: '20px', fontWeight: '600', color: 'white', margin: '0 0 16px' }}>Book Summary</h3>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: '16px' }}>
          <div>
            <p style={{ fontSize: '12px', fontWeight: '500', color: '#71717a', textTransform: 'uppercase', letterSpacing: '0.5px' }}>Title</p>
            <p style={{ fontSize: '18px', fontWeight: '500', color: 'white', marginTop: '4px' }}>{bookSummary?.title || 'N/A'}</p>
          </div>
          <div>
            <p style={{ fontSize: '12px', fontWeight: '500', color: '#71717a', textTransform: 'uppercase', letterSpacing: '0.5px' }}>File</p>
            <p style={{ fontSize: '18px', fontWeight: '500', color: 'white', marginTop: '4px' }}>{filePath?.split('/').pop() || 'N/A'}</p>
          </div>
          <div>
            <p style={{ fontSize: '12px', fontWeight: '500', color: '#71717a', textTransform: 'uppercase', letterSpacing: '0.5px' }}>Accounts</p>
            <p style={{ fontSize: '18px', fontWeight: '500', color: 'white', marginTop: '4px' }}>{bookSummary?.accounts || 0}</p>
          </div>
          <div>
            <p style={{ fontSize: '12px', fontWeight: '500', color: '#71717a', textTransform: 'uppercase', letterSpacing: '0.5px' }}>Transactions</p>
            <p style={{ fontSize: '18px', fontWeight: '500', color: 'white', marginTop: '4px' }}>{bookSummary?.transactions || 0}</p>
          </div>
          <div>
            <p style={{ fontSize: '12px', fontWeight: '500', color: '#71717a', textTransform: 'uppercase', letterSpacing: '0.5px' }}>Categories</p>
            <p style={{ fontSize: '18px', fontWeight: '500', color: 'white', marginTop: '4px' }}>{bookSummary?.categories || 0}</p>
          </div>
          <div>
            <p style={{ fontSize: '12px', fontWeight: '500', color: '#71717a', textTransform: 'uppercase', letterSpacing: '0.5px' }}>Currency</p>
            <p style={{ fontSize: '18px', fontWeight: '500', color: 'white', marginTop: '4px' }}>{bookSummary?.baseCurrency || 'USD'}</p>
          </div>
        </div>
      </div>
    </div>
  );
}
