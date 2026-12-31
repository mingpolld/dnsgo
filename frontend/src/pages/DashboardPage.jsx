import React from 'react';
import StatsCards from '../components/StatsCards';
import { ShieldAlert, Sparkles, ArrowRight, Server, BellRing, Globe } from 'lucide-react';

export default function DashboardPage({ stats, onNavigate, onOpenAddModal }) {
  const expiringSoonCount = stats?.expiring_30 || 0;

  return (
    <div className="space-y-6">
      {/* Alert Banner if expiring domains exist */}
      {expiringSoonCount > 0 && (
        <div className="p-4 rounded-2xl bg-gradient-to-r from-amber-500/15 via-amber-500/10 to-transparent border border-amber-500/30 flex items-center justify-between">
          <div className="flex items-center space-x-3">
            <div className="p-2 rounded-xl bg-amber-500/20 text-amber-400">
              <ShieldAlert className="w-5 h-5 animate-bounce" />
            </div>
            <div>
              <h4 className="font-bold text-amber-300 text-sm">
                域名到期风险提醒 Notification
              </h4>
              <p className="text-xs text-amber-200/80 mt-0.5">
                当前检测到有 <strong className="font-mono text-amber-400 text-sm">{expiringSoonCount}</strong> 个域名即将在 30 天内到期！请及时办理续费。
              </p>
            </div>
          </div>
          <button
            onClick={() => onNavigate('domains', 'expiring_soon')}
            className="hidden sm:flex items-center space-x-1.5 px-3.5 py-1.5 rounded-xl bg-amber-500/20 hover:bg-amber-500/30 text-amber-300 border border-amber-500/30 text-xs font-medium transition-colors cursor-pointer"
          >
            <span>去域名库续费 ({expiringSoonCount}个)</span>
            <ArrowRight className="w-3.5 h-3.5" />
          </button>
        </div>
      )}

      {/* Main Metrics Cards */}
      <StatsCards stats={stats} onCardClick={onNavigate} />

      {/* System Status & Navigation Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4 pt-2">
        {/* Domain Library Entrance */}
        <div className="p-6 rounded-2xl glass-card border border-slate-800 flex flex-col justify-between space-y-4">
          <div className="flex items-center justify-between">
            <div className="p-3 rounded-xl bg-blue-500/10 text-blue-400 border border-blue-500/20">
              <Globe className="w-6 h-6" />
            </div>
            <span className="text-xs font-mono text-blue-400 bg-blue-500/10 px-2 py-0.5 rounded border border-blue-500/20">
              {stats?.total_domains || 0} 个监控中
            </span>
          </div>
          <div>
            <h3 className="font-bold text-white text-base">域名资产监控库</h3>
            <p className="text-xs text-slate-400 mt-1 leading-relaxed">
              集中管理所有业务域名的到期倒计时、WHOIS 变更及绑定 DNS/CDN 账号。
            </p>
          </div>
          <button
            onClick={() => onNavigate('domains')}
            className="w-full py-2.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-xs font-medium text-slate-200 hover:text-white flex items-center justify-center space-x-1.5 transition-all"
          >
            <span>进入域名监控库</span>
            <ArrowRight className="w-3.5 h-3.5" />
          </button>
        </div>

        {/* Vendors Accounts Entrance */}
        <div className="p-6 rounded-2xl glass-card border border-slate-800 flex flex-col justify-between space-y-4">
          <div className="flex items-center justify-between">
            <div className="p-3 rounded-xl bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
              <Server className="w-6 h-6" />
            </div>
            <span className="text-xs font-mono text-emerald-400 bg-emerald-500/10 px-2 py-0.5 rounded border border-emerald-500/20">
              {stats?.total_providers || 0} 个已配置
            </span>
          </div>
          <div>
            <h3 className="font-bold text-white text-base">自定义 DNS & CDN 服务商</h3>
            <p className="text-xs text-slate-400 mt-1 leading-relaxed">
              配置服务商名称及官方登录网址，一键跳转第三方管理控制台。
            </p>
          </div>
          <button
            onClick={() => onNavigate('providers')}
            className="w-full py-2.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-xs font-medium text-slate-200 hover:text-white flex items-center justify-center space-x-1.5 transition-all"
          >
            <span>管理服务商账号</span>
            <ArrowRight className="w-3.5 h-3.5" />
          </button>
        </div>

        {/* Alert Channels Entrance */}
        <div className="p-6 rounded-2xl glass-card border border-slate-800 flex flex-col justify-between space-y-4">
          <div className="flex items-center justify-between">
            <div className="p-3 rounded-xl bg-purple-500/10 text-purple-400 border border-purple-500/20">
              <BellRing className="w-6 h-6" />
            </div>
            <span className="text-xs font-mono text-purple-400 bg-purple-500/10 px-2 py-0.5 rounded border border-purple-500/20">
              {stats?.active_channels || 0} 个已启用
            </span>
          </div>
          <div>
            <h3 className="font-bold text-white text-base">告警通知通道</h3>
            <p className="text-xs text-slate-400 mt-1 leading-relaxed">
              配置 Email、钉钉、飞书、企业微信及 Webhook 到期推送消息连通性。
            </p>
          </div>
          <button
            onClick={() => onNavigate('channels')}
            className="w-full py-2.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-xs font-medium text-slate-200 hover:text-white flex items-center justify-center space-x-1.5 transition-all"
          >
            <span>配置告警通道</span>
            <ArrowRight className="w-3.5 h-3.5" />
          </button>
        </div>
      </div>
    </div>
  );
}
