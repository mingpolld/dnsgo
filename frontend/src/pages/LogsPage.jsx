import React, { useState } from 'react';
import { History, Bell, CheckCircle2, AlertOctagon, Terminal } from 'lucide-react';

export default function LogsPage({ alertLogs, checkLogs }) {
  const [activeTab, setActiveTab] = useState('alerts'); // 'alerts' or 'checks'

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="glass-panel p-6 rounded-2xl flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div>
          <h2 className="text-xl font-bold text-white tracking-wide">系统审计与日志 History Logs</h2>
          <p className="text-xs text-slate-400 mt-1">
            包含域名 WHOIS/RDAP 到期时间巡检轨迹及全通道告警推送投递明细记录。
          </p>
        </div>

        {/* Tab Buttons */}
        <div className="flex bg-slate-900 border border-slate-800 p-1 rounded-xl">
          <button
            onClick={() => setActiveTab('alerts')}
            className={`px-4 py-1.5 rounded-lg text-xs font-medium transition-all ${
              activeTab === 'alerts'
                ? 'bg-blue-600 text-white shadow'
                : 'text-slate-400 hover:text-slate-200'
            }`}
          >
            告警推送日志 ({alertLogs.length})
          </button>
          <button
            onClick={() => setActiveTab('checks')}
            className={`px-4 py-1.5 rounded-lg text-xs font-medium transition-all ${
              activeTab === 'checks'
                ? 'bg-blue-600 text-white shadow'
                : 'text-slate-400 hover:text-slate-200'
            }`}
          >
            WHOIS 巡检日志 ({checkLogs.length})
          </button>
        </div>
      </div>

      {/* Logs Table */}
      <div className="glass-panel rounded-2xl overflow-hidden border border-slate-800">
        <div className="overflow-x-auto">
          {activeTab === 'alerts' ? (
            <table className="w-full text-left border-collapse text-sm">
              <thead>
                <tr className="bg-slate-900/80 border-b border-slate-800 text-slate-400 text-xs uppercase font-medium">
                  <th className="py-3 px-4">域名 Domain</th>
                  <th className="py-3 px-4">通道名称 Channel</th>
                  <th className="py-3 px-4">到期天数 Days</th>
                  <th className="py-3 px-4">推送消息内容 Message</th>
                  <th className="py-3 px-4">投递状态 Status</th>
                  <th className="py-3 px-4">时间 Timestamp</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/60">
                {alertLogs.map((log) => (
                  <tr key={log.id} className="hover:bg-slate-800/40 text-slate-300">
                    <td className="py-3 px-4 font-mono font-medium text-white">{log.domain_name}</td>
                    <td className="py-3 px-4 text-xs text-slate-300">{log.channel_name}</td>
                    <td className="py-3 px-4 font-mono text-amber-400 font-medium">{log.expiry_days} 天</td>
                    <td className="py-3 px-4 text-xs text-slate-400 max-w-md truncate">{log.message}</td>
                    <td className="py-3 px-4">
                      {log.status === 'success' ? (
                        <span className="inline-flex items-center space-x-1 text-xs text-emerald-400 bg-emerald-500/10 px-2 py-0.5 rounded border border-emerald-500/20">
                          <CheckCircle2 className="w-3 h-3" />
                          <span>发送成功</span>
                        </span>
                      ) : (
                        <span className="inline-flex items-center space-x-1 text-xs text-rose-400 bg-rose-500/10 px-2 py-0.5 rounded border border-rose-500/20">
                          <AlertOctagon className="w-3 h-3" />
                          <span>发送失败</span>
                        </span>
                      )}
                    </td>
                    <td className="py-3 px-4 text-xs text-slate-500 font-mono">
                      {log.sent_at ? new Date(log.sent_at).toLocaleString() : '未记录'}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          ) : (
            <table className="w-full text-left border-collapse text-sm">
              <thead>
                <tr className="bg-slate-900/80 border-b border-slate-800 text-slate-400 text-xs uppercase font-medium">
                  <th className="py-3 px-4">域名 Domain</th>
                  <th className="py-3 px-4">巡检结果 Status</th>
                  <th className="py-3 px-4">到期天数 Days</th>
                  <th className="py-3 px-4">巡检明细 Details</th>
                  <th className="py-3 px-4">检查时间 Timestamp</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800/60">
                {checkLogs.map((log) => (
                  <tr key={log.id} className="hover:bg-slate-800/40 text-slate-300">
                    <td className="py-3 px-4 font-mono font-medium text-white">{log.domain_name}</td>
                    <td className="py-3 px-4">
                      {log.status === 'success' ? (
                        <span className="text-xs text-emerald-400 bg-emerald-500/10 px-2 py-0.5 rounded border border-emerald-500/20">
                          解析成功
                        </span>
                      ) : (
                        <span className="text-xs text-rose-400 bg-rose-500/10 px-2 py-0.5 rounded border border-rose-500/20">
                          解析失败
                        </span>
                      )}
                    </td>
                    <td className="py-3 px-4 font-mono text-cyan-400">{log.expiry_days} 天</td>
                    <td className="py-3 px-4 text-xs text-slate-400">{log.details}</td>
                    <td className="py-3 px-4 text-xs text-slate-500 font-mono">
                      {log.checked_at ? new Date(log.checked_at).toLocaleString() : '未记录'}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>
    </div>
  );
}
