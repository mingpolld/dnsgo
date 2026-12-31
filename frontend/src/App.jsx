import React, { useState, useEffect } from 'react';
import Navbar from './components/Navbar';
import Sidebar from './components/Sidebar';
import DashboardPage from './pages/DashboardPage';
import CategoriesPage from './pages/CategoriesPage';
import DomainCategoriesPage from './pages/DomainCategoriesPage';
import SslCertsPage from './pages/SslCertsPage';
import ChannelsPage from './pages/ChannelsPage';
import ProvidersPage from './pages/ProvidersPage';
import LogsPage from './pages/LogsPage';
import CronPage from './pages/CronPage';
import LoginPage from './pages/LoginPage';
import DomainTable from './components/DomainTable';

import AddDomainModal from './components/AddDomainModal';
import EditDomainModal from './components/EditDomainModal';
import WhoisModal from './components/WhoisModal';
import ChannelModal from './components/ChannelModal';
import ProviderModal from './components/ProviderModal';
import DirectWhoisModal from './components/DirectWhoisModal';
import ConfirmModal from './components/ConfirmModal';
import Toast from './components/Toast';
import ChangePasswordModal from './components/ChangePasswordModal';

import { api } from './services/api';

const VALID_TABS = ['dashboard', 'domains', 'ssl_certs', 'categories', 'domain_categories', 'providers', 'channels', 'cron', 'logs'];

const extractSSOParams = () => {
  const hashStr = window.location.hash.replace(/^#/, '');
  if (hashStr.startsWith('sso_ticket=') || hashStr.startsWith('sso_error=')) {
    const params = new URLSearchParams(hashStr);
    return {
      ticket: params.get('sso_ticket') || '',
      error: params.get('sso_error') || '',
    };
  }
  const searchParams = new URLSearchParams(window.location.search);
  if (searchParams.has('sso_ticket') || searchParams.has('sso_error')) {
    return {
      ticket: searchParams.get('sso_ticket') || '',
      error: searchParams.get('sso_error') || '',
    };
  }
  return { ticket: '', error: '' };
};

// Capture once before React StrictMode double-effects or URL cleanup runs
const INITIAL_SSO_PARAMS = extractSSOParams();
if (INITIAL_SSO_PARAMS.ticket || INITIAL_SSO_PARAMS.error) {
  window.history.replaceState(null, '', window.location.pathname);
}
let ssoExchangePromise = null;

const getInitialTab = () => {
  const hash = window.location.hash.replace('#', '');
  if (VALID_TABS.includes(hash)) {
    return hash;
  }
  const saved = localStorage.getItem('godns_active_tab');
  if (VALID_TABS.includes(saved)) {
    return saved;
  }
  return 'dashboard';
};

export default function App() {
  const [activeTab, setActiveTab] = useState(getInitialTab);

  // ─── Auth State ───────────────────────────────────────────
  const [isAuthenticated, setIsAuthenticated] = useState(() => {
    return !!localStorage.getItem('godns_token');
  });
  const [currentUser, setCurrentUser] = useState(() => {
    try {
      const saved = localStorage.getItem('godns_user');
      return saved ? JSON.parse(saved) : null;
    } catch { return null; }
  });
  const [ssoExchanging, setSsoExchanging] = useState(() => {
    return !!INITIAL_SSO_PARAMS.ticket;
  });
  const [ssoError, setSsoError] = useState(() => {
    return INITIAL_SSO_PARAMS.error || '';
  });
  const [loggedOut, setLoggedOut] = useState(false);
  const [ssoLogoutUrl, setSsoLogoutUrl] = useState('');

  const handleLoginSuccess = (res) => {
    const user = res.user || { username: 'admin' };
    localStorage.setItem('godns_token', res.token);
    localStorage.setItem('godns_user', JSON.stringify(user));
    setCurrentUser(user);
    setLoggedOut(false);
    setSsoError('');
    setIsAuthenticated(true);
  };

  const handleLogout = (isManual = true) => {
    const wasSSO = currentUser?.auth_source === 'sso';
    localStorage.removeItem('godns_token');
    localStorage.removeItem('godns_user');
    setIsAuthenticated(false);
    setCurrentUser(null);
    if (isManual) {
      setLoggedOut(true);
      if (wasSSO && ssoLogoutUrl) {
        window.location.href = ssoLogoutUrl;
      }
    }
  };

  const [isChangePasswordOpen, setIsChangePasswordOpen] = useState(false);

  // Handle SSO callback ticket / error on initial mount (StrictMode-safe)
  useEffect(() => {
    const { ticket, error } = INITIAL_SSO_PARAMS;
    if (!ticket && !error) return;

    if (error) {
      setSsoError(error);
      setSsoExchanging(false);
      return;
    }

    let cancelled = false;
    if (!ssoExchangePromise) {
      ssoExchangePromise = api.exchangeSSOTicket(ticket);
    }
    ssoExchangePromise
      .then((res) => {
        if (cancelled) return;
        if (res && res.token) {
          handleLoginSuccess(res);
          window.location.hash = activeTab;
          showToast('success', `欢迎回来，${res.user?.username || '用户'}！`);
        } else {
          setSsoError('SSO 登录验证失败，请重试');
        }
      })
      .catch((err) => {
        if (cancelled) return;
        setSsoError(err?.response?.data?.error || 'SSO 登录凭证无效或已过期，请重试');
      })
      .finally(() => {
        if (!cancelled) setSsoExchanging(false);
      });

    return () => {
      cancelled = true;
    };
  }, []);

  // Load optional SSO logout URL when authenticated as an SSO user
  useEffect(() => {
    if (!isAuthenticated || currentUser?.auth_source !== 'sso' || ssoLogoutUrl) return;
    api.getSSOConfig().then((cfg) => {
      if (cfg?.logout_url) setSsoLogoutUrl(cfg.logout_url);
    });
  }, [isAuthenticated, currentUser?.auth_source]);
  // ─────────────────────────────────────────────────────────

  // Synchronize Tab changes to URL Hash & LocalStorage
  const handleTabChange = (tab) => {
    if (!VALID_TABS.includes(tab)) return;
    setActiveTab(tab);
    localStorage.setItem('godns_active_tab', tab);
    window.location.hash = tab;
  };

  useEffect(() => {
    if (!window.location.hash) {
      window.location.hash = activeTab;
    }

    const onHashChange = () => {
      const hash = window.location.hash.replace('#', '');
      if (VALID_TABS.includes(hash)) {
        setActiveTab(hash);
        localStorage.setItem('godns_active_tab', hash);
      }
    };

    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  }, []);

  // State
  const [stats, setStats] = useState(null);
  const [domains, setDomains] = useState([]);
  const [groups, setGroups] = useState([]);
  const [groupStats, setGroupStats] = useState([]);
  const [domainCategories, setDomainCategories] = useState([]);
  const [selectedCategoryGroup, setSelectedCategoryGroup] = useState('');
  const [selectedStatusFilter, setSelectedStatusFilter] = useState('');

  const handleNavigateWithFilter = (tab, status = '') => {
    if (status !== undefined) {
      setSelectedStatusFilter(status);
    }
    handleTabChange(tab);
  };
  const [providers, setProviders] = useState([]);
  const [channels, setChannels] = useState([]);
  const [alertLogs, setAlertLogs] = useState([]);
  const [checkLogs, setCheckLogs] = useState([]);

  // Modals
  const [isAddModalOpen, setIsAddModalOpen] = useState(false);
  const [editingDomain, setEditingDomain] = useState(null);
  const [isEditDomainModalOpen, setIsEditDomainModalOpen] = useState(false);

  const [selectedDomainWhois, setSelectedDomainWhois] = useState(null);
  const [editingChannel, setEditingChannel] = useState(null);
  const [isChannelModalOpen, setIsChannelModalOpen] = useState(false);
  
  const [editingProvider, setEditingProvider] = useState(null);
  const [isProviderModalOpen, setIsProviderModalOpen] = useState(false);

  const [isDirectWhoisOpen, setIsDirectWhoisOpen] = useState(false);
  const [isRefreshingAll, setIsRefreshingAll] = useState(false);

  // Toast Notification State
  const [toast, setToast] = useState({ show: false, type: 'info', message: '' });
  const [connectionError, setConnectionError] = useState(null);

  const showToast = (type, message) => {
    setToast({ show: true, type, message });
    setTimeout(() => {
      setToast((prev) => ({ ...prev, show: false }));
    }, 4000);
  };

  // Double-confirmation state for deletion
  const [deleteModal, setDeleteModal] = useState({
    isOpen: false,
    type: null,
    id: null,
    title: '',
    message: '',
    loading: false,
  });

  // Load initial state
  const loadData = async () => {
    if (!isAuthenticated) return;
    try {
      const [statsData, domainData, gStats, dCats, providersData, channelsData, aLogs, cLogs] = await Promise.all([
        api.getStats(),
        api.getDomains(),
        api.getGroupStats(),
        api.getDomainCategories(),
        api.getProviders(),
        api.getChannels(),
        api.getAlertLogs(),
        api.getCheckLogs(),
      ]);

      setStats(statsData && typeof statsData === 'object' ? statsData : null);
      setDomainCategories(Array.isArray(dCats) ? dCats : []);
      setDomains(Array.isArray(domainData?.domains) ? domainData.domains : []);
      setGroups(Array.isArray(domainData?.groups) ? domainData.groups : []);
      setGroupStats(Array.isArray(gStats) ? gStats : []);
      setProviders(Array.isArray(providersData) ? providersData : []);
      setChannels(Array.isArray(channelsData) ? channelsData : []);
      setAlertLogs(Array.isArray(aLogs) ? aLogs : []);
      setCheckLogs(Array.isArray(cLogs) ? cLogs : []);
    } catch (e) {
      console.error('Data loading error:', e);
    }
  };

  useEffect(() => {
    const onUnauthorized = () => handleLogout(false);
    const onConnectionError = (e) => {
      setConnectionError(e.detail?.message || '无法连接到后端服务');
    };
    const onConnectionOk = () => setConnectionError(null);

    window.addEventListener('godns:unauthorized', onUnauthorized);
    window.addEventListener('godns:connection-error', onConnectionError);
    window.addEventListener('godns:connection-ok', onConnectionOk);

    return () => {
      window.removeEventListener('godns:unauthorized', onUnauthorized);
      window.removeEventListener('godns:connection-error', onConnectionError);
      window.removeEventListener('godns:connection-ok', onConnectionOk);
    };
  }, []);

  useEffect(() => {
    if (!isAuthenticated) return;
    loadData();
    const timer = setInterval(loadData, 30000);
    return () => clearInterval(timer);
  }, [isAuthenticated]);

  // WebSocket keep-alive with 25s ping packet
  useEffect(() => {
    if (!isAuthenticated) return;
    let ws = null;
    let pingTimer = null;
    let reconnectTimer = null;
    let closedByUser = false;

    const connect = () => {
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
      const wsUrl = `${protocol}//${window.location.host}/api/ws`;
      try {
        ws = new WebSocket(wsUrl);
        ws.onopen = () => {
          if (pingTimer) clearInterval(pingTimer);
          pingTimer = setInterval(() => {
            if (ws && ws.readyState === WebSocket.OPEN) {
              ws.send('ping');
            }
          }, 25000);
        };
        ws.onclose = () => {
          if (pingTimer) clearInterval(pingTimer);
          if (!closedByUser) {
            reconnectTimer = setTimeout(connect, 5000);
          }
        };
        ws.onerror = () => {
          if (ws) ws.close();
        };
      } catch {
        reconnectTimer = setTimeout(connect, 5000);
      }
    };

    connect();

    return () => {
      closedByUser = true;
      if (pingTimer) clearInterval(pingTimer);
      if (reconnectTimer) clearTimeout(reconnectTimer);
      if (ws) ws.close();
    };
  }, [isAuthenticated]);

  // Handlers for Domains
  const handleSingleAdd = async (data) => {
    await api.addDomain(data);
    showToast('success', '域名录入成功，已启动 WHOIS 初始检测！');
    await loadData();
  };

  const handleBatchAdd = async (data) => {
    await api.batchAddDomains(data);
    showToast('success', '批量域名导入成功！');
    await loadData();
  };

  const handleExcelImport = async (formData) => {
    const res = await api.importExcelDomains(formData);
    showToast('success', res.message || 'Excel 批量导入完成！');
    await loadData();
  };

  const handleExportExcel = async (params) => {
    showToast('info', '正在生成 Excel 导出文件...');
    try {
      await api.exportExcelDomains(params);
      showToast('success', 'Excel 域名导出成功！');
    } catch (e) {
      showToast('error', 'Excel 导出失败，请重试');
    }
  };

  const handleDownloadTemplate = async () => {
    try {
      await api.downloadExcelTemplate();
      showToast('success', 'Excel 导入模板已成功下载！');
    } catch (e) {
      showToast('error', '模板下载失败，请重试');
    }
  };

  const handleToggleUseStatus = async (domain) => {
    const nextStatus = domain.use_status === 'blocked' ? 'active' : 'blocked';
    const statusText = nextStatus === 'blocked' ? '屏蔽' : '使用中';
    try {
      await api.updateDomain(domain.id, {
        group_name: domain.group_name,
        remark: domain.remark || '',
        usage: domain.usage || '',
        cdn_config: domain.cdn_config || '',
        origin_redirect: domain.origin_redirect || '',
        use_status: nextStatus,
        dns_provider_id: domain.dns_provider_id || 0,
        cdn_provider_id: domain.cdn_provider_id || 0,
      });
      showToast('success', `域名 ${domain.domain_name} 已切换为【${statusText}】状态`);
      await loadData();
    } catch (e) {
      showToast('error', '状态切换失败');
    }
  };

  const handleUpdateDomain = async (id, data) => {
    await api.updateDomain(id, data);
    showToast('success', '域名配置已更新！');
    await loadData();
  };

  // Manual WHOIS Sync Notifications
  const handleRefreshOne = async (domain) => {
    showToast('info', `正在同步 ${domain.domain_name} 的 WHOIS 数据...`);
    try {
      await api.refreshDomain(domain.id);
      showToast('success', `${domain.domain_name} WHOIS 数据同步完成！`);
      await loadData();
    } catch (err) {
      showToast('warning', `同步失败: ${err.message || 'WHOIS 服务器响应超时'}`);
    }
  };

  const handleRefreshAll = async () => {
    setIsRefreshingAll(true);
    showToast('info', '已发起全网域名 WHOIS 在线巡检同步...');
    try {
      await api.refreshAllDomains();
      setTimeout(async () => {
        await loadData();
        showToast('success', '全量域名 WHOIS 巡检同步完成！');
      }, 2000);
    } catch (err) {
      showToast('warning', '发起全网巡检失败');
    } finally {
      setIsRefreshingAll(false);
    }
  };

  // Deletion modals
  const promptDeleteDomain = (domain) => {
    setDeleteModal({
      isOpen: true,
      type: 'domain',
      id: domain.id,
      title: '确认删除域名',
      message: `确定要从监控库中彻底移除域名 "${domain.domain_name}" 吗？`,
      loading: false,
    });
  };

  const promptDeleteProvider = (provider) => {
    setDeleteModal({
      isOpen: true,
      type: 'provider',
      id: provider.id,
      title: '确认删除服务商账号',
      message: `确定要删除服务商账号 "${provider.account_name}" 吗？`,
      loading: false,
    });
  };

  const promptDeleteChannel = (channel) => {
    setDeleteModal({
      isOpen: true,
      type: 'channel',
      id: channel.id,
      title: '确认删除告警通道',
      message: `确定要删除告警通知通道 "${channel.name}" 吗？`,
      loading: false,
    });
  };

  const promptDeleteCategory = (parentName, subName) => {
    const isSub = !!subName;
    setDeleteModal({
      isOpen: true,
      type: 'category',
      id: { parentName, subName },
      title: isSub ? '确认删除二级分类' : '确认删除一级分类',
      message: isSub
        ? `确定要删除二级分类 "${parentName} / ${subName}" 吗？若仍有关联域名则禁止删除。`
        : `确定要删除一级分类 "${parentName}" 吗？若仍有关联域名或子节点则禁止删除。`,
      loading: false,
    });
  };

  const promptToggleUseStatus = (domain) => {
    const nextStatus = domain.use_status === 'blocked' ? 'active' : 'blocked';
    const isBlocking = nextStatus === 'blocked';
    setDeleteModal({
      isOpen: true,
      type: 'toggle_use_status',
      id: domain,
      title: isBlocking ? '确认标记为屏蔽' : '确认恢复为使用中',
      message: isBlocking
        ? `确定要将域名 "${domain.domain_name}" 运行状态标记为【屏蔽】吗？`
        : `确定要将域名 "${domain.domain_name}" 运行状态恢复为【使用中】吗？`,
      confirmText: '确定修改',
      loading: false,
    });
  };

  const handleConfirmDelete = async () => {
    const { type, id } = deleteModal;
    setDeleteModal((prev) => ({ ...prev, loading: true }));

    try {
      if (type === 'domain') {
        await api.deleteDomain(id);
        showToast('success', '域名已删除');
      } else if (type === 'provider') {
        await api.deleteProvider(id);
        showToast('success', '服务商账号已删除');
      } else if (type === 'channel') {
        await api.deleteChannel(id);
        showToast('success', '告警通道已删除');
      } else if (type === 'category') {
        try {
          await api.deleteCategory(id.parentName, id.subName);
          showToast('success', '业务分类已成功移除！');
        } catch (err) {
          const errorMsg = err.response?.data?.error || '无法删除分类';
          showToast('warning', errorMsg);
        }
      } else if (type === 'toggle_use_status') {
        const domain = id;
        const nextStatus = domain.use_status === 'blocked' ? 'active' : 'blocked';
        const statusText = nextStatus === 'blocked' ? '屏蔽' : '使用中';
        await api.updateDomain(domain.id, {
          group_name: domain.group_name,
          remark: domain.remark || '',
          usage: domain.usage || '',
          cdn_config: domain.cdn_config || '',
          origin_redirect: domain.origin_redirect || '',
          use_status: nextStatus,
          dns_provider_id: domain.dns_provider_id || 0,
          cdn_provider_id: domain.cdn_provider_id || 0,
        });
        showToast('success', `域名 ${domain.domain_name} 已切换为【${statusText}】状态`);
      }
      await loadData();
    } catch (err) {
      showToast('warning', '操作失败，请重试');
    } finally {
      setDeleteModal({ isOpen: false, type: null, id: null, title: '', message: '', loading: false });
    }
  };

  // Handlers for Provider Accounts
  const handleSaveProvider = async (providerData) => {
    if (editingProvider?.id) {
      await api.updateProvider(editingProvider.id, providerData);
      showToast('success', '服务商账号更新成功！');
    } else {
      await api.addProvider(providerData);
      showToast('success', '服务商账号创建成功！');
    }
    await loadData();
  };

  // Handlers for Channels
  const handleSaveChannel = async (channelData) => {
    if (editingChannel?.id) {
      await api.updateChannel(editingChannel.id, channelData);
      showToast('success', '告警通道更新成功！');
    } else {
      await api.addChannel(channelData);
      showToast('success', '告警通道创建成功！');
    }
    await loadData();
  };

  const handleTestChannel = async (id) => {
    showToast('info', '正在发送测试数据包...');
    const res = await api.testChannel(id);
    showToast('success', '测试数据包已成功投递！');
    return res;
  };

  // ── If exchanging SSO callback ticket, show loading state ──
  if (ssoExchanging) {
    return (
      <div className="min-h-screen bg-slate-950 flex flex-col items-center justify-center p-4 text-slate-200">
        <div className="w-10 h-10 border-2 border-blue-500 border-t-transparent rounded-full animate-spin mb-4" />
        <p className="text-sm font-medium">正在完成 SSO 身份验证...</p>
        <p className="text-xs text-slate-500 mt-1">请稍候，即将进入控制台</p>
      </div>
    );
  }

  // ── If not authenticated, show login page ──────────────────
  if (!isAuthenticated) {
    return (
      <>
        <LoginPage
          onLoginSuccess={handleLoginSuccess}
          ssoError={ssoError}
          onClearSsoError={() => setSsoError('')}
          loggedOut={loggedOut}
          onSsoConfigLoaded={(cfg) => setSsoLogoutUrl(cfg?.logout_url || '')}
        />
        <Toast toast={toast} onClose={() => setToast((prev) => ({ ...prev, show: false }))} />
      </>
    );
  }
  // ───────────────────────────────────────────────────────────

  return (
    <div className="min-h-screen flex flex-col bg-slate-950 text-slate-100 selection:bg-blue-600 selection:text-white">
      {/* Header */}
      <Navbar
        onRefreshAll={handleRefreshAll}
        isRefreshing={isRefreshingAll}
        onOpenWhoisQuery={() => setIsDirectWhoisOpen(true)}
        currentUser={currentUser}
        onLogout={() => handleLogout(true)}
        onChangePassword={() => setIsChangePasswordOpen(true)}
      />

      {/* Main Layout Grid */}
      <div className="flex-1 flex overflow-hidden">
        {/* Sidebar */}
        <Sidebar activeTab={activeTab} setActiveTab={handleTabChange} />

        {/* Content Area */}
        <main className="flex-1 p-6 overflow-y-auto max-w-7xl mx-auto w-full">
          {connectionError && (
            <div className="mb-4 px-4 py-3 rounded-xl bg-amber-500/10 border border-amber-500/30 text-amber-300 flex items-center justify-between gap-4 text-xs">
              <span>{connectionError}</span>
              <button
                onClick={loadData}
                className="px-3 py-1.5 rounded-lg bg-amber-500/20 hover:bg-amber-500/30 text-amber-200 font-medium transition-colors shrink-0 cursor-pointer"
              >
                立即重试
              </button>
            </div>
          )}
          {/* Dashboard Overview */}
          {activeTab === 'dashboard' && (
            <DashboardPage
              stats={stats}
              onNavigate={handleNavigateWithFilter}
              onOpenAddModal={() => setIsAddModalOpen(true)}
            />
          )}

          {/* Domain Library */}
          {activeTab === 'domains' && (
            <div className="space-y-6">
              <div className="glass-panel p-6 rounded-2xl flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
                <div>
                  <h2 className="text-xl font-bold text-white tracking-wide">域名资产监控库 Domain Assets</h2>
                  <p className="text-xs text-slate-400 mt-1">
                    全量监控域名的 WHOIS 自动同步、到期倒计时提醒与 DNS/CDN 服务商归属管理。
                  </p>
                </div>
              </div>
              <DomainTable
                domains={domains}
                groups={groups}
                groupStats={groupStats}
                domainCategories={domainCategories}
                selectedGroup={selectedCategoryGroup}
                selectedStatusFilter={selectedStatusFilter}
                onSelectGroup={setSelectedCategoryGroup}
                onSelectStatusFilter={setSelectedStatusFilter}
                onRefreshOne={handleRefreshOne}
                onEdit={(domain) => {
                  setEditingDomain(domain);
                  setIsEditDomainModalOpen(true);
                }}
                onDelete={(id) => {
                  const target = domains.find((d) => d.id === id);
                  if (target) promptDeleteDomain(target);
                }}
                onViewWhois={(domain) => setSelectedDomainWhois(domain)}
                onOpenAddModal={() => setIsAddModalOpen(true)}
                onExportExcel={handleExportExcel}
                onToggleUseStatus={promptToggleUseStatus}
              />
            </div>
          )}

          {/* SSL Certificates Monitoring (证书到期监控) */}
          {activeTab === 'ssl_certs' && (
            <SslCertsPage
              domains={domains}
              domainCategories={domainCategories}
              onCheckCert={async (domain) => {
                try {
                  showToast('info', `正在检测 ${domain.domain_name} 的 SSL 证书...`);
                  const res = await api.checkDomainCert(domain.id);
                  if (res.error) {
                    showToast('error', `${domain.domain_name} 证书检测失败: ${res.error}`);
                  } else {
                    showToast('success', `${domain.domain_name} 证书检测完成`);
                  }
                  loadData();
                } catch (err) {
                  showToast('error', '证书检测请求失败');
                }
              }}
              onRunCertCheckAll={async () => {
                try {
                  const res = await api.runCertCheckNow();
                  showToast('success', res.message || '已触发 SSL 证书后台巡检');
                  setTimeout(loadData, 3000);
                } catch (err) {
                  showToast('error', '触发证书巡检失败');
                }
              }}
            />
          )}

          {/* Domain Categories Management (域名分类管理) */}
          {activeTab === 'domain_categories' && (
            <DomainCategoriesPage
              domainCategories={domainCategories}
              onCreateCategory={async (data) => {
                try {
                  await api.createDomainCategory(data);
                  showToast('success', `域名分类「${data.name}」新增成功`);
                  loadData();
                } catch (err) {
                  showToast('error', err.response?.data?.error || '新增域名分类失败');
                }
              }}
              onUpdateCategory={async (id, data) => {
                try {
                  await api.updateDomainCategory(id, data);
                  showToast('success', '域名分类更新成功');
                  loadData();
                } catch (err) {
                  showToast('error', err.response?.data?.error || '更新域名分类失败');
                }
              }}
              onDeleteCategory={async (cat) => {
                try {
                  await api.deleteDomainCategory(cat.id);
                  showToast('success', `域名分类「${cat.name}」已删除`);
                  loadData();
                } catch (err) {
                  showToast('error', err.response?.data?.error || '删除域名分类失败');
                }
              }}
            />
          )}

          {/* Business Categories */}
          {activeTab === 'categories' && (
            <CategoriesPage
              groupStats={groupStats}
              onSelectGroup={(groupName) => {
                setSelectedCategoryGroup(groupName);
                handleTabChange('domains');
              }}
              onCreateCategory={async (parentName, subName) => {
                await api.addCategory(parentName, subName);
                showToast('success', '业务分类已建好！');
                await loadData();
              }}
              onRenameCategory={async (parentName, oldSubName, newSubName) => {
                await api.renameCategory(parentName, oldSubName, newSubName);
                showToast('success', '二级分类重命名成功！');
                await loadData();
              }}
              onDeleteCategory={(parentName, subName) => {
                promptDeleteCategory(parentName, subName);
              }}
            />
          )}

          {/* Service Providers */}
          {activeTab === 'providers' && (
            <ProvidersPage
              providers={providers}
              onOpenModal={(provider) => {
                setEditingProvider(provider);
                setIsProviderModalOpen(true);
              }}
              onDelete={(id) => {
                const target = providers.find((p) => p.id === id);
                if (target) promptDeleteProvider(target);
              }}
            />
          )}

          {/* Alert Channels */}
          {activeTab === 'channels' && (
            <ChannelsPage
              channels={channels}
              onOpenModal={(channel) => {
                setEditingChannel(channel);
                setIsChannelModalOpen(true);
              }}
              onDelete={(id) => {
                const target = channels.find((c) => c.id === id);
                if (target) promptDeleteChannel(target);
              }}
              onTest={handleTestChannel}
            />
          )}

          {/* Scheduled Tasks / Cron Settings */}
          {activeTab === 'cron' && <CronPage showToast={showToast} />}

          {/* Logs */}
          {activeTab === 'logs' && <LogsPage alertLogs={alertLogs} checkLogs={checkLogs} />}
        </main>
      </div>

      {/* Modals */}
      <AddDomainModal
        isOpen={isAddModalOpen}
        providers={providers}
        groupStats={groupStats}
        domainCategories={domainCategories}
        onClose={() => setIsAddModalOpen(false)}
        onSingleAdd={handleSingleAdd}
        onBatchAdd={handleBatchAdd}
        onExcelImport={handleExcelImport}
        onDownloadTemplate={handleDownloadTemplate}
      />

      <EditDomainModal
        isOpen={isEditDomainModalOpen}
        domain={editingDomain}
        providers={providers}
        groupStats={groupStats}
        domainCategories={domainCategories}
        onClose={() => {
          setIsEditDomainModalOpen(false);
          setEditingDomain(null);
        }}
        onSave={handleUpdateDomain}
      />

      <WhoisModal
        domain={selectedDomainWhois}
        onClose={() => setSelectedDomainWhois(null)}
      />

      <ProviderModal
        isOpen={isProviderModalOpen}
        provider={editingProvider}
        onClose={() => {
          setIsProviderModalOpen(false);
          setEditingProvider(null);
        }}
        onSave={handleSaveProvider}
      />

      <ChannelModal
        isOpen={isChannelModalOpen}
        channel={editingChannel}
        onClose={() => {
          setIsChannelModalOpen(false);
          setEditingChannel(null);
        }}
        onSave={handleSaveChannel}
        onTest={handleTestChannel}
      />

      <DirectWhoisModal
        isOpen={isDirectWhoisOpen}
        onClose={() => setIsDirectWhoisOpen(false)}
        showToast={showToast}
      />

      <ChangePasswordModal
        isOpen={isChangePasswordOpen}
        onClose={() => setIsChangePasswordOpen(false)}
        showToast={showToast}
      />

      {/* Deletion Confirm Modal */}
      <ConfirmModal
        isOpen={deleteModal.isOpen}
        title={deleteModal.title}
        message={deleteModal.message}
        confirmText={deleteModal.confirmText}
        loading={deleteModal.loading}
        onConfirm={handleConfirmDelete}
        onClose={() => setDeleteModal({ ...deleteModal, isOpen: false })}
      />

      {/* Toast Notification */}
      <Toast toast={toast} onClose={() => setToast({ ...toast, show: false })} />
    </div>
  );
}
