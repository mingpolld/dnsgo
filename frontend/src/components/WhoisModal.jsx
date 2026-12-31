import React from 'react';
import { X, Globe, Calendar, Server, Shield, FileText } from 'lucide-react';

export default function WhoisModal({ domain, onClose }) {
  if (!domain) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/80 backdrop-blur-sm animate-fadeIn">
      <div className="bg-slate-900 border border-slate-800 rounded-2xl w-full max-w-2xl overflow-hidden shadow-2xl flex flex-col max-h-[85vh]">
        {/* Header */}
        <div className="px-6 py-4 border-b border-slate-800 flex items-center justify-between bg-slate-900/90">
          <div className="flex items-center space-x-3">
            <div className="w-8 h-8 rounded-lg bg-cyan-500/10 text-cyan-400 flex items-center justify-center">
              <Globe className="w-4 h-4" />
            </div>
            <div>
              <div className="flex items-center space-x-2">
                <h3 className="font-bold text-white text-base font-mono">{domain.domain_name}</h3>
                {domain.root_domain && domain.root_domain !== domain.domain_name && (
                  <span className="text-[10px] font-mono px-2 py-0.5 rounded bg-blue-500/15 text-blue-300 border border-blue-500/30">
                    根域名: {domain.root_domain}
                  </span>
                )}
              </div>
              <p className="text-xs text-slate-400">WHOIS / RDAP 权威查询分析报告 (二级及以上子域名自动查询根域名)</p>
            </div>
          </div>
          <button onClick={onClose} className="text-slate-400 hover:text-white transition-colors">
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Content Body */}
        <div className="p-6 overflow-y-auto space-y-6">
          {/* Key Metric Grid */}
          <div className="grid grid-cols-2 sm:grid-cols-3 gap-3">
            <div className="p-3.5 rounded-xl bg-slate-950/60 border border-slate-800">
              <span className="text-[11px] text-slate-400 block mb-1">到期时间 Expiration</span>
              <span className="text-sm font-semibold font-mono text-cyan-400">
                {typeof domain.expiration_date === 'string' && !domain.expiration_date.startsWith('0001')
                  ? domain.expiration_date.split('T')[0]
                  : '未知'}
              </span>
            </div>

            <div className="p-3.5 rounded-xl bg-slate-950/60 border border-slate-800">
              <span className="text-[11px] text-slate-400 block mb-1">剩余天数 Days Left</span>
              <span
                className={`text-sm font-semibold font-mono ${
                  domain.days_remaining <= 30 ? 'text-amber-400' : 'text-emerald-400'
                }`}
              >
                {domain.days_remaining || 0} 天
              </span>
            </div>

            <div className="p-3.5 rounded-xl bg-slate-950/60 border border-slate-800">
              <span className="text-[11px] text-slate-400 block mb-1">创建日期 Registration</span>
              <span className="text-sm font-semibold font-mono text-slate-300">
                {typeof domain.creation_date === 'string' && !domain.creation_date.startsWith('0001')
                  ? domain.creation_date.split('T')[0]
                  : '未知'}
              </span>
            </div>
          </div>

          {/* Registrar & Nameservers */}
          <div className="space-y-3">
            <div className="flex items-center space-x-2 text-xs font-semibold text-slate-300 uppercase tracking-wider">
              <Server className="w-3.5 h-3.5 text-blue-400" />
              <span>注册商 & DNS 解析服务器</span>
            </div>
            <div className="p-4 rounded-xl bg-slate-950/80 border border-slate-800 space-y-2 text-xs">
              <div className="flex justify-between border-b border-slate-800 pb-2">
                <span className="text-slate-400">所属注册商 Registrar:</span>
                <span className="text-slate-200 font-medium">{domain.registrar || '未知'}</span>
              </div>
              <div className="flex justify-between pt-1">
                <span className="text-slate-400">DNS 服务器 Nameservers:</span>
                <span className="text-slate-300 font-mono text-right">
                  {domain.name_servers || '暂无DNS数据'}
                </span>
              </div>
            </div>
          </div>

          {/* Raw Text */}
          <div className="space-y-2">
            <div className="flex items-center space-x-2 text-xs font-semibold text-slate-300 uppercase tracking-wider">
              <FileText className="w-3.5 h-3.5 text-purple-400" />
              <span>原始 WHOIS Response 数据</span>
            </div>
            <pre className="p-4 rounded-xl bg-slate-950 border border-slate-800 text-xs font-mono text-slate-300 overflow-x-auto max-h-60 leading-relaxed whitespace-pre-wrap">
              {domain.raw_whois || '暂无原始 WHOIS 响应文本'}
            </pre>
          </div>
        </div>

        {/* Footer */}
        <div className="px-6 py-3 border-t border-slate-800 bg-slate-900/90 flex justify-end">
          <button
            onClick={onClose}
            className="px-4 py-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-xs text-white transition-colors font-medium"
          >
            关闭窗口
          </button>
        </div>
      </div>
    </div>
  );
}
