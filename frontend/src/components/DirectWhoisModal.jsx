import React, { useState } from 'react';
import { X, Search, Globe, Server, CheckCircle2, Clock, FileText } from 'lucide-react';
import { api } from '../services/api';

export default function DirectWhoisModal({ isOpen, onClose }) {
  const [domain, setDomain] = useState('');
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState(null);
  const [error, setError] = useState('');

  if (!isOpen) return null;

  const handleQuery = async (e) => {
    e.preventDefault();
    if (!domain.trim()) return;

    setLoading(true);
    setError('');
    setResult(null);

    try {
      const data = await api.queryWhois(domain.trim());
      if (data.success && data.result) {
        setResult(data.result);
      } else {
        setError(data.error || '查询失败，未能取得域名到期数据');
      }
    } catch (err) {
      setError(err.message || '查询解析超时或失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/80 backdrop-blur-sm animate-fadeIn">
      <div className="bg-slate-900 border border-slate-800 rounded-2xl w-full max-w-2xl overflow-hidden shadow-2xl flex flex-col max-h-[85vh]">
        {/* Header */}
        <div className="px-6 py-4 border-b border-slate-800 flex items-center justify-between">
          <div className="flex items-center space-x-2">
            <Search className="w-5 h-5 text-cyan-400" />
            <h3 className="font-bold text-white text-base">即时全网 WHOIS / RDAP 权威查询</h3>
          </div>
          <button onClick={onClose} className="text-slate-400 hover:text-white transition-colors">
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Input Form */}
        <div className="p-6 border-b border-slate-800 bg-slate-950/40">
          <form onSubmit={handleQuery} className="flex space-x-3">
            <div className="relative flex-1">
              <Globe className="w-4 h-4 absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
              <input
                type="text"
                placeholder="输入任意要测试查询的域名，例如: open.ai"
                value={domain}
                onChange={(e) => setDomain(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl pl-10 pr-4 py-2.5 text-sm text-white font-mono focus:outline-none focus:border-cyan-500"
              />
            </div>
            <button
              type="submit"
              disabled={loading}
              className="px-5 py-2.5 rounded-xl bg-cyan-600 hover:bg-cyan-500 text-white font-medium text-sm transition-all shadow-md shadow-cyan-600/20"
            >
              {loading ? '解析中...' : '发起查询'}
            </button>
          </form>
        </div>

        {/* Query Result */}
        <div className="p-6 overflow-y-auto flex-1 space-y-4">
          {error && (
            <div className="p-4 rounded-xl bg-rose-500/10 border border-rose-500/30 text-rose-400 text-xs">
              {error}
            </div>
          )}

          {result && (
            <div className="space-y-4">
              <div className="grid grid-cols-3 gap-3">
                <div className="p-3.5 rounded-xl bg-slate-950/80 border border-slate-800">
                  <span className="text-[11px] text-slate-400 block mb-1">到期时间 Expiration</span>
                  <span className="text-sm font-semibold font-mono text-cyan-400">
                    {result.expiration_date ? result.expiration_date.split('T')[0] : '未知'}
                  </span>
                </div>
                <div className="p-3.5 rounded-xl bg-slate-950/80 border border-slate-800">
                  <span className="text-[11px] text-slate-400 block mb-1">剩余天数 Days</span>
                  <span className="text-sm font-semibold font-mono text-emerald-400">
                    {result.days_remaining} 天
                  </span>
                </div>
                <div className="p-3.5 rounded-xl bg-slate-950/80 border border-slate-800">
                  <span className="text-[11px] text-slate-400 block mb-1">注册商 Registrar</span>
                  <span className="text-xs font-semibold text-slate-300 truncate block">
                    {result.registrar || '未知'}
                  </span>
                </div>
              </div>

              <div>
                <span className="text-xs font-semibold text-slate-400 block mb-1.5 uppercase">
                  Raw WHOIS Text
                </span>
                <pre className="p-4 rounded-xl bg-slate-950 border border-slate-800 text-xs font-mono text-slate-300 max-h-56 overflow-y-auto whitespace-pre-wrap">
                  {result.raw_text || '暂无文字响应'}
                </pre>
              </div>
            </div>
          )}

          {!result && !error && !loading && (
            <div className="py-12 text-center text-slate-500 text-sm">
              在上方输入框输入目标域名并点击“发起查询”以测试 WHOIS / RDAP 结果。
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
