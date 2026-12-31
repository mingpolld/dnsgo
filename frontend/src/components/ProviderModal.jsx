import React, { useState, useEffect } from 'react';
import { X, Server, Link, Globe } from 'lucide-react';

export default function ProviderModal({ isOpen, provider, onClose, onSave }) {
  const [category, setCategory] = useState('dns'); // 'dns' or 'cdn'
  const [accountName, setAccountName] = useState('');
  const [loginUrl, setLoginUrl] = useState('');
  const [enabled, setEnabled] = useState(true);
  const [remark, setRemark] = useState('');

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    if (provider) {
      setCategory(provider.category || 'dns');
      setAccountName(provider.account_name || '');
      setLoginUrl(provider.login_url || '');
      setEnabled(provider.enabled ?? true);
      setRemark(provider.remark || '');
    } else {
      setCategory('dns');
      setAccountName('');
      setLoginUrl('');
      setEnabled(true);
      setRemark('');
    }
  }, [provider, isOpen]);

  if (!isOpen) return null;

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!accountName.trim()) {
      setError('请输入服务商/账号名称');
      return;
    }

    setLoading(true);
    setError('');

    try {
      await onSave({
        category,
        account_name: accountName.trim(),
        login_url: loginUrl.trim(),
        enabled,
        remark: remark.trim(),
      });
      onClose();
    } catch (err) {
      setError(err.response?.data?.error || '保存服务商失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/80 backdrop-blur-sm animate-fadeIn">
      <div className="bg-slate-900 border border-slate-800 rounded-2xl w-full max-w-md overflow-hidden shadow-2xl">
        {/* Header */}
        <div className="px-6 py-4 border-b border-slate-800 flex items-center justify-between">
          <div className="flex items-center space-x-2">
            <Server className="w-5 h-5 text-emerald-400" />
            <h3 className="font-bold text-white text-base">
              {provider ? '编辑服务商配置' : '添加自定义 DNS / CDN 服务商'}
            </h3>
          </div>
          <button onClick={onClose} className="text-slate-400 hover:text-white transition-colors">
            <X className="w-5 h-5" />
          </button>
        </div>

        {error && (
          <div className="mx-6 mt-3 p-3 rounded-xl bg-rose-500/10 border border-rose-500/30 text-rose-400 text-xs">
            {error}
          </div>
        )}

        {/* Form Body */}
        <form onSubmit={handleSubmit} className="p-6 space-y-4">
          {/* Category Switcher */}
          <div>
            <label className="block text-xs font-medium text-slate-300 mb-1">服务商类型 Category *</label>
            <div className="grid grid-cols-2 gap-2 bg-slate-950 p-1 rounded-xl border border-slate-800">
              <button
                type="button"
                onClick={() => setCategory('dns')}
                className={`py-1.5 rounded-lg text-xs font-medium transition-all ${
                  category === 'dns' ? 'bg-emerald-600 text-white shadow' : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                DNS 解析服务商
              </button>
              <button
                type="button"
                onClick={() => setCategory('cdn')}
                className={`py-1.5 rounded-lg text-xs font-medium transition-all ${
                  category === 'cdn' ? 'bg-emerald-600 text-white shadow' : 'text-slate-400 hover:text-slate-200'
                }`}
              >
                CDN 加速服务商
              </button>
            </div>
          </div>

          {/* Account Name */}
          <div>
            <label className="block text-xs font-medium text-slate-300 mb-1">服务商 / 账号名称 *</label>
            <input
              type="text"
              placeholder={category === 'dns' ? '例如: 阿里云 DNS 控制台 / Cloudflare 主账号' : '例如: 腾讯云 CDN / Cloudflare CDN'}
              value={accountName}
              onChange={(e) => setAccountName(e.target.value)}
              required
              className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white focus:outline-none focus:border-emerald-500"
            />
          </div>

          {/* Login URL */}
          <div>
            <label className="block text-xs font-medium text-slate-300 mb-1">服务商登录 / 管理网址 (Login URL)</label>
            <div className="relative">
              <Link className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
              <input
                type="url"
                placeholder="例如: https://dns.console.aliyun.com 或 https://dash.cloudflare.com"
                value={loginUrl}
                onChange={(e) => setLoginUrl(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl pl-9 pr-3.5 py-2 text-sm text-white font-mono focus:outline-none focus:border-emerald-500"
              />
            </div>
          </div>

          {/* Enabled Switch */}
          <div className="flex items-center justify-between pt-1">
            <label className="flex items-center space-x-2 cursor-pointer">
              <input
                type="checkbox"
                checked={enabled}
                onChange={(e) => setEnabled(e.target.checked)}
                className="w-4 h-4 rounded bg-slate-950 border-slate-800 text-emerald-600 focus:ring-0"
              />
              <span className="text-xs text-slate-300">启用该服务商配置</span>
            </label>
          </div>

          {/* Remark */}
          <div>
            <label className="block text-xs font-medium text-slate-300 mb-1">备注 Remark</label>
            <input
              type="text"
              placeholder="例如: 用于企业主站静态域名解析与 CDN 缓存清空"
              value={remark}
              onChange={(e) => setRemark(e.target.value)}
              className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white focus:outline-none focus:border-emerald-500"
            />
          </div>

          <div className="pt-2 flex justify-end space-x-3">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 rounded-xl text-xs font-medium text-slate-400 hover:text-white hover:bg-slate-800"
            >
              取消
            </button>
            <button
              type="submit"
              disabled={loading}
              className="px-4 py-2 rounded-xl text-xs font-medium bg-emerald-600 hover:bg-emerald-500 text-white transition-all shadow-md shadow-emerald-600/20"
            >
              {loading ? '保存中...' : '保存配置'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
