import React, { useState, useEffect } from 'react';
import { X, Edit3, Layers, AlertCircle } from 'lucide-react';

export default function EditDomainModal({ isOpen, domain, providers, groupStats, domainCategories = [], onClose, onSave }) {
  const [parentCat, setParentCat] = useState('');
  const [subCat, setSubCat] = useState('全量节点');
  const [remark, setRemark] = useState('');
  const [usage, setUsage] = useState('');
  const [cdnConfig, setCdnConfig] = useState('');
  const [originRedirect, setOriginRedirect] = useState('');
  const [dnsProviderId, setDnsProviderId] = useState('');
  const [cdnProviderId, setCdnProviderId] = useState('');
  const [useStatus, setUseStatus] = useState('active');

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    if (domain) {
      const groupStr = domain.group_name || '';
      const parts = groupStr.split('/');
      const pName = parts[0] || (groupStats && groupStats[0]?.parent_name) || '';
      const sName = parts[1] || '全量节点';

      setParentCat(pName);
      setSubCat(sName);
      setUseStatus(domain.use_status || 'active');
      setRemark(domain.remark || '');
      setUsage(domain.domain_category || '未分类');
      setCdnConfig(domain.cdn_config || '');
      setOriginRedirect(domain.origin_redirect || '');
      setDnsProviderId(domain.dns_provider_id ? String(domain.dns_provider_id) : '');
      setCdnProviderId(domain.cdn_provider_id ? String(domain.cdn_provider_id) : '');
    }
  }, [domain, isOpen, groupStats]);

  if (!isOpen || !domain) return null;

  const dnsProviders = (providers || []).filter((p) => p.category === 'dns');
  const cdnProviders = (providers || []).filter((p) => p.category === 'cdn');

  // Build dynamic list of parent categories including current domain's parent category
  const allParentNames = Array.from(
    new Set([
      ...(groupStats || []).map((g) => g.parent_name),
      ...(parentCat ? [parentCat] : []),
    ])
  ).filter(Boolean);

  const currentParentGroup = (groupStats || []).find((g) => g.parent_name === parentCat);
  const rawSubList = (currentParentGroup?.sub_categories || []).map((s) => s.sub_name);
  const allSubNames = Array.from(new Set([...rawSubList, ...(subCat ? [subCat] : [])])).filter(
    (name) => name !== '全量节点'
  );

  const buildGroupName = (parent, sub) => {
    if (!parent) return '';
    if (!sub || sub === '全量节点') return parent;
    return `${parent}/${sub}`;
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!parentCat) {
      setError('请选择业务分类！如果分类不存在，请先前往「业务分类管理」中添加。');
      return;
    }
    setLoading(true);
    setError('');

    try {
      await onSave(domain.id, {
        group_name: buildGroupName(parentCat, subCat),
        use_status: useStatus,
        domain_category: usage || '未分类',
        remark: remark.trim(),
        usage: usage.trim(),
        cdn_config: cdnConfig.trim(),
        origin_redirect: originRedirect.trim(),
        dns_provider_id: dnsProviderId ? parseInt(dnsProviderId) : 0,
        cdn_provider_id: cdnProviderId ? parseInt(cdnProviderId) : 0,
      });
      onClose();
    } catch (err) {
      setError(err.response?.data?.error || '保存域名配置失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/80 backdrop-blur-sm animate-fadeIn">
      <div className="bg-slate-900 border border-slate-800 rounded-2xl w-full max-w-lg overflow-hidden shadow-2xl">
        {/* Modal Header */}
        <div className="px-6 py-4 border-b border-slate-800 flex items-center justify-between">
          <div className="flex items-center space-x-2">
            <Edit3 className="w-5 h-5 text-amber-400" />
            <h3 className="font-bold text-white text-base font-mono">
              编辑域名配置: {domain.domain_name}
            </h3>
          </div>
          <button onClick={onClose} className="text-slate-400 hover:text-white transition-colors">
            <X className="w-5 h-5" />
          </button>
        </div>

        {error && (
          <div className="mx-6 mt-3 p-3 rounded-xl bg-rose-500/10 border border-rose-500/30 text-rose-400 text-xs flex items-center space-x-2">
            <AlertCircle className="w-4 h-4 shrink-0" />
            <span>{error}</span>
          </div>
        )}

        {/* Form Body */}
        <form onSubmit={handleSubmit} className="p-6 space-y-4">
          {/* Domain Use Status Selector */}
          <div>
            <label className="block text-xs font-medium text-slate-300 mb-1.5">域名运行状态</label>
            <div className="flex items-center space-x-3">
              <button
                type="button"
                onClick={() => setUseStatus('active')}
                className={`flex-1 py-1.5 px-3 rounded-xl text-xs font-medium border transition-all flex items-center justify-center space-x-1.5 ${
                  useStatus === 'active'
                    ? 'bg-emerald-500/15 text-emerald-400 border-emerald-500/40 shadow-sm'
                    : 'bg-slate-950 text-slate-400 border-slate-800 hover:bg-slate-900'
                }`}
              >
                <span className="w-2 h-2 rounded-full bg-emerald-400"></span>
                <span>使用中 (Active)</span>
              </button>
              <button
                type="button"
                onClick={() => setUseStatus('blocked')}
                className={`flex-1 py-1.5 px-3 rounded-xl text-xs font-medium border transition-all flex items-center justify-center space-x-1.5 ${
                  useStatus === 'blocked'
                    ? 'bg-rose-500/15 text-rose-400 border-rose-500/40 shadow-sm'
                    : 'bg-slate-950 text-slate-400 border-slate-800 hover:bg-slate-900'
                }`}
              >
                <span className="w-2 h-2 rounded-full bg-rose-400"></span>
                <span>屏蔽 (Blocked)</span>
              </button>
            </div>
          </div>
          {/* 2-Level Category Selectors */}
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1 flex items-center justify-between">
                <span>一级业务分类 *</span>
                <Layers className="w-3 h-3 text-amber-400" />
              </label>
              <select
                value={parentCat}
                onChange={(e) => {
                  setParentCat(e.target.value);
                  setSubCat('全量节点');
                }}
                required
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-amber-500"
              >
                {allParentNames.map((name) => (
                  <option key={name} value={name}>
                    {name}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1">二级子分类</label>
              <select
                value={subCat}
                onChange={(e) => setSubCat(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-amber-500"
              >
                <option value="全量节点">全量节点 (默认通用)</option>
                {allSubNames.map((name) => (
                  <option key={name} value={name}>
                    {name}
                  </option>
                ))}
              </select>
            </div>
          </div>

          {/* Provider Accounts Selection */}
          <div className="grid grid-cols-2 gap-3 pt-1">
            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1">关联 DNS 解析服务商账号</label>
              <select
                value={dnsProviderId}
                onChange={(e) => setDnsProviderId(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-amber-500"
              >
                <option value="">不指定 DNS 账号</option>
                {dnsProviders.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.account_name}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1">关联 CDN 加速服务商账号</label>
              <select
                value={cdnProviderId}
                onChange={(e) => setCdnProviderId(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-amber-500"
              >
                <option value="">不指定 CDN 账号</option>
                {cdnProviders.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.account_name}
                  </option>
                ))}
              </select>
            </div>
          </div>

          {/* Domain Purpose, CDN Config & Origin Redirect */}
          <div className="space-y-3">
            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1">域名用途 Purpose</label>
              <select
                value={usage || '未分类'}
                onChange={(e) => setUsage(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-amber-500"
              >
                <option value="未分类">未分类</option>
                {domainCategories.map((cat) => (
                  <option key={cat.id} value={cat.name}>
                    {cat.name}
                  </option>
                ))}
              </select>
            </div>

            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1">CDN配置/解析 Resolution</label>
              <input
                type="text"
                placeholder="例如: CNAME 智能解析"
                value={cdnConfig}
                onChange={(e) => setCdnConfig(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-amber-500"
              />
            </div>

            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1">回源/跳转 Origin/Redirect</label>
              <input
                type="text"
                placeholder="例如: 回源 1.2.3.4 / 301跳转"
                value={originRedirect}
                onChange={(e) => setOriginRedirect(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-amber-500"
              />
            </div>
          </div>

          <div>
            <label className="block text-xs font-medium text-slate-300 mb-1">备注 Remark</label>
            <input
              type="text"
              placeholder="例如: 核心业务 API 统一入口"
              value={remark}
              onChange={(e) => setRemark(e.target.value)}
              className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white focus:outline-none focus:border-amber-500"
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
              className="px-4 py-2 rounded-xl text-xs font-medium bg-amber-600 hover:bg-amber-500 text-white transition-all shadow-md shadow-amber-600/20 disabled:opacity-50"
            >
              {loading ? '保存中...' : '保存更改'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
