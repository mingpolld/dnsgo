import React from 'react';
import { LayoutDashboard, Globe, FolderTree, Server, BellRing, History, Clock, Cpu, Tags, ShieldCheck } from 'lucide-react';

export default function Sidebar({ activeTab, setActiveTab }) {
  const menuItems = [
    { id: 'dashboard', label: '仪表盘总览', icon: LayoutDashboard, badge: null },
    { id: 'domains', label: '域名监控库', icon: Globe, badge: null },
    { id: 'ssl_certs', label: '域名证书到期监控', icon: ShieldCheck, badge: null },
    { id: 'categories', label: '业务分类管理', icon: FolderTree, badge: null },
    { id: 'domain_categories', label: '域名分类管理', icon: Tags, badge: null },
    { id: 'providers', label: '服务商账号配置', icon: Server, badge: null },
    { id: 'channels', label: '告警通道设置', icon: BellRing, badge: null },
    { id: 'cron', label: '定时任务配置', icon: Clock, badge: null },
    { id: 'logs', label: '巡检与提醒日志', icon: History, badge: null },
  ];

  return (
    <aside className="w-64 border-r border-slate-800/80 glass-panel flex flex-col justify-between shrink-0 p-4 min-h-[calc(100vh-4rem)]">
      <div className="space-y-6">
        <div>
          <p className="px-3 text-[11px] font-semibold uppercase tracking-wider text-slate-500 mb-2">
            主菜单 Navigation
          </p>
          <nav className="space-y-1">
            {menuItems.map((item) => {
              const Icon = item.icon;
              const isActive = activeTab === item.id;
              return (
                <button
                  key={item.id}
                  onClick={() => setActiveTab(item.id)}
                  className={`w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl text-sm font-medium transition-all ${
                    isActive
                      ? 'bg-blue-600/15 text-blue-400 border border-blue-500/30 shadow-sm'
                      : 'text-slate-400 hover:text-slate-200 hover:bg-slate-800/50'
                  }`}
                >
                  <div className="flex items-center space-x-3">
                    <Icon className={`w-4 h-4 ${isActive ? 'text-blue-400' : 'text-slate-500'}`} />
                    <span>{item.label}</span>
                  </div>
                  {item.badge && (
                    <span className="text-[10px] bg-blue-500/20 text-blue-300 font-mono px-2 py-0.5 rounded-md border border-blue-500/20">
                      {item.badge}
                    </span>
                  )}
                </button>
              );
            })}
          </nav>
        </div>

        {/* Engine Status Card */}
        <div className="p-3.5 rounded-xl bg-slate-900/90 border border-slate-800/80 space-y-2">
          <div className="flex items-center justify-between text-xs text-slate-300">
            <span className="flex items-center space-x-1.5 font-medium">
              <Cpu className="w-3.5 h-3.5 text-emerald-400" />
              <span>Cron 巡检引擎</span>
            </span>
            <span className="text-emerald-400 text-[11px] font-mono">Running</span>
          </div>
          <p className="text-[11px] text-slate-400 leading-relaxed">
            支持 DNS 服务商账号 & CDN 加速账号全视角关联管控。
          </p>
        </div>
      </div>

      {/* Footer Info */}
      <div className="pt-4 border-t border-slate-800/60 text-xs text-slate-500 text-center">
        <p>© 2026 GoDNS Remind Engine</p>
        <p className="text-[10px] text-slate-600 mt-0.5">Golang Backend + Node.js Frontend</p>
      </div>
    </aside>
  );
}
