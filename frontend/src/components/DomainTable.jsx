import React, { useState, useEffect } from 'react';
import { Search, Filter, RefreshCw, Eye, Edit3, Trash2, CheckCircle2, Clock, AlertTriangle, AlertOctagon, Plus, Server, Cpu, Layers, Download, ShieldOff, ShieldAlert, HelpCircle, ShieldCheck } from 'lucide-react';

export default function DomainTable({
  domains = [],
  groups = [],
  groupStats = [],
  domainCategories = [],
  selectedGroup: externalSelectedGroup,
  selectedStatusFilter: externalSelectedStatus,
  onSelectGroup,
  onSelectStatusFilter,
  onRefreshOne,
  onEdit,
  onDelete,
  onViewWhois,
  onOpenAddModal,
  onExportExcel,
  onToggleUseStatus,
}) {
  const [searchTerm, setSearchTerm] = useState('');
  const [selectedParent, setSelectedParent] = useState('');
  const [selectedSub, setSelectedSub] = useState('');
  const [selectedStatus, setSelectedStatus] = useState(externalSelectedStatus || '');
  const [selectedUseStatus, setSelectedUseStatus] = useState('');
  const [selectedDomainCategory, setSelectedDomainCategory] = useState('');
  const [selectedDnsAccount, setSelectedDnsAccount] = useState('');

  const [currentPage, setCurrentPage] = useState(1);
  const [pageSize, setPageSize] = useState(200);

  useEffect(() => {
    setCurrentPage(1);
  }, [searchTerm, selectedParent, selectedSub, selectedStatus, selectedUseStatus, selectedDnsAccount]);

  // Synchronize externalSelectedStatus
  useEffect(() => {
    if (externalSelectedStatus !== undefined && externalSelectedStatus !== null) {
      setSelectedStatus(externalSelectedStatus);
    }
  }, [externalSelectedStatus]);

  // Synchronize externalSelectedGroup into parent/sub filter states
  useEffect(() => {
    if (externalSelectedGroup !== undefined && externalSelectedGroup !== null) {
      if (!externalSelectedGroup) {
        setSelectedParent('');
        setSelectedSub('');
      } else {
        const parts = externalSelectedGroup.split('/');
        setSelectedParent(parts[0] || '');
        setSelectedSub(parts[1] || '');
      }
    }
  }, [externalSelectedGroup]);

  // Extract distinct parent category list
  const parentList = Array.from(
    new Set([
      ...(groupStats || []).map((g) => g?.parent_name),
      ...(groups || []).map((g) => g?.split('/')[0]),
    ])
  ).filter(Boolean);

  // Sub-categories list based on selectedParent
  const matchedParentGroup = (groupStats || []).find((g) => g?.parent_name === selectedParent);
  const rawSubs = (matchedParentGroup?.sub_categories || []).map((s) => s?.sub_name);

  // Also collect any sub-category from domain list belonging to selectedParent
  const domainSubs = (domains || [])
    .filter((d) => d?.group_name && d.group_name.startsWith(selectedParent + '/'))
    .map((d) => d.group_name.split('/')[1]);

  const subList = Array.from(new Set([...rawSubs, ...domainSubs])).filter(
    (s) => s && s !== '全量节点'
  );

  // Derive sorted unique DNS account names from domains
  const dnsAccountList = Array.from(
    new Set((domains || []).map((d) => d?.dns_account_name).filter(Boolean))
  ).sort();

  const filteredDomains = (domains || []).filter((d) => {
    if (!d || !d.domain_name) return false;
    const matchSearch =
      d.domain_name.toLowerCase().includes(searchTerm.toLowerCase()) ||
      (d.registrar && d.registrar.toLowerCase().includes(searchTerm.toLowerCase())) ||
      (d.dns_account_name && d.dns_account_name.toLowerCase().includes(searchTerm.toLowerCase())) ||
      (d.cdn_account_name && d.cdn_account_name.toLowerCase().includes(searchTerm.toLowerCase())) ||
      (d.remark && d.remark.toLowerCase().includes(searchTerm.toLowerCase()));

    let matchGroup = true;
    if (selectedParent) {
      if (selectedSub) {
        const fullTarget = `${selectedParent}/${selectedSub}`;
        matchGroup = d.group_name === fullTarget;
      } else {
        matchGroup =
          d.group_name === selectedParent ||
          d.group_name.startsWith(selectedParent + '/');
      }
    }

    const matchStatus =
      selectedStatus === ''
        ? d.health_status !== 'unregistered' && d.health_status !== 'expired'
        : d.health_status === selectedStatus;
    const matchUseStatus = selectedUseStatus === '' || (d.use_status || 'active') === selectedUseStatus;
    const matchDomainCategory = selectedDomainCategory === '' || (d.domain_category || '未分类') === selectedDomainCategory;
    const matchDnsAccount = selectedDnsAccount === '' || d.dns_account_name === selectedDnsAccount;

    return matchSearch && matchGroup && matchStatus && matchUseStatus && matchDomainCategory && matchDnsAccount;
  }).sort((a, b) => {
    const priority = {
      expired: 0,
      expiring_soon: 1,
      normal: 2,
      check_failed: 3,
      unknown: 4,
      unregistered: 5,
    };
    const pA = priority[a.health_status] ?? 4;
    const pB = priority[b.health_status] ?? 4;
    if (pA !== pB) return pA - pB;
    return (a.days_remaining ?? 9999) - (b.days_remaining ?? 9999);
  });

  const totalPages = Math.ceil(filteredDomains.length / pageSize) || 1;
  const paginatedDomains = filteredDomains.slice((currentPage - 1) * pageSize, currentPage * pageSize);

  const getStatusBadge = (status, days) => {
    if (status === 'unregistered') {
      return (
        <span className="inline-flex items-center space-x-1 px-2.5 py-1 rounded-full text-xs font-medium bg-purple-500/10 text-purple-400 border border-purple-500/30">
          <HelpCircle className="w-3.5 h-3.5" />
          <span>未注册</span>
        </span>
      );
    }
    if (status === 'check_failed') {
      return (
        <span className="inline-flex items-center space-x-1 px-2.5 py-1 rounded-full text-xs font-medium bg-slate-700 text-slate-300 border border-slate-600">
          <AlertTriangle className="w-3.5 h-3.5" />
          <span>查询失败</span>
        </span>
      );
    }
    if (status === 'expired' || days < 0) {
      return (
        <span className="inline-flex items-center space-x-1 px-2.5 py-1 rounded-full text-xs font-medium bg-rose-500/10 text-rose-400 border border-rose-500/30">
          <AlertOctagon className="w-3.5 h-3.5" />
          <span>已过期 ({Math.abs(days)}天)</span>
        </span>
      );
    }
    if (status === 'expiring_soon' || days <= 30) {
      return (
        <span className="inline-flex items-center space-x-1 px-2.5 py-1 rounded-full text-xs font-medium bg-amber-500/10 text-amber-400 border border-amber-500/30">
          <Clock className="w-3.5 h-3.5" />
          <span>即将到期 ({days}天)</span>
        </span>
      );
    }
    return (
      <span className="inline-flex items-center space-x-1 px-2.5 py-1 rounded-full text-xs font-medium bg-emerald-500/10 text-emerald-400 border border-emerald-500/30">
        <CheckCircle2 className="w-3.5 h-3.5" />
        <span>状态正常 ({days}天)</span>
      </span>
    );
  };

  const formatDate = (dateStr, status) => {
    if (status === 'unregistered') return '未注册';
    if (!dateStr || typeof dateStr !== 'string' || dateStr.startsWith('0001')) return '未同步';
    try {
      const d = new Date(dateStr);
      if (isNaN(d.getTime()) || d.getFullYear() <= 1970) return '未同步';
      return d.toISOString().split('T')[0];
    } catch (e) {
      return '未同步';
    }
  };

  const handleExport = () => {
    if (onExportExcel) {
      onExportExcel({
        search: searchTerm,
        parent_group: selectedParent,
        sub_group: selectedSub,
        status: selectedStatus,
        use_status: selectedUseStatus,
        domain_category: selectedDomainCategory,
        dns_account: selectedDnsAccount,
      });
    }
  };

  return (
    <div className="space-y-4">
      {/* Toolbar & Filters */}
      <div className="flex flex-col lg:flex-row gap-3 items-center justify-between glass-panel p-4 rounded-2xl">
        <div className="flex flex-wrap flex-1 items-center gap-2.5 w-full lg:w-auto">
          {/* Search Box */}
          <div className="relative flex-1 min-w-[200px] max-w-xs">
            <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
            <input
              type="text"
              placeholder="搜索域名、DNS/CDN账号或备注..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="w-full bg-slate-900/90 border border-slate-700/80 rounded-xl pl-9 pr-4 py-2 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-blue-500 transition-colors"
            />
          </div>

          {/* 1st Level Parent Category Filter */}
          <div className="flex items-center space-x-1 bg-slate-900/90 border border-slate-700/80 rounded-xl px-2 py-1">
            <Layers className="w-3.5 h-3.5 text-blue-400 shrink-0 ml-1" />
            <select
              value={selectedParent}
              onChange={(e) => {
                const pVal = e.target.value;
                setSelectedParent(pVal);
                setSelectedSub('');
                if (onSelectGroup) onSelectGroup(pVal);
              }}
              className="bg-transparent border-none py-1 px-1 text-xs text-slate-200 focus:outline-none cursor-pointer"
            >
              <option value="" className="bg-slate-900 text-slate-300">所有</option>
              {parentList.map((p) => (
                <option key={p} value={p} className="bg-slate-900 text-slate-200">
                  {p}
                </option>
              ))}
            </select>
          </div>

          {/* 2nd Level Sub Category Filter */}
          <select
            value={selectedSub}
            disabled={!selectedParent}
            onChange={(e) => {
              const sVal = e.target.value;
              setSelectedSub(sVal);
              const full = sVal ? `${selectedParent}/${sVal}` : selectedParent;
              if (onSelectGroup) onSelectGroup(full);
            }}
            className="bg-slate-900/90 border border-slate-700/80 rounded-xl px-3 py-2 text-xs text-slate-300 focus:outline-none focus:border-blue-500 disabled:opacity-40"
          >
            <option value="">全部二级子节点</option>
            {subList.map((s) => (
              <option key={s} value={s}>
                {s}
              </option>
            ))}
          </select>

          {/* Health Status Filter */}
          <select
            value={selectedStatus}
            onChange={(e) => {
              const val = e.target.value;
              setSelectedStatus(val);
              if (onSelectStatusFilter) onSelectStatusFilter(val);
            }}
            className="bg-slate-900/90 border border-slate-700/80 rounded-xl px-3 py-2 text-xs text-slate-300 focus:outline-none focus:border-blue-500"
          >
            <option value="">全部域名状态</option>
            <option value="normal">状态正常</option>
            <option value="expiring_soon">即将在30天内到期</option>
            <option value="expired">已过期</option>
            <option value="unregistered">未注册</option>
          </select>

          {/* Use Status Filter */}
          <select
            value={selectedUseStatus}
            onChange={(e) => setSelectedUseStatus(e.target.value)}
            className="bg-slate-900/90 border border-slate-700/80 rounded-xl px-3 py-2 text-xs text-slate-300 focus:outline-none focus:border-blue-500"
          >
            <option value="">全部使用状态</option>
            <option value="active">🟢 使用中</option>
            <option value="blocked">🔴 屏蔽</option>
          </select>

          {/* Business Domain Category Filter (业务域名分类) */}
          <select
            value={selectedDomainCategory}
            onChange={(e) => setSelectedDomainCategory(e.target.value)}
            className="bg-slate-900/90 border border-slate-700/80 rounded-xl px-3 py-2 text-xs text-slate-300 focus:outline-none focus:border-blue-500"
          >
            <option value="">全部业务域名分类</option>
            <option value="未分类">未分类</option>
            {domainCategories.map((cat) => (
              <option key={cat.id} value={cat.name}>
                {cat.name}
              </option>
            ))}
          </select>

          {/* DNS Account Filter */}
          <div className="flex items-center space-x-1 bg-slate-900/90 border border-slate-700/80 rounded-xl px-2 py-1">
            <Server className="w-3.5 h-3.5 text-emerald-400 shrink-0 ml-1" />
            <select
              value={selectedDnsAccount}
              onChange={(e) => setSelectedDnsAccount(e.target.value)}
              className="bg-transparent border-none py-1 px-1 text-xs text-slate-200 focus:outline-none cursor-pointer max-w-[160px]"
            >
              <option value="" className="bg-slate-900 text-slate-300">全部DNS账号</option>
              {dnsAccountList.map((name) => (
                <option key={name} value={name} className="bg-slate-900 text-slate-200">
                  {name}
                </option>
              ))}
            </select>
          </div>
        </div>

        {/* Action Buttons */}
        <div className="flex items-center space-x-2.5 w-full md:w-auto justify-end">
          <button
            onClick={handleExport}
            className="flex items-center space-x-2 bg-slate-800 hover:bg-slate-700 text-emerald-400 border border-emerald-500/30 px-3.5 py-2 rounded-xl text-xs font-medium transition-all shadow-sm"
            title="将当前筛选条件下的域名导出为 Excel 表格"
          >
            <Download className="w-3.5 h-3.5" />
            <span>导出 Excel</span>
          </button>
          <button
            onClick={onOpenAddModal}
            className="flex items-center space-x-2 bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-500 hover:to-indigo-500 text-white px-4 py-2 rounded-xl text-xs font-medium transition-all shadow-lg shadow-blue-600/20"
          >
            <Plus className="w-3.5 h-3.5" />
            <span>添加/批量导入域名</span>
          </button>
        </div>
      </div>

      {/* Domain Table */}
      <div className="glass-panel rounded-2xl overflow-hidden border border-slate-800/80">
        <div className="overflow-x-auto">
          <table className="w-full text-left border-collapse text-sm">
            <thead>
              <tr className="bg-slate-900/80 border-b border-slate-800 text-slate-400 font-medium text-xs uppercase tracking-wider whitespace-nowrap">
                <th className="py-3.5 px-4">域名 Domain</th>
                <th className="py-3.5 px-4">用途与架构 Route</th>
                <th className="py-3.5 px-4">到期状态 Expiration</th>
                <th className="py-3.5 px-4">到期日期 Date</th>
                <th className="py-3.5 px-4">CDN / DNS 账号</th>
                <th className="py-3.5 px-4">注册商 Registrar</th>
                <th className="py-3.5 px-4 text-right">操作 Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {filteredDomains.length === 0 ? (
                <tr>
                  <td colSpan={7} className="py-12 text-center text-slate-500">
                    暂无匹配的域名记录
                  </td>
                </tr>
              ) : (
                paginatedDomains.map((domain) => (
                  <tr
                    key={domain.id}
                    className="hover:bg-slate-800/40 transition-colors group text-slate-300"
                  >
                    {/* Domain Name & Group & Use Status */}
                    <td className="py-3.5 px-4">
                      {(() => {
                        const groupStr = domain.group_name || '默认分组';
                        const slashIdx = groupStr.indexOf('/');
                        const parentGroup = slashIdx !== -1 ? groupStr.slice(0, slashIdx) : groupStr;
                        const subGroup = slashIdx !== -1 ? groupStr.slice(slashIdx + 1) : '全量节点';
                        return (
                      <div className="space-y-1.5">
                        {/* Line 1: 一级项目 & 运行状态 */}
                        <div className="flex items-center space-x-2">
                          <span className="text-xs font-sans px-2.5 py-0.5 rounded-md bg-indigo-500/10 text-indigo-300 border border-indigo-500/20 font-medium">
                            {parentGroup}
                          </span>
                          {domain.use_status === 'blocked' ? (
                            <button
                              type="button"
                              onClick={() => onToggleUseStatus && onToggleUseStatus(domain)}
                              className="inline-flex items-center space-x-1 text-[10px] font-sans px-2 py-0.5 rounded-full bg-rose-500/15 text-rose-400 border border-rose-500/30 hover:bg-rose-500/30 transition-all cursor-pointer"
                              title="点击切换为使用中"
                            >
                              <ShieldOff className="w-3 h-3 shrink-0" />
                              <span>屏蔽</span>
                            </button>
                          ) : (
                            <button
                              type="button"
                              onClick={() => onToggleUseStatus && onToggleUseStatus(domain)}
                              className="inline-flex items-center space-x-1 text-[10px] font-sans px-2 py-0.5 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 hover:bg-emerald-500/30 transition-all cursor-pointer"
                              title="点击切换为屏蔽"
                            >
                              <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 shrink-0"></span>
                              <span>使用中</span>
                            </button>
                          )}
                        </div>

                        {/* Line 2: 二级项目 */}
                        <div className="flex items-center">
                          <span className="text-[11px] font-sans px-2 py-0.5 rounded-md bg-slate-800/80 text-slate-300 border border-slate-700/80">
                            {subGroup}
                          </span>
                        </div>

                        {/* Line 3: 域名 */}
                        <div className="flex items-center">
                          <span 
                            title={domain.domain_name}
                            className={`truncate max-w-[200px] ${domain.use_status === 'blocked' ? 'text-rose-400 font-mono font-bold text-sm tracking-wide' : 'font-mono font-bold text-blue-400 text-sm tracking-wide'}`}
                          >
                            {domain.domain_name}
                          </span>
                        </div>
                        
                        {/* Line 4: 备注 (始终保留空白占位) */}
                        <div className="flex items-center min-h-[16px]">
                          <span
                            className="text-[11px] font-sans text-slate-400 truncate max-w-[200px]"
                            title={domain.remark || ''}
                          >
                            {domain.remark || '\u00A0'}
                          </span>
                        </div>
                      </div>
                        );
                      })()}
                    </td>

                    {/* Purpose / CDN Config / Origin Redirect Column */}
                    <td className="py-3.5 px-4 text-xs">
                      <div className="space-y-1 max-w-[180px] min-w-[120px]">
                        <div
                          className="flex items-center space-x-1 px-2 py-0.5 rounded text-[10px] bg-indigo-500/10 text-indigo-300 border border-indigo-500/20 font-sans w-full overflow-hidden"
                          title={`用途: ${domain.domain_category || '未分类'}`}
                        >
                          <span className="font-bold text-indigo-400 shrink-0">用途:</span>
                          <span className="truncate min-w-0 flex-1">{domain.domain_category || '未分类'}</span>
                        </div>

                        {domain.cdn_config && (
                          <div
                            className="flex items-center space-x-1 px-2 py-0.5 rounded text-[10px] bg-purple-500/10 text-purple-300 border border-purple-500/20 font-sans w-full overflow-hidden"
                            title={`解析: ${domain.cdn_config}`}
                          >
                            <span className="font-bold text-purple-400 shrink-0">解析:</span>
                            <span className="truncate min-w-0 flex-1">{domain.cdn_config}</span>
                          </div>
                        )}

                        {domain.origin_redirect && (
                          <div
                            className="flex items-center space-x-1 px-2 py-0.5 rounded text-[10px] bg-cyan-500/10 text-cyan-300 border border-cyan-500/20 font-sans w-full overflow-hidden"
                            title={`回源: ${domain.origin_redirect}`}
                          >
                            <span className="font-bold text-cyan-400 shrink-0">回源:</span>
                            <span className="truncate min-w-0 flex-1">{domain.origin_redirect}</span>
                          </div>
                        )}

                        {!domain.usage && !domain.cdn_config && !domain.origin_redirect && (
                          <span className="text-slate-600 text-[11px] font-mono">未配置路由属性</span>
                        )}
                      </div>
                    </td>

                    {/* Status Badge */}
                    <td className="py-3.5 px-4">
                      {getStatusBadge(domain.health_status, domain.days_remaining)}
                    </td>

                    {/* Expiration Date */}
                    <td className="py-3.5 px-4 font-mono text-slate-300">
                      {formatDate(domain.expiration_date, domain.health_status)}
                    </td>

                    {/* CDN / DNS Provider Accounts */}
                    <td className="py-3.5 px-4 text-xs">
                      <div className="flex flex-col space-y-1.5 min-w-[120px]">
                        {domain.cdn_account_name ? (
                          <div className="flex items-center space-x-1 px-2 py-0.5 rounded-md bg-amber-500/10 text-amber-300 border border-amber-500/20 text-[11px] w-fit max-w-full" title={`CDN账号: ${domain.cdn_account_name}`}>
                            <Cpu className="w-3 h-3 text-amber-400 shrink-0" />
                            <span className="truncate max-w-[130px]">{domain.cdn_account_name}</span>
                          </div>
                        ) : null}

                        {domain.dns_account_name ? (
                          <div className="flex items-center space-x-1 px-2 py-0.5 rounded-md bg-emerald-500/10 text-emerald-300 border border-emerald-500/20 text-[11px] w-fit max-w-full" title={`DNS账号: ${domain.dns_account_name}`}>
                            <Server className="w-3 h-3 text-emerald-400 shrink-0" />
                            <span className="truncate max-w-[130px]">{domain.dns_account_name}</span>
                          </div>
                        ) : null}

                        {!domain.cdn_account_name && !domain.dns_account_name && (
                          <span className="text-slate-600 text-[11px]">未关联服务商</span>
                        )}
                      </div>
                    </td>

                    {/* Registrar */}
                    <td className="py-3.5 px-4 text-slate-400 text-xs">
                      <div className="truncate max-w-[150px]" title={domain.registrar || '待同步 WHOIS'}>
                        {domain.registrar || '待同步 WHOIS'}
                      </div>
                    </td>

                    {/* Actions */}
                    <td className="py-3.5 px-4 text-right">
                      <div className="flex items-center justify-end space-x-1.5">
                        <button
                          title="手动同步 WHOIS"
                          onClick={() => onRefreshOne(domain)}
                          className="p-1.5 rounded-lg text-slate-400 hover:text-blue-400 hover:bg-slate-800 transition-colors"
                        >
                          <RefreshCw className="w-4 h-4" />
                        </button>
                        <button
                          title="查看 WHOIS 详情"
                          onClick={() => onViewWhois(domain)}
                          className="p-1.5 rounded-lg text-slate-400 hover:text-cyan-400 hover:bg-slate-800 transition-colors"
                        >
                          <Eye className="w-4 h-4" />
                        </button>
                        <button
                          title="编辑域名"
                          onClick={() => onEdit(domain)}
                          className="p-1.5 rounded-lg text-slate-400 hover:text-amber-400 hover:bg-slate-800 transition-colors"
                        >
                          <Edit3 className="w-4 h-4" />
                        </button>
                        <button
                          title="删除域名"
                          onClick={() => onDelete(domain.id)}
                          className="p-1.5 rounded-lg text-slate-400 hover:text-rose-400 hover:bg-slate-800 transition-colors"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {/* Pagination Controls */}
        <div className="flex flex-col sm:flex-row items-center justify-between px-4 py-3 border-t border-slate-800/80 bg-slate-900/50">
          <div className="flex items-center space-x-4 text-xs text-slate-400 mb-3 sm:mb-0">
            <span>共 {filteredDomains.length} 条记录</span>
            <div className="flex items-center space-x-2">
              <span>每页展示:</span>
              <select
                value={pageSize}
                onChange={(e) => {
                  setPageSize(Number(e.target.value));
                  setCurrentPage(1);
                }}
                className="bg-slate-800 border border-slate-700 rounded px-2 py-1 focus:outline-none focus:border-blue-500"
              >
                <option value={50}>50</option>
                <option value={100}>100</option>
                <option value={200}>200</option>
                <option value={500}>500</option>
              </select>
            </div>
          </div>
          
          <div className="flex items-center space-x-2">
            <button
              disabled={currentPage === 1}
              onClick={() => setCurrentPage(p => Math.max(1, p - 1))}
              className="px-3 py-1.5 rounded-lg text-xs font-medium bg-slate-800 text-slate-300 hover:bg-slate-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              上一页
            </button>
            <span className="text-xs text-slate-400 px-2 font-medium">
              {currentPage} / {totalPages}
            </span>
            <button
              disabled={currentPage === totalPages}
              onClick={() => setCurrentPage(p => Math.min(totalPages, p + 1))}
              className="px-3 py-1.5 rounded-lg text-xs font-medium bg-slate-800 text-slate-300 hover:bg-slate-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              下一页
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
