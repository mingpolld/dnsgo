import React, { useState, useEffect } from 'react';
import { Globe, Eye, EyeOff, LogIn, ShieldCheck, KeyRound, Loader2 } from 'lucide-react';
import { api } from '../services/api';

export default function LoginPage({
  onLoginSuccess,
  ssoError = '',
  onClearSsoError,
  loggedOut = false,
  onSsoConfigLoaded,
}) {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const [ssoConfig, setSsoConfig] = useState({
    enabled: false,
    provider_name: 'SSO 统一登录',
    disable_local_login: false,
    auto_redirect: false,
    login_url: '/api/auth/sso/login',
    logout_url: '',
  });
  const [ssoConfigLoading, setSsoConfigLoading] = useState(true);
  const [ssoRedirecting, setSsoRedirecting] = useState(false);

  useEffect(() => {
    let active = true;
    const loadSSOConfig = async () => {
      try {
        const cfg = await api.getSSOConfig();
        if (!active) return;
        const normalized = {
          enabled: !!cfg?.enabled,
          provider_name: cfg?.provider_name || 'SSO 统一登录',
          disable_local_login: !!cfg?.disable_local_login,
          auto_redirect: !!cfg?.auto_redirect,
          login_url: cfg?.login_url || '/api/auth/sso/login',
          logout_url: cfg?.logout_url || '',
        };
        setSsoConfig(normalized);
        if (onSsoConfigLoaded) {
          onSsoConfigLoaded(normalized);
        }
        if (normalized.enabled && normalized.auto_redirect && !ssoError && !loggedOut) {
          setSsoRedirecting(true);
          window.location.href = normalized.login_url;
        }
      } finally {
        if (active) setSsoConfigLoading(false);
      }
    };
    loadSSOConfig();
    return () => {
      active = false;
    };
  }, []);

  const clearErrors = () => {
    setError('');
    if (onClearSsoError && ssoError) {
      onClearSsoError();
    }
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!username.trim() || !password.trim()) {
      setError('请填写账号和密码');
      return;
    }
    setLoading(true);
    clearErrors();
    try {
      const res = await api.login(username.trim(), password);
      if (res && res.token) {
        onLoginSuccess(res);
      } else {
        setError('登录失败，请检查账号或密码');
      }
    } catch (err) {
      const msg = err?.response?.data?.error || '账号或密码错误，请重试';
      setError(msg);
    } finally {
      setLoading(false);
    }
  };

  const handleSSOLogin = () => {
    clearErrors();
    setSsoRedirecting(true);
    window.location.href = ssoConfig.login_url || '/api/auth/sso/login';
  };

  const disableLocalLogin = ssoConfig.enabled && ssoConfig.disable_local_login;
  const displayError = error || ssoError;

  return (
    <div className="min-h-screen bg-slate-950 flex items-center justify-center p-4 relative overflow-hidden">
      {/* Background decorative blobs */}
      <div className="absolute inset-0 overflow-hidden pointer-events-none">
        <div className="absolute -top-40 -right-40 w-96 h-96 bg-blue-600/10 rounded-full blur-3xl" />
        <div className="absolute -bottom-40 -left-40 w-96 h-96 bg-indigo-600/10 rounded-full blur-3xl" />
        <div className="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[600px] h-[600px] bg-slate-800/20 rounded-full blur-3xl" />
      </div>

      <div className="w-full max-w-md relative z-10">
        {/* Logo & Title */}
        <div className="text-center mb-8">
          <div className="inline-flex items-center justify-center w-16 h-16 rounded-2xl bg-gradient-to-br from-blue-600 to-indigo-700 shadow-xl shadow-blue-600/30 mb-4">
            <Globe className="w-8 h-8 text-white" />
          </div>
          <h1 className="text-2xl font-bold text-white tracking-tight">GoDNS 域名监控系统</h1>
          <p className="text-sm text-slate-400 mt-1">Domain Expiration Remind Engine</p>
        </div>

        {/* Login Card */}
        <div className="glass-panel border border-slate-700/80 rounded-2xl p-8 shadow-2xl">
          <div className="flex items-center space-x-2 mb-6">
            <ShieldCheck className="w-5 h-5 text-blue-400" />
            <h2 className="text-base font-semibold text-white">
              {disableLocalLogin ? '单点登录认证' : '管理员登录'}
            </h2>
          </div>

          {ssoConfigLoading ? (
            <div className="py-10 flex flex-col items-center justify-center space-y-3 text-slate-400">
              <Loader2 className="w-6 h-6 animate-spin text-blue-400" />
              <span className="text-xs">正在加载登录配置...</span>
            </div>
          ) : ssoRedirecting ? (
            <div className="py-10 flex flex-col items-center justify-center space-y-3 text-slate-300">
              <Loader2 className="w-7 h-7 animate-spin text-blue-400" />
              <span className="text-sm font-medium">正在跳转至 {ssoConfig.provider_name}...</span>
              <span className="text-xs text-slate-500">请稍候，即将前往身份认证平台</span>
            </div>
          ) : (
            <>
              {loggedOut && !displayError && (
                <div className="mb-5 text-xs text-slate-300 bg-slate-800/70 border border-slate-700/80 rounded-xl px-3.5 py-2.5 text-center">
                  您已安全退出登录
                </div>
              )}

              {/* Local password login form */}
              {!disableLocalLogin && (
                <form onSubmit={handleSubmit} className="space-y-5">
                  {/* Username */}
                  <div className="space-y-1.5">
                    <label className="text-xs font-medium text-slate-300 block">账号 Username</label>
                    <input
                      id="login-username"
                      type="text"
                      value={username}
                      onChange={(e) => { setUsername(e.target.value); clearErrors(); }}
                      placeholder="请输入管理账号"
                      autoComplete="username"
                      autoFocus
                      disabled={loading}
                      className="w-full bg-slate-900/80 border border-slate-700 rounded-xl px-4 py-2.5 text-sm text-white placeholder-slate-500 focus:outline-none focus:border-blue-500 focus:ring-1 focus:ring-blue-500/40 transition-all disabled:opacity-60"
                    />
                  </div>

                  {/* Password */}
                  <div className="space-y-1.5">
                    <label className="text-xs font-medium text-slate-300 block">密码 Password</label>
                    <div className="relative">
                      <input
                        id="login-password"
                        type={showPassword ? 'text' : 'password'}
                        value={password}
                        onChange={(e) => { setPassword(e.target.value); clearErrors(); }}
                        placeholder="请输入登录密码"
                        autoComplete="current-password"
                        disabled={loading}
                        className="w-full bg-slate-900/80 border border-slate-700 rounded-xl px-4 py-2.5 pr-10 text-sm text-white placeholder-slate-500 focus:outline-none focus:border-blue-500 focus:ring-1 focus:ring-blue-500/40 transition-all disabled:opacity-60"
                      />
                      <button
                        type="button"
                        onClick={() => setShowPassword(!showPassword)}
                        className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-200 transition-colors cursor-pointer"
                        tabIndex={-1}
                      >
                        {showPassword ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                      </button>
                    </div>
                  </div>

                  {/* Error */}
                  {displayError && (
                    <div className="text-xs text-rose-400 bg-rose-500/10 border border-rose-500/30 rounded-xl px-3.5 py-2.5 break-words">
                      {displayError}
                    </div>
                  )}

                  {/* Submit Button */}
                  <button
                    id="login-submit"
                    type="submit"
                    disabled={loading}
                    className="w-full flex items-center justify-center space-x-2 bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-500 hover:to-indigo-500 text-white py-2.5 rounded-xl text-sm font-medium transition-all shadow-lg shadow-blue-600/25 disabled:opacity-60 disabled:cursor-not-allowed cursor-pointer"
                  >
                    <LogIn className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} />
                    <span>{loading ? '登录中...' : '立即登录'}</span>
                  </button>
                </form>
              )}

              {/* SSO-only error box when local form is hidden */}
              {disableLocalLogin && displayError && (
                <div className="mb-5 text-xs text-rose-400 bg-rose-500/10 border border-rose-500/30 rounded-xl px-3.5 py-2.5 break-words">
                  {displayError}
                </div>
              )}

              {/* SSO Login Section */}
              {ssoConfig.enabled && (
                <div className={disableLocalLogin ? 'space-y-4' : 'mt-5 space-y-4'}>
                  {!disableLocalLogin && (
                    <div className="relative flex items-center">
                      <div className="flex-grow border-t border-slate-800" />
                      <span className="shrink-0 mx-3 text-[11px] text-slate-500">或使用单点登录</span>
                      <div className="flex-grow border-t border-slate-800" />
                    </div>
                  )}

                  {disableLocalLogin && (
                    <p className="text-xs text-slate-400 leading-relaxed">
                      当前系统已启用统一单点登录，请点击下方按钮通过身份认证平台完成登录。
                    </p>
                  )}

                  <button
                    id="sso-login-btn"
                    type="button"
                    onClick={handleSSOLogin}
                    disabled={loading || ssoRedirecting}
                    className={`w-full flex items-center justify-center space-x-2 py-2.5 rounded-xl text-sm font-medium transition-all disabled:opacity-60 disabled:cursor-not-allowed cursor-pointer ${
                      disableLocalLogin
                        ? 'bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-500 hover:to-indigo-500 text-white shadow-lg shadow-blue-600/25'
                        : 'bg-slate-900/90 hover:bg-slate-800 text-slate-100 border border-slate-700 hover:border-blue-500/50 shadow-sm'
                    }`}
                  >
                    <KeyRound className="w-4 h-4 text-blue-400" />
                    <span>使用 {ssoConfig.provider_name} 登录</span>
                  </button>
                </div>
              )}

              {/* Default credential hint (only shown when local login is enabled) */}
              {!disableLocalLogin && (
                <div className="mt-6 pt-5 border-t border-slate-800">
                  <p className="text-[11px] text-slate-500 text-center">
                    初始账号 <span className="text-slate-400 font-mono">admin</span>
                    &nbsp;/&nbsp;
                    初始密码 <span className="text-slate-400 font-mono">admin123</span>
                  </p>
                </div>
              )}
            </>
          )}
        </div>

        <p className="text-center text-[11px] text-slate-600 mt-6">
          © 2026 GoDNS Remind Engine · Golang Backend + React Frontend
        </p>
      </div>
    </div>
  );
}
