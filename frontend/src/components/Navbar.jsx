import React from 'react';
import { ShieldCheck, RefreshCw, Search, Globe, LogOut } from 'lucide-react';

export default function Navbar({ onRefreshAll, isRefreshing, onOpenWhoisQuery, currentUser, onLogout, onChangePassword }) {
  const initial = (currentUser?.username || 'A').charAt(0).toUpperCase();

  return (
    <header className="h-16 border-b border-slate-800/80 glass-panel sticky top-0 z-30 px-6 flex items-center justify-between">
      {/* Brand / Logo */}
      <div className="flex items-center space-x-3">
        <div className="w-10 h-10 rounded-xl bg-gradient-to-tr from-blue-600 to-cyan-500 flex items-center justify-center shadow-lg shadow-blue-500/20">
          <Globe className="w-6 h-6 text-white" />
        </div>
        <div>
          <div className="flex items-center space-x-2">
            <span className="font-bold text-lg text-white tracking-wide">GoDNS</span>
            <span className="text-[10px] px-2 py-0.5 rounded-full bg-blue-500/10 text-blue-400 font-mono border border-blue-500/20">
              v1.0.0 Pro
            </span>
          </div>
          <p className="text-xs text-slate-400">域名到期智能巡检与全通道提醒系统</p>
        </div>
      </div>

      {/* Action Buttons */}
      <div className="flex items-center space-x-3">
        {/* Direct WHOIS lookup button */}
        <button
          onClick={onOpenWhoisQuery}
          className="flex items-center space-x-2 px-3.5 py-1.5 rounded-lg bg-slate-800/80 hover:bg-slate-700 text-slate-300 hover:text-white border border-slate-700/60 text-sm font-medium transition-all cursor-pointer"
        >
          <Search className="w-4 h-4 text-cyan-400" />
          <span>即时 WHOIS 查询</span>
        </button>

        {/* Global WHOIS refresh button */}
        <button
          onClick={onRefreshAll}
          disabled={isRefreshing}
          className={`flex items-center space-x-2 px-4 py-1.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-white text-sm font-medium transition-all shadow-md shadow-blue-600/20 cursor-pointer ${
            isRefreshing ? 'opacity-70 cursor-not-allowed' : ''
          }`}
        >
          <RefreshCw className={`w-4 h-4 ${isRefreshing ? 'animate-spin' : ''}`} />
          <span>{isRefreshing ? '全网巡检中...' : '触发全量巡检'}</span>
        </button>

        <div className="h-6 w-[1px] bg-slate-800 my-auto" />

        {/* User profile chip with logout */}
        <div className="flex items-center space-x-2 bg-slate-900/80 border border-slate-800 rounded-full py-1 pl-2 pr-1">
          <div className="w-6 h-6 rounded-full bg-blue-500/20 text-blue-400 flex items-center justify-center font-bold text-xs shrink-0">
            {initial}
          </div>
          <span className="text-xs text-slate-300 font-medium">{currentUser?.username || 'Admin'}</span>
          {currentUser?.auth_source === 'sso' && (
            <span className="text-[10px] px-1.5 py-0.5 rounded bg-indigo-500/15 text-indigo-300 border border-indigo-500/30 font-mono">
              SSO
            </span>
          )}
          <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse" />
          
          {onChangePassword && currentUser?.auth_source !== 'sso' && (
            <button
              onClick={onChangePassword}
              title="修改密码"
              className="p-1 rounded-full hover:bg-blue-500/20 text-slate-500 hover:text-blue-400 transition-all cursor-pointer"
            >
              <ShieldCheck className="w-3.5 h-3.5" />
            </button>
          )}

          {onLogout && (
            <button
              onClick={onLogout}
              title="退出登录"
              className="p-1 rounded-full hover:bg-rose-500/20 text-slate-500 hover:text-rose-400 transition-all cursor-pointer"
            >
              <LogOut className="w-3.5 h-3.5" />
            </button>
          )}
        </div>
      </div>
    </header>
  );
}
