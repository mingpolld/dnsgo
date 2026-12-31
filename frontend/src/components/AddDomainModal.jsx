import React, { useState, useEffect } from 'react';
import { X, Plus, FileText, Globe, Layers, AlertCircle, FileSpreadsheet, Download, Upload } from 'lucide-react';

export default function AddDomainModal({
  isOpen,
  onClose,
  providers,
  groupStats,
  domainCategories = [],
  onSingleAdd,
  onBatchAdd,
  onExcelImport,
  onDownloadTemplate,
}) {
  const [tab, setTab] = useState('single'); // 'single', 'batch', 'excel'

  // Single form
  const [domainName, setDomainName] = useState('');
  const [parentCat, setParentCat] = useState('');
  const [subCat, setSubCat] = useState('全量节点');
  const [useStatus, setUseStatus] = useState('active');
  const [remark, setRemark] = useState('');
  const [usage, setUsage] = useState('');
  const [cdnConfig, setCdnConfig] = useState('');
  const [originRedirect, setOriginRedirect] = useState('');
  const [dnsProviderId, setDnsProviderId] = useState('');
  const [cdnProviderId, setCdnProviderId] = useState('');

  // Batch text form
  const [batchText, setBatchText] = useState('');
  const [batchParentCat, setBatchParentCat] = useState('');
  const [batchSubCat, setBatchSubCat] = useState('全量节点');
  const [batchUseStatus, setBatchUseStatus] = useState('active');
  const [batchUsage, setBatchUsage] = useState('');
  const [batchCdnConfig, setBatchCdnConfig] = useState('');
  const [batchOriginRedirect, setBatchOriginRedirect] = useState('');
  const [batchRemark, setBatchRemark] = useState('');

  // Excel import form
  const [excelFile, setExcelFile] = useState(null);
  const [excelParentCat, setExcelParentCat] = useState('');
  const [excelSubCat, setExcelSubCat] = useState('全量节点');

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Initialize selected parent category from props
  useEffect(() => {
    if (groupStats && groupStats.length > 0) {
      if (!parentCat) setParentCat(groupStats[0].parent_name);
      if (!batchParentCat) setBatchParentCat(groupStats[0].parent_name);
      if (!excelParentCat) setExcelParentCat(groupStats[0].parent_name);
    }
  }, [groupStats]);

  if (!isOpen) return null;

  const dnsProviders = (providers || []).filter((p) => p.category === 'dns');
  const cdnProviders = (providers || []).filter((p) => p.category === 'cdn');

  // Build dynamic list of parent categories including current selections
  const allParentNames = Array.from(
    new Set([
      ...(groupStats || []).map((g) => g.parent_name),
      ...(parentCat ? [parentCat] : []),
      ...(batchParentCat ? [batchParentCat] : []),
    ])
  ).filter(Boolean);

  // Sub-categories for single form
  const currentParentGroup = (groupStats || []).find((g) => g.parent_name === parentCat);
  const rawSubList = (currentParentGroup?.sub_categories || []).map((s) => s.sub_name);
  const allSubNames = Array.from(new Set([...rawSubList, ...(subCat ? [subCat] : [])])).filter(
    (name) => name !== '全量节点'
  );

  // Sub-categories for batch text form
  const currentBatchParentGroup = (groupStats || []).find((g) => g.parent_name === batchParentCat);
  const rawBatchSubList = (currentBatchParentGroup?.sub_categories || []).map((s) => s.sub_name);
  const allBatchSubNames = Array.from(new Set([...rawBatchSubList, ...(batchSubCat ? [batchSubCat] : [])])).filter(
    (name) => name !== '全量节点'
  );

  // Sub-categories for excel form
  const currentExcelParentGroup = (groupStats || []).find((g) => g.parent_name === excelParentCat);
  const rawExcelSubList = (currentExcelParentGroup?.sub_categories || []).map((s) => s.sub_name);
  const allExcelSubNames = Array.from(new Set([...rawExcelSubList, ...(excelSubCat ? [excelSubCat] : [])])).filter(
    (name) => name !== '全量节点'
  );

  const buildGroupName = (parent, sub) => {
    if (!parent) return '';
    if (!sub || sub === '全量节点') return parent;
    return `${parent}/${sub}`;
  };

  const handleSingleSubmit = async (e) => {
    e.preventDefault();
    if (!domainName.trim()) {
      setError('请输入有效的域名地址');
      return;
    }
    if (!parentCat) {
      setError('请选择业务分类！如果分类不存在，请先前往「业务分类管理」中添加。');
      return;
    }
    setLoading(true);
    setError('');
    try {
      await onSingleAdd({
        domain_name: domainName.trim(),
        group_name: buildGroupName(parentCat, subCat),
        use_status: useStatus,
        remark: remark.trim(),
        domain_category: usage || '未分类',
        usage: '',
        cdn_config: cdnConfig.trim(),
        origin_redirect: originRedirect.trim(),
        dns_provider_id: dnsProviderId ? parseInt(dnsProviderId) : null,
        cdn_provider_id: cdnProviderId ? parseInt(cdnProviderId) : null,
      });
      setDomainName('');
      setRemark('');
      setUsage('');
      setCdnConfig('');
      setOriginRedirect('');
      setUseStatus('active');
      onClose();
    } catch (err) {
      setError(err.response?.data?.error || '添加失败');
    } finally {
      setLoading(false);
    }
  };

  const handleBatchSubmit = async (e) => {
    e.preventDefault();
    if (!batchText.trim()) {
      setError('请输入包含域名的文本内容');
      return;
    }
    if (!batchParentCat) {
      setError('请选择目标业务分类！');
      return;
    }
    setLoading(true);
    setError('');
    try {
      await onBatchAdd({
        content: batchText,
        group_name: buildGroupName(batchParentCat, batchSubCat),
        use_status: batchUseStatus,
        domain_category: batchUsage || '未分类',
        usage: '',
        cdn_config: batchCdnConfig.trim(),
        origin_redirect: batchOriginRedirect.trim(),
        remark: batchRemark.trim(),
        dns_provider_id: dnsProviderId ? parseInt(dnsProviderId) : null,
        cdn_provider_id: cdnProviderId ? parseInt(cdnProviderId) : null,
      });
      setBatchText('');
      setBatchUsage('');
      setBatchCdnConfig('');
      setBatchOriginRedirect('');
      setBatchRemark('');
      setBatchUseStatus('active');
      onClose();
    } catch (err) {
      setError(err.response?.data?.error || '批量导入失败');
    } finally {
      setLoading(false);
    }
  };

  const handleExcelSubmit = async (e) => {
    e.preventDefault();
    if (!excelFile) {
      setError('请先选择要上传的 Excel 文件 (.xlsx 或 .xls)');
      return;
    }

    setLoading(true);
    setError('');

    try {
      const formData = new FormData();
      formData.append('file', excelFile);

      await onExcelImport(formData);
      setExcelFile(null);
      onClose();
    } catch (err) {
      setError(err.response?.data?.error || 'Excel 导入失败，请检查文件格式');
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
            <Globe className="w-5 h-5 text-blue-400" />
            <h3 className="font-bold text-white text-base">添加 / 批量导入域名到监控库</h3>
          </div>
          <button onClick={onClose} className="text-slate-400 hover:text-white transition-colors">
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Tab Switcher */}
        <div className="flex border-b border-slate-800 bg-slate-900/50 p-1 mx-6 mt-4 rounded-xl border">
          <button
            onClick={() => { setTab('single'); setError(''); }}
            className={`flex-1 py-1.5 text-xs font-medium rounded-lg flex items-center justify-center space-x-1.5 transition-all ${
              tab === 'single' ? 'bg-blue-600 text-white shadow' : 'text-slate-400 hover:text-slate-200'
            }`}
          >
            <Plus className="w-3.5 h-3.5" />
            <span>单条录入</span>
          </button>
          <button
            onClick={() => { setTab('batch'); setError(''); }}
            className={`flex-1 py-1.5 text-xs font-medium rounded-lg flex items-center justify-center space-x-1.5 transition-all ${
              tab === 'batch' ? 'bg-blue-600 text-white shadow' : 'text-slate-400 hover:text-slate-200'
            }`}
          >
            <FileText className="w-3.5 h-3.5" />
            <span>文本批量</span>
          </button>
          <button
            onClick={() => { setTab('excel'); setError(''); }}
            className={`flex-1 py-1.5 text-xs font-medium rounded-lg flex items-center justify-center space-x-1.5 transition-all ${
              tab === 'excel' ? 'bg-emerald-600 text-white shadow' : 'text-slate-400 hover:text-slate-200'
            }`}
          >
            <FileSpreadsheet className="w-3.5 h-3.5" />
            <span>Excel 导入</span>
          </button>
        </div>

        {error && (
          <div className="mx-6 mt-3 p-3 rounded-xl bg-rose-500/10 border border-rose-500/30 text-rose-400 text-xs flex items-center space-x-2">
            <AlertCircle className="w-4 h-4 shrink-0" />
            <span>{error}</span>
          </div>
        )}

        {/* Form Body */}
        {tab === 'single' && (
          <form onSubmit={handleSingleSubmit} className="p-6 space-y-4">
            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1">域名地址 Domain Name *</label>
              <input
                type="text"
                placeholder="例如: example.com"
                value={domainName}
                onChange={(e) => setDomainName(e.target.value)}
                required
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white focus:outline-none focus:border-blue-500 font-mono"
              />
            </div>

            {/* Domain Use Status selector */}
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
                  <Layers className="w-3 h-3 text-blue-400" />
                </label>
                <select
                  value={parentCat}
                  onChange={(e) => {
                    setParentCat(e.target.value);
                    setSubCat('全量节点');
                  }}
                  required
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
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
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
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
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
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
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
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
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1">域名用途 Purpose</label>
                <select
                  value={usage || '未分类'}
                  onChange={(e) => setUsage(e.target.value)}
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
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
                <label className="block text-xs font-medium text-slate-300 mb-1">CDN配置/解析</label>
                <input
                  type="text"
                  placeholder="例如: CNAME 智能解析"
                  value={cdnConfig}
                  onChange={(e) => setCdnConfig(e.target.value)}
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1">回源/跳转</label>
                <input
                  type="text"
                  placeholder="例如: 回源 1.2.3.4"
                  value={originRedirect}
                  onChange={(e) => setOriginRedirect(e.target.value)}
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
                />
              </div>
            </div>

            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1">备注 Remark</label>
              <input
                type="text"
                placeholder="例如: 官方主入口"
                value={remark}
                onChange={(e) => setRemark(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white focus:outline-none focus:border-blue-500"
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
                className="px-4 py-2 rounded-xl text-xs font-medium bg-blue-600 hover:bg-blue-500 text-white transition-all shadow-md shadow-blue-600/20 disabled:opacity-50"
              >
                {loading ? '添加中...' : '确认添加'}
              </button>
            </div>
          </form>
        )}

        {tab === 'batch' && (
          <form onSubmit={handleBatchSubmit} className="p-6 space-y-4">
            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1">
                域名列表 (每行一个域名) *
              </label>
              <textarea
                rows={6}
                placeholder={`example.com\ngoogle.com\n# 井号开头的行会被自动忽略`}
                value={batchText}
                onChange={(e) => setBatchText(e.target.value)}
                required
                className="w-full bg-slate-950 border border-slate-800 rounded-xl p-3 text-xs text-white focus:outline-none focus:border-blue-500 font-mono leading-relaxed resize-none"
              />
            </div>

            {/* Batch Domain Use Status selector */}
            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1.5">默认域名运行状态</label>
              <div className="flex items-center space-x-3">
                <button
                  type="button"
                  onClick={() => setBatchUseStatus('active')}
                  className={`flex-1 py-1.5 px-3 rounded-xl text-xs font-medium border transition-all flex items-center justify-center space-x-1.5 ${
                    batchUseStatus === 'active'
                      ? 'bg-emerald-500/15 text-emerald-400 border-emerald-500/40 shadow-sm'
                      : 'bg-slate-950 text-slate-400 border-slate-800 hover:bg-slate-900'
                  }`}
                >
                  <span className="w-2 h-2 rounded-full bg-emerald-400"></span>
                  <span>使用中 (Active)</span>
                </button>
                <button
                  type="button"
                  onClick={() => setBatchUseStatus('blocked')}
                  className={`flex-1 py-1.5 px-3 rounded-xl text-xs font-medium border transition-all flex items-center justify-center space-x-1.5 ${
                    batchUseStatus === 'blocked'
                      ? 'bg-rose-500/15 text-rose-400 border-rose-500/40 shadow-sm'
                      : 'bg-slate-950 text-slate-400 border-slate-800 hover:bg-slate-900'
                  }`}
                >
                  <span className="w-2 h-2 rounded-full bg-rose-400"></span>
                  <span>屏蔽 (Blocked)</span>
                </button>
              </div>
            </div>

            {/* 2-Level Category Selectors for Batch Form */}
            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1 flex items-center justify-between">
                  <span>目标一级业务分类 *</span>
                  <Layers className="w-3 h-3 text-blue-400" />
                </label>
                <select
                  value={batchParentCat}
                  onChange={(e) => {
                    setBatchParentCat(e.target.value);
                    setBatchSubCat('全量节点');
                  }}
                  required
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
                >
                  {allParentNames.map((name) => (
                    <option key={name} value={name}>
                      {name}
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1">目标二级子分类</label>
                <select
                  value={batchSubCat}
                  onChange={(e) => setBatchSubCat(e.target.value)}
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
                >
                  <option value="全量节点">全量节点 (默认通用)</option>
                  {allBatchSubNames.map((name) => (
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
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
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
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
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
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1">域名用途 Purpose</label>
                <select
                  value={batchUsage || '未分类'}
                  onChange={(e) => setBatchUsage(e.target.value)}
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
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
                  value={batchCdnConfig}
                  onChange={(e) => setBatchCdnConfig(e.target.value)}
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1">回源/跳转 Origin/Redirect</label>
                <input
                  type="text"
                  placeholder="例如: 回源 1.2.3.4"
                  value={batchOriginRedirect}
                  onChange={(e) => setBatchOriginRedirect(e.target.value)}
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white focus:outline-none focus:border-blue-500"
                />
              </div>
            </div>

            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1">备注 Remark</label>
              <input
                type="text"
                placeholder="例如: 批量导入统一备注"
                value={batchRemark}
                onChange={(e) => setBatchRemark(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white focus:outline-none focus:border-blue-500"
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
                className="px-4 py-2 rounded-xl text-xs font-medium bg-blue-600 hover:bg-blue-500 text-white transition-all shadow-md shadow-blue-600/20 disabled:opacity-50"
              >
                {loading ? '导入中...' : '确认批量导入'}
              </button>
            </div>
          </form>
        )}

        {tab === 'excel' && (
          <form onSubmit={handleExcelSubmit} className="p-6 space-y-4">
            {/* File Upload Zone & Template Download */}
            <div>
              <div className="flex items-center justify-between mb-1.5">
                <label className="block text-xs font-medium text-slate-300">
                  选择 Excel 文件 (.xlsx / .xls) *
                </label>
                {onDownloadTemplate && (
                  <button
                    type="button"
                    onClick={onDownloadTemplate}
                    className="inline-flex items-center space-x-1 text-xs text-emerald-400 hover:text-emerald-300 font-medium transition-colors"
                  >
                    <Download className="w-3.5 h-3.5" />
                    <span>下载导入模板.xlsx</span>
                  </button>
                )}
              </div>

              <div className="relative border-2 border-dashed border-slate-700 hover:border-emerald-500/80 rounded-xl p-4 bg-slate-950/60 text-center transition-all">
                <input
                  type="file"
                  accept=".xlsx, .xls"
                  onChange={(e) => {
                    if (e.target.files && e.target.files[0]) {
                      setExcelFile(e.target.files[0]);
                      setError('');
                    }
                  }}
                  className="absolute inset-0 opacity-0 cursor-pointer w-full h-full"
                />
                <div className="flex flex-col items-center justify-center space-y-1.5">
                  <div className="w-10 h-10 rounded-full bg-emerald-500/10 border border-emerald-500/30 flex items-center justify-center text-emerald-400">
                    {excelFile ? <FileSpreadsheet className="w-5 h-5" /> : <Upload className="w-5 h-5" />}
                  </div>
                  {excelFile ? (
                    <div>
                      <p className="text-xs font-semibold text-emerald-400">{excelFile.name}</p>
                      <p className="text-[10px] text-slate-400">
                        {(excelFile.size / 1024).toFixed(1)} KB - 点击可更文件
                      </p>
                    </div>
                  ) : (
                    <div>
                      <p className="text-xs text-slate-300">拖拽 Excel 文件到此处，或<span className="text-emerald-400 font-medium ml-1">点击选择文件</span></p>
                      <p className="text-[10px] text-slate-500 mt-0.5">支持标准的 .xlsx / .xls 格式</p>
                    </div>
                  )}
                </div>
              </div>

              {/* Warning note for Excel formatting */}
              <div className="mt-2.5 p-3 rounded-lg bg-amber-500/10 border border-amber-500/20 flex items-start space-x-2">
                <div className="text-amber-400 mt-0.5 shrink-0">
                  <svg className="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                  </svg>
                </div>
                <div className="text-[11px] text-amber-200/90 leading-relaxed">
                  <strong className="font-semibold text-amber-400">导入前温馨提示：</strong>
                  为了保证能被系统快速、顺利地解析，请在上传前<strong className="text-amber-400">务必清除表格内的所有多余格式</strong>（例如：文字颜色、背景高亮、合并的单元格等），建议保存为纯文本无格式数据的 Excel。
                </div>
              </div>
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
                disabled={loading || !excelFile}
                className="px-4 py-2 rounded-xl text-xs font-medium bg-emerald-600 hover:bg-emerald-500 text-white transition-all shadow-md shadow-emerald-600/20 disabled:opacity-50"
              >
                {loading ? '解析导入中...' : '上传并批量导入 Excel'}
              </button>
            </div>
          </form>
        )}
      </div>
    </div>
  );
}
