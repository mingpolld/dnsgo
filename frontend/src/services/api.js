import axios from 'axios';

const API_BASE_URL = '/api';

const client = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

client.interceptors.request.use((config) => {
  const token = localStorage.getItem('godns_token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

client.interceptors.response.use(
  (response) => {
    const contentType = response.headers?.['content-type'] || '';
    if (
      response.config.responseType !== 'blob' &&
      typeof response.data === 'string' &&
      contentType.includes('text/html')
    ) {
      window.dispatchEvent(new CustomEvent('godns:connection-error', {
        detail: { message: '后端返回了非预期的 HTML 页面，请检查反向代理或后端服务状态' },
      }));
      return Promise.reject(new Error('Unexpected HTML response from API'));
    }
    window.dispatchEvent(new CustomEvent('godns:connection-ok'));
    return response;
  },
  (error) => {
    if (error.response?.status === 401) {
      window.dispatchEvent(new CustomEvent('godns:unauthorized'));
    } else if (!error.response || error.response.status >= 500 || error.code === 'ECONNABORTED') {
      const msg = error.code === 'ECONNABORTED'
        ? '后端请求超时，请检查网络连接或后端负载'
        : '无法连接到后端服务，请检查后端容器或代理配置';
      window.dispatchEvent(new CustomEvent('godns:connection-error', {
        detail: { message: msg },
      }));
    }
    return Promise.reject(error);
  }
);

export const api = {
  // Authentication
  login: async (username, password) => {
    const res = await client.post('/auth/login', { username, password });
    if (res.data.token) {
      localStorage.setItem('godns_token', res.data.token);
    }
    return res.data;
  },

  changePassword: async (old_password, new_password) => {
    const res = await client.post('/auth/change-password', { old_password, new_password });
    return res.data;
  },

  // SSO (OIDC / OAuth2)
  getSSOConfig: async () => {
    try {
      const res = await client.get('/auth/sso/config');
      return res.data;
    } catch (err) {
      return {
        enabled: false,
        provider_name: 'SSO 统一登录',
        disable_local_login: false,
        auto_redirect: false,
        login_url: '/api/auth/sso/login',
        logout_url: '',
      };
    }
  },

  exchangeSSOTicket: async (ticket) => {
    const res = await client.post('/auth/sso/exchange', { ticket });
    if (res.data?.token) {
      localStorage.setItem('godns_token', res.data.token);
    }
    return res.data;
  },

  // Dashboard Summary
  getStats: async () => {
    try {
      const res = await client.get('/dashboard/stats');
      return res.data;
    } catch (err) {
      return {
        total_domains: 0,
        normal_count: 0,
        expiring_30: 0,
        expiring_7: 0,
        expired_count: 0,
        check_failed: 0,
        unregistered: 0,
        active_channels: 0,
        total_alerts: 0,
        total_providers: 0,
      };
    }
  },

  // Categories
  getGroupStats: async () => {
    try {
      const res = await client.get('/groups/stats');
      return res.data;
    } catch (err) {
      return [];
    }
  },

  addCategory: async (parentName, subName) => {
    const res = await client.post('/categories', {
      parent_name: parentName,
      sub_name: subName
    });
    return res.data;
  },

  renameCategory: async (parentName, oldSubName, newSubName) => {
    const res = await client.put('/categories', {
      parent_name: parentName,
      old_sub_name: oldSubName,
      new_sub_name: newSubName
    });
    return res.data;
  },

  deleteCategory: async (parentName, subName) => {
    const res = await client.delete('/categories', {
      params: { parent_name: parentName, sub_name: subName }
    });
    return res.data;
  },

  // Domain Categories (业务域名分类管理)
  getDomainCategories: async () => {
    try {
      const res = await client.get('/domain-categories');
      return res.data;
    } catch (err) {
      return [];
    }
  },

  createDomainCategory: async (data) => {
    const res = await client.post('/domain-categories', data);
    return res.data;
  },

  updateDomainCategory: async (id, data) => {
    const res = await client.put(`/domain-categories/${id}`, data);
    return res.data;
  },

  deleteDomainCategory: async (id) => {
    const res = await client.delete(`/domain-categories/${id}`);
    return res.data;
  },

  // SSL Certificate Monitoring
  checkDomainCert: async (id) => {
    const res = await client.post(`/domains/${id}/check-cert`);
    return res.data;
  },

  runCertCheckNow: async () => {
    const res = await client.post('/cron/run-cert-now');
    return res.data;
  },

  updateCertSchedule: async (expression, enabled) => {
    const res = await client.post('/cron/cert-schedule', { expression, enabled });
    return res.data;
  },

  // Domains
  getDomains: async (params = {}) => {
    try {
      const res = await client.get('/domains', { params });
      return res.data;
    } catch (err) {
      return {
        domains: [],
        groups: [],
      };
    }
  },

  addDomain: async (data) => {
    const res = await client.post('/domains', data);
    return res.data;
  },

  batchAddDomains: async (data) => {
    const res = await client.post('/domains/batch', data);
    return res.data;
  },

  importExcelDomains: async (formData) => {
    const res = await client.post('/domains/import-excel', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
    return res.data;
  },

  exportExcelDomains: async (params = {}) => {
    const res = await client.get('/domains/export-excel', {
      params,
      responseType: 'blob',
    });
    const url = window.URL.createObjectURL(new Blob([res.data]));
    const link = document.createElement('a');
    link.href = url;
    link.setAttribute('download', `GoDNS_Domains_${new Date().toISOString().slice(0,10)}.xlsx`);
    document.body.appendChild(link);
    link.click();
    link.remove();
    window.URL.revokeObjectURL(url);
  },

  downloadExcelTemplate: async () => {
    const res = await client.get('/domains/excel-template', {
      responseType: 'blob',
    });
    const url = window.URL.createObjectURL(new Blob([res.data]));
    const link = document.createElement('a');
    link.href = url;
    link.setAttribute('download', 'GoDNS_Domain_Import_Template.xlsx');
    document.body.appendChild(link);
    link.click();
    link.remove();
    window.URL.revokeObjectURL(url);
  },

  updateDomain: async (id, data) => {
    const res = await client.put(`/domains/${id}`, data);
    return res.data;
  },

  deleteDomain: async (id) => {
    const res = await client.delete(`/domains/${id}`);
    return res.data;
  },

  refreshDomain: async (id) => {
    const res = await client.post(`/domains/${id}/refresh`);
    return res.data;
  },

  refreshAllDomains: async () => {
    const res = await client.post('/domains/refresh-all');
    return res.data;
  },

  // DNS & CDN Provider Accounts (Simplified without Access Key)
  getProviders: async (category = '') => {
    try {
      const res = await client.get('/providers', { params: { category } });
      return res.data;
    } catch (err) {
      return [];
    }
  },

  addProvider: async (data) => {
    const res = await client.post('/providers', data);
    return res.data;
  },

  updateProvider: async (id, data) => {
    const res = await client.put(`/providers/${id}`, data);
    return res.data;
  },

  deleteProvider: async (id) => {
    const res = await client.delete(`/providers/${id}`);
    return res.data;
  },

  // Alert Channels
  getChannels: async () => {
    try {
      const res = await client.get('/channels');
      return res.data;
    } catch (err) {
      return [];
    }
  },

  addChannel: async (data) => {
    const res = await client.post('/channels', data);
    return res.data;
  },

  updateChannel: async (id, data) => {
    const res = await client.put(`/channels/${id}`, data);
    return res.data;
  },

  deleteChannel: async (id) => {
    const res = await client.delete(`/channels/${id}`);
    return res.data;
  },

  testChannel: async (id) => {
    const res = await client.post(`/channels/${id}/test`);
    return res.data;
  },

  // Logs
  getAlertLogs: async () => {
    try {
      const res = await client.get('/logs/alerts');
      return res.data;
    } catch (err) {
      return [];
    }
  },

  getCheckLogs: async () => {
    try {
      const res = await client.get('/logs/checks');
      return res.data;
    } catch (err) {
      return [];
    }
  },

  queryWhois: async (domain) => {
    const res = await client.get('/whois/query', { params: { domain } });
    return res.data;
  },

  // Scheduled Tasks / Cron Settings
  getCronStatus: async () => {
    try {
      const res = await client.get('/cron/status');
      return res.data;
    } catch (err) {
      return {
        success: false,
        data: null,
      };
    }
  },

  // Scheduled Tasks — WHOIS check cron
  updateWhoisSchedule: async (expression, enabled) => {
    const res = await client.post('/cron/schedule', { expression, enabled });
    return res.data;
  },

  runCronNow: async () => {
    const res = await client.post('/cron/run-now');
    return res.data;
  },

  // Scheduled Tasks — Alert push cron
  updateAlertSchedule: async (expression, enabled) => {
    const res = await client.post('/cron/alert-schedule', { expression, enabled });
    return res.data;
  },

  runAlertNow: async () => {
    const res = await client.post('/cron/run-alert-now');
    return res.data;
  },

  updateBackupSchedule: async (expression, enabled) => {
    const res = await client.post('/cron/backup-schedule', { expression, enabled });
    return res.data;
  },

  runBackupNow: async () => {
    const res = await client.post('/cron/run-backup-now');
    return res.data;
  },
};
