import React, { useState } from 'react';
import { ShieldCheck, Search, RefreshCw, Clock, AlertOctagon, AlertTriangle, CheckCircle2 } from 'lucide-react';

export default function SslCertsPage({
  domains = [],
  domainCategories = [],
  onCheckCert,
  onRunCertCheckAll,
}) {
  const [searchTerm, setSearchTerm] = useState('');
  const [selectedCategory, setSelectedCategory] = useState('');
  const [selectedCertStatus, setSelectedCertStatus] = useState('');
  const [checkingAll, setCheckingAll] = useState(false);

  const enabledCategoryNames = new Set(
    (domainCategories || []).filter((c) => c.enable_cert_check).map((c) => c.name)
  );

  // Only show domains whose business category has SSL cert monitoring enabled
  const monitoredDomains = (domains || []).filter(
    (d) =>
      enabledCategoryNames.has(d.domain_category) &&
      d.health_status !== 'unregistered'
  );

  const filtered = monitoredDomains
    .filter((d) => {
      const matchSearch =
        !searchTerm ||
        d.domain_name.toLowerCase().includes(searchTerm.toLowerCase()) ||
        (d.cert_issuer && d.cert_issuer.toLowerCase().includes(searchTerm.toLowerCase()));
      const matchCat = !selectedCategory || d.domain_category === selectedCategory;
      const matchStatus = !selectedCertStatus || (d.cert_status || 'unchecked') === selectedCertStatus;
      return matchSearch && matchCat && matchStatus;
    })
    .sort((a, b) => {
      const priority = { expired: 0, expiring_soon: 1, check_failed: 2, unchecked: 3, normal: 4 };
      const pA = priority[a.cert_status || 'unchecked'] ?? 3;
      const pB = priority[b.cert_status || 'unchecked'] ?? 3;
      if (pA !== pB) return pA - pB;
      return (a.cert_days_remaining ?? 9999) - (b.cert_days_remaining ?? 9999);
    });

  const stats = {
    total: monitoredDomains.length,
    normal: monitoredDomains.filter((d) => d.cert_status === 'normal').length,
    expiring: monitoredDomains.filter((d) => d.cert_status === 'expiring_soon').length,
    expired: monitoredDomains.filter((d) => d.cert_status === 'expired').length,
  };

  const handleRunAll = async () => {
    setCheckingAll(true);
    try {
      await onRunCertCheckAll();
    } finally {
      setCheckingAll(false);
    }
  };

  const getCertBadge = (status, days) => {
    if (status === 'normal') {
      return (
        <span className="inline-flex items-center space-x-1 px-2.5 py-1 rounded-full text-xs font-medium bg-emerald-500/10 text-emerald-400 border border-emerald-500/30">
          <CheckCircle2 className="w-3.5 h-3.5" />
          <span>正常 ({days}天)</span>
        </span>
      );
    }
    if (status === 'expiring_soon') {
      return (
        <span className="inline-flex items-center space-x-1 px-2.5 py-1 rounded-full text-xs font-medium bg-amber-500/10 text-amber-400 border border-amber-500/30">
          <Clock className="w-3.5 h-3.5" />
          <span>即将到期 ({days}天)</span>
        </span>
      );
    }
    if (status === 'expired') {
      return (
        <span className="inline-flex items-center space-x-1 px-2.5 py-1 rounded-full text-xs font-medium bg-rose-500/10 text-rose-400 border border-rose-500/30">
          <AlertOctagon className="w-3.5 h-3.5" />
          <span>已过期 ({Math.abs(days)}天)</span>
        </span>
      );
    }
    if (status === 'check_failed') {
      return (
        <span className="inline-flex items-center space-x-1 px-2.5 py-1 rounded-full text-xs font-medium bg-slate-700 text-slate-300 border border-slate-600">
          <AlertTriangle className="w-3.5 h-3.5" />
          <span>检测失败</span>
        </span>
      );
    }
    return (
      <span className="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-medium bg-slate-800 text-slate-400 border border-slate-700">
        待检测
      </span>
    );
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="glass-panel p-6 rounded-2xl flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div>
          <h2 className="text-xl font-bold text-white tracking-wide flex items-center space-x-2">
            <ShieldCheck className="w-5 h-5 text-emerald-400" />
            <span>域名证书到期监控 SSL Certificates</span>
          </h2>
          <p className="text-xs text-slate-400 mt-1">
            仅监控在「域名分类管理」中开启了 SSL 证书监控的活跃域名，采用轻量级 TLS 握手探测，自动规避 CDN WAF 拦截。
          </p>
        </div>
        <button
          onClick={handleRunAll}
          disabled={checkingAll || monitoredDomains.length === 0}
          className="flex items-center space-x-2 px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-medium transition-all shadow-lg shadow-emerald-600/20 disabled:opacity-50 shrink-0"
        >
          <RefreshCw className={`w-3.5 h-3.5 ${checkingAll ? 'animate-spin' : ''}`} />
          <span>{checkingAll ? '正在触发...' : '立即全量检测证书'}</span>
        </button>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
        <div className="glass-card p-4 rounded-2xl border border-slate-800">
          <div className="text-xs text-slate-400">监控中域名</div>
          <div className="text-2xl font-bold font-mono text-white mt-1">{stats.total}</div>
        </div>
        <div className="glass-card p-4 rounded-2xl border border-emerald-500/20">
          <div className="text-xs text-emerald-400">证书正常</div>
          <div className="text-2xl font-bold font-mono text-emerald-400 mt-1">{stats.normal}</div>
        </div>
        <div className="glass-card p-4 rounded-2xl border border-amber-500/20">
          <div className="text-xs text-amber-400">即将到期 (14天内)</div>
          <div className="text-2xl font-bold font-mono text-amber-400 mt-1">{stats.expiring}</div>
        </div>
        <div className="glass-card p-4 rounded-2xl border border-rose-500/20">
          <div className="text-xs text-rose-400">已过期</div>
          <div className="text-2xl font-bold font-mono text-rose-400 mt-1">{stats.expired}</div>
        </div>
      </div>

      {/* Filter Bar */}
      <div className="flex flex-wrap items-center gap-2.5">
        <div className="relative flex-1 min-w-[200px] max-w-xs">
          <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
          <input
            type="text"
            placeholder="搜索域名或颁发机构..."
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            className="w-full bg-slate-900/90 border border-slate-700/80 rounded-xl pl-9 pr-3 py-2 text-xs text-white focus:outline-none focus:border-emerald-500"
          />
        </div>
        <select
          value={selectedCategory}
          onChange={(e) => setSelectedCategory(e.target.value)}
          className="bg-slate-900/90 border border-slate-700/80 rounded-xl px-3 py-2 text-xs text-slate-300 focus:outline-none focus:border-emerald-500"
        >
          <option value="">全部已开启分类</option>
          {Array.from(enabledCategoryNames).map((name) => (
            <option key={name} value={name}>
              {name}
            </option>
          ))}
        </select>
        <select
          value={selectedCertStatus}
          onChange={(e) => setSelectedCertStatus(e.target.value)}
          className="bg-slate-900/90 border border-slate-700/80 rounded-xl px-3 py-2 text-xs text-slate-300 focus:outline-none focus:border-emerald-500"
        >
          <option value="">全部证书状态</option>
          <option value="normal">正常</option>
          <option value="expiring_soon">即将到期</option>
          <option value="expired">已过期</option>
          <option value="unchecked">待检测</option>
          <option value="check_failed">检测失败</option>
        </select>
      </div>

      {/* Table */}
      <div className="glass-panel rounded-2xl border border-slate-800/80 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left border-collapse text-sm">
            <thead>
              <tr className="bg-slate-900/80 border-b border-slate-800 text-slate-400 font-medium text-xs uppercase tracking-wider">
                <th className="py-3.5 px-4">域名 Domain</th>
                <th className="py-3.5 px-4">一级/二级节点</th>
                <th className="py-3.5 px-4">业务域名分类</th>
                <th className="py-3.5 px-4">证书状态</th>
                <th className="py-3.5 px-4">证书到期时间</th>
                <th className="py-3.5 px-4">颁发机构 Issuer</th>
                <th className="py-3.5 px-4 text-right">操作</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {filtered.length === 0 ? (
                <tr>
                  <td colSpan={7} className="py-12 text-center text-slate-500 text-xs">
                    {monitoredDomains.length === 0
                      ? '暂无开启 SSL 证书监控的域名，请先前往「域名分类管理」为目标分类开启证书监控。'
                      : '暂无匹配的证书记录'}
                  </td>
                </tr>
              ) : (
                filtered.map((domain) => (
                  <tr key={domain.id} className="hover:bg-slate-800/40 transition-colors text-slate-300">
                    <td className="py-3.5 px-4 font-mono font-bold text-blue-400 text-sm">
                      {domain.domain_name}
                    </td>
                    <td className="py-3.5 px-4 text-xs">
                      <span className="px-2.5 py-0.5 rounded-md bg-slate-800 text-slate-300 border border-slate-700">
                        {domain.group_name || '默认分组'}
                      </span>
                    </td>
                    <td className="py-3.5 px-4 text-xs">
                      <span className="px-2.5 py-0.5 rounded-md bg-indigo-500/10 text-indigo-300 border border-indigo-500/20">
                        {domain.domain_category}
                      </span>
                    </td>
                    <td className="py-3.5 px-4">
                      {getCertBadge(domain.cert_status, domain.cert_days_remaining)}
                    </td>
                    <td className="py-3.5 px-4 font-mono text-xs text-slate-300">
                      {domain.cert_expiry_date ? domain.cert_expiry_date.split('T')[0] : '未检测'}
                    </td>
                    <td className="py-3.5 px-4 text-xs text-slate-400">
                      {domain.cert_issuer || '-'}
                    </td>
                    <td className="py-3.5 px-4 text-right">
                      <button
                        onClick={() => onCheckCert && onCheckCert(domain)}
                        className="inline-flex items-center space-x-1 px-2.5 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-emerald-400 text-xs transition-colors"
                      >
                        <ShieldCheck className="w-3.5 h-3.5" />
                        <span>检测</span>
                      </button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
