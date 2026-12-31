import React from 'react';
import { Plus, Bell, Send, Mail, MessageSquare, Bot, Globe, CheckCircle2, XCircle } from 'lucide-react';

export default function ChannelsPage({ channels, onOpenModal, onDelete, onTest }) {
  const getChannelIcon = (type) => {
    switch (type) {
      case 'email':
        return <Mail className="w-5 h-5 text-blue-400" />;
      case 'telegram':
        return <Bot className="w-5 h-5 text-sky-400" />;
      case 'dingtalk':
        return <MessageSquare className="w-5 h-5 text-cyan-400" />;
      case 'feishu':
        return <Send className="w-5 h-5 text-emerald-400" />;
      case 'wechat':
        return <MessageSquare className="w-5 h-5 text-green-400" />;
      default:
        return <Globe className="w-5 h-5 text-purple-400" />;
    }
  };

  return (
    <div className="space-y-6">
      {/* Top Banner */}
      <div className="glass-panel p-6 rounded-2xl flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div>
          <h2 className="text-xl font-bold text-white tracking-wide">告警推送通道 Alert Channels</h2>
          <p className="text-xs text-slate-400 mt-1">
            配置到期提醒通知的投递渠道（支持 Email SMTP、钉钉/飞书/企微机器人、Telegram及自定义 Webhook）。
          </p>
        </div>
        <button
          onClick={() => onOpenModal(null)}
          className="flex items-center space-x-2 bg-purple-600 hover:bg-purple-500 text-white px-4 py-2 rounded-xl text-sm font-medium transition-all shadow-lg shadow-purple-600/20"
        >
          <Plus className="w-4 h-4" />
          <span>新建告警通道</span>
        </button>
      </div>

      {/* Channels Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        {channels.map((channel) => (
          <div
            key={channel.id}
            className="p-5 rounded-2xl glass-card border border-slate-800 flex flex-col justify-between space-y-4"
          >
            <div className="flex items-start justify-between">
              <div className="flex items-center space-x-3">
                <div className="p-2.5 rounded-xl bg-slate-900 border border-slate-800">
                  {getChannelIcon(channel.type)}
                </div>
                <div>
                  <h4 className="font-bold text-white text-sm">{channel.name}</h4>
                  <span className="text-[11px] font-mono text-slate-400 uppercase">
                    {channel.type}
                  </span>
                </div>
              </div>

              {channel.enabled ? (
                <span className="inline-flex items-center space-x-1 px-2 py-0.5 rounded-full text-[11px] font-medium bg-emerald-500/10 text-emerald-400 border border-emerald-500/30">
                  <CheckCircle2 className="w-3 h-3" />
                  <span>已启用</span>
                </span>
              ) : (
                <span className="inline-flex items-center space-x-1 px-2 py-0.5 rounded-full text-[11px] font-medium bg-slate-800 text-slate-400 border border-slate-700">
                  <XCircle className="w-3 h-3" />
                  <span>已停用</span>
                </span>
              )}
            </div>

            {/* Config JSON preview */}
            <div className="p-3 rounded-xl bg-slate-950 border border-slate-800/80 text-[11px] font-mono text-slate-400 truncate">
              {channel.config_json || '{}'}
            </div>

            {/* Card Footer Actions */}
            <div className="pt-2 border-t border-slate-800/60 flex items-center justify-between">
              <button
                onClick={() => onTest(channel.id)}
                className="text-xs text-purple-400 hover:text-purple-300 font-medium"
              >
                发送测试数据包
              </button>
              <div className="flex items-center space-x-2">
                <button
                  onClick={() => onOpenModal(channel)}
                  className="text-xs text-slate-300 hover:text-white px-2 py-1 rounded bg-slate-800"
                >
                  编辑
                </button>
                <button
                  onClick={() => onDelete(channel.id)}
                  className="text-xs text-rose-400 hover:text-rose-300 px-2 py-1 rounded bg-rose-500/10"
                >
                  删除
                </button>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
