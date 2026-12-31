import React from 'react';
import { Globe, AlertTriangle, ShieldCheck, Clock, AlertOctagon, Send, HelpCircle } from 'lucide-react';

export default function StatsCards({ stats, onCardClick }) {
  const cards = [
    {
      title: '总监控域名',
      value: stats?.total_domains || 0,
      sub: '全量包含监控',
      icon: Globe,
      color: 'from-blue-500/20 to-blue-600/5 text-blue-400 border-blue-500/30',
      iconBg: 'bg-blue-500/10 text-blue-400',
      statusFilter: '',
      tab: 'domains',
    },
    {
      title: '状态正常 (30天+)',
      value: stats?.normal_count || 0,
      sub: '有效期充裕',
      icon: ShieldCheck,
      color: 'from-emerald-500/20 to-emerald-600/5 text-emerald-400 border-emerald-500/30',
      iconBg: 'bg-emerald-500/10 text-emerald-400',
      statusFilter: 'normal',
      tab: 'domains',
    },
    {
      title: '即将到期 (30天内)',
      value: stats?.expiring_30 || 0,
      sub: `包含 7 天内紧急: ${stats?.expiring_7 || 0} 个`,
      icon: Clock,
      color: 'from-amber-500/20 to-amber-600/5 text-amber-400 border-amber-500/30',
      iconBg: 'bg-amber-500/10 text-amber-400',
      statusFilter: 'expiring_soon',
      tab: 'domains',
    },
    {
      title: '已过期域名',
      value: stats?.expired_count || 0,
      sub: '请确认续费或赎回',
      icon: AlertOctagon,
      color: 'from-rose-500/20 to-rose-600/5 text-rose-400 border-rose-500/30',
      iconBg: 'bg-rose-500/10 text-rose-400',
      statusFilter: 'expired',
      tab: 'domains',
    },
    {
      title: '未注册域名',
      value: stats?.unregistered || 0,
      sub: '未注册或已注销删除',
      icon: HelpCircle,
      color: 'from-purple-500/20 to-purple-600/5 text-purple-400 border-purple-500/30',
      iconBg: 'bg-purple-500/10 text-purple-400',
      statusFilter: 'unregistered',
      tab: 'domains',
    },
    {
      title: '已启用告警通道',
      value: stats?.active_channels || 0,
      sub: '全通道多路由支持',
      icon: Send,
      color: 'from-cyan-500/20 to-cyan-600/5 text-cyan-400 border-cyan-500/30',
      iconBg: 'bg-cyan-500/10 text-cyan-400',
      statusFilter: null,
      tab: 'channels',
    },
  ];

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-4">
      {cards.map((card, idx) => {
        const Icon = card.icon;
        return (
          <div
            key={idx}
            onClick={() => onCardClick && onCardClick(card.tab, card.statusFilter)}
            className={`p-5 rounded-2xl bg-gradient-to-b ${card.color} border glass-card relative overflow-hidden flex flex-col justify-between cursor-pointer hover:scale-[1.02] transition-transform shadow-sm`}
            title={`点击快捷进入 ${card.title} 列表`}
          >
            <div className="flex items-center justify-between">
              <span className="text-xs font-medium text-slate-400">{card.title}</span>
              <div className={`p-2 rounded-xl ${card.iconBg}`}>
                <Icon className="w-5 h-5" />
              </div>
            </div>
            <div className="mt-4">
              <div className="text-3xl font-bold font-mono tracking-tight text-white">{card.value}</div>
              <p className="text-[11px] text-slate-400 mt-1">{card.sub}</p>
            </div>
          </div>
        );
      })}
    </div>
  );
}
