import { Component } from 'react';
import { createRoot } from 'react-dom/client';
import { HashRouter } from 'react-router-dom';

import App from './App';
import './index.css';

// 全局错误边界 - 捕获所有 React 渲染错误并显示
class ErrorBoundary extends Component<{ children: React.ReactNode }, { error: Error | null }> {
  constructor(props: { children: React.ReactNode }) {
    super(props);
    this.state = { error: null };
  }

  static getDerivedStateFromError(error: Error) {
    return { error };
  }

  componentDidCatch(error: Error, errorInfo: React.ErrorInfo) {
    console.error('ERROR BOUNDARY:', error, errorInfo);
  }

  render() {
    if (this.state.error) {
      return (
        <div style={{
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          justifyContent: 'center',
          height: '100vh',
          backgroundColor: '#0a0a0f',
          color: 'white',
          fontFamily: 'system-ui, sans-serif',
          padding: '20px',
        }}>
          <h1 style={{ color: '#ef4444', fontSize: '24px', marginBottom: '16px' }}>
            Application Error
          </h1>
          <div style={{
            backgroundColor: '#1a1a24',
            border: '1px solid #333',
            borderRadius: '8px',
            padding: '20px',
            maxWidth: '600px',
            width: '100%',
            wordBreak: 'break-all',
          }}>
            <pre style={{ color: '#ef4444', fontSize: '14px', whiteSpace: 'pre-wrap', margin: 0 }}>
              {this.state.error.message}
            </pre>
            {this.state.error.stack && (
              <pre style={{
                color: '#71717a',
                fontSize: '12px',
                whiteSpace: 'pre-wrap',
                marginTop: '12px',
                maxHeight: '300px',
                overflow: 'auto',
              }}>
                {this.state.error.stack}
              </pre>
            )}
          </div>
          <button
            onClick={() => this.setState({ error: null })}
            style={{
              marginTop: '16px',
              padding: '8px 16px',
              backgroundColor: '#6366f1',
              color: 'white',
              border: 'none',
              borderRadius: '6px',
              cursor: 'pointer',
              fontSize: '14px',
            }}
          >
            Retry
          </button>
        </div>
      );
    }

    return this.props.children;
  }
}

const rootElement = document.getElementById('root');
if (!rootElement) {
  document.body.innerHTML = '<div style="color:red;padding:20px;">FATAL: #root element not found</div>';
} else {
  createRoot(rootElement).render(
    <ErrorBoundary>
      <HashRouter>
        <App />
      </HashRouter>
    </ErrorBoundary>
  );
}