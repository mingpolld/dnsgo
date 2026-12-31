import React from 'react';
import { AlertTriangle, RefreshCw } from 'lucide-react';

export default class ErrorBoundary extends React.Component {
  constructor(props) {
    super(props);
    this.state = { hasError: false, error: null };
  }

  static getDerivedStateFromError(error) {
    return { hasError: true, error };
  }

  componentDidCatch(error, errorInfo) {
    console.error('Uncaught React Error:', error, errorInfo);
  }

  render() {
    if (this.state.hasError) {
      const err = this.state.error;
      return (
        <div className="min-h-screen bg-slate-950 flex flex-col items-center justify-center p-6 text-center">
          <div className="w-16 h-16 rounded-2xl bg-rose-500/10 text-rose-400 border border-rose-500/20 flex items-center justify-center mb-4">
            <AlertTriangle className="w-8 h-8 animate-pulse" />
          </div>
          <h2 className="text-xl font-bold text-white mb-2">组件渲染遇到异常</h2>
          <p className="text-xs text-rose-400 font-mono max-w-lg mb-4 leading-relaxed bg-rose-500/10 p-3 rounded-xl border border-rose-500/20">
            {err?.message || '组件渲染过程中发生了意外错误。'}
          </p>
          {err?.stack && (
            <pre className="text-[10px] text-slate-400 font-mono bg-slate-900 p-4 rounded-xl border border-slate-800 max-w-2xl max-h-48 overflow-auto text-left mb-6 w-full leading-normal whitespace-pre-wrap">
              {err.stack}
            </pre>
          )}
          <div className="flex items-center space-x-3">
            <button
              onClick={() => {
                this.setState({ hasError: false, error: null });
                window.location.hash = 'dashboard';
              }}
              className="flex items-center space-x-2 px-5 py-2.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs font-medium transition-all cursor-pointer border border-slate-700"
            >
              <span>重置并返回首页</span>
            </button>
            <button
              onClick={() => window.location.reload()}
              className="flex items-center space-x-2 px-5 py-2.5 rounded-xl bg-blue-600 hover:bg-blue-500 text-white text-xs font-medium transition-all shadow-lg shadow-blue-600/20 cursor-pointer"
            >
              <RefreshCw className="w-4 h-4" />
              <span>刷新页面重试</span>
            </button>
          </div>
        </div>
      );
    }
    return this.props.children;
  }
}
