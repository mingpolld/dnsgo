import React, { useState } from 'react';
import { Plus, Server, ExternalLink, Trash2, Edit3, CheckCircle2, XCircle, Globe } from 'lucide-react';

export default function ProvidersPage({ providers, onOpenModal, onDelete }) {
  const [activeTab, setActiveTab] = useState('dns'); // 'dns' or 'cdn'

  const dnsProviders = providers.filter((p) => p.category === 'dns');
  const cdnProviders = providers.filter((p) => p.category === 'cdn');

  const currentList = activeTab === 'dns' ? dnsProviders : cdnProviders;

  return (
    <div className="space-y-6">
      {/* Top Banner */}
      <div className="glass-panel p-6 rounded-2xl flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div>
          <h2 className="text-xl font-bold text-white tracking-wide">自定义服务商管理 Provider Management</h2>
          <p className="text-xs text-slate-400 mt-1">
            添加并配置自定义 DNS 解析服务商与 CDN 加速服务商及其官方登录管理网址，方便快捷管理与续费。
          </p>
        </div>

        {/* Tab Buttons */}
        <div className="flex bg-slate-900 border border-slate-800 p-1 rounded-xl">
          <button
            onClick={() => setActiveTab('dns')}
            className={`px-4 py-1.5 rounded-lg text-xs font-medium transition-all ${
              activeTab === 'dns' ? 'bg-emerald-600 text-white shadow' : 'text-slate-400 hover:text-slate-200'
            }`}
          >
            自定义 DNS 服务商 ({dnsProviders.length})
          </button>
          <button
            onClick={() => setActiveTab('cdn')}
            className={`px-4 py-1.5 rounded-lg text-xs font-medium transition-all ${
              activeTab === 'cdn' ? 'bg-emerald-600 text-white shadow' : 'text-slate-400 hover:text-slate-200'
            }`}
          >
            自定义 CDN 服务商 ({cdnProviders.length})
          </button>
        </div>

        <button
          onClick={() => onOpenModal(null, activeTab)}
          className="flex items-center space-x-2 bg-emerald-600 hover:bg-emerald-500 text-white px-4 py-2 rounded-xl text-sm font-medium transition-all shadow-lg shadow-emerald-600/20"
        >
          <Plus className="w-4 h-4" />
          <span>添加{activeTab === 'dns' ? ' DNS ' : ' CDN '}服务商</span>
        </button>
      </div>

      {/* Providers Cards Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        {currentList.length === 0 ? (
          <div className="col-span-full glass-panel py-12 text-center text-slate-500 text-sm">
            暂无配置的自定义{activeTab === 'dns' ? ' DNS ' : ' CDN '}服务商
          </div>
        ) : (
          currentList.map((provider) => (
            <div
              key={provider.id}
              className="p-5 rounded-2xl glass-card border border-slate-800 flex flex-col justify-between space-y-4"
            >
              <div className="flex items-start justify-between">
                <div className="flex items-center space-x-3">
                  <div className="p-2.5 rounded-xl bg-slate-900 border border-slate-800">
                    <Server className="w-5 h-5 text-emerald-400" />
                  </div>
                  <div>
                    <h4 className="font-bold text-white text-sm">{provider.account_name}</h4>
                    <span className="text-[10px] font-mono text-emerald-400 uppercase">
                      {provider.category === 'dns' ? 'DNS Provider' : 'CDN Provider'}
                    </span>
                  </div>
                </div>

                {provider.enabled ? (
                  <span className="inline-flex items-center space-x-1 px-2 py-0.5 rounded-full text-[11px] font-medium bg-emerald-500/10 text-emerald-400 border border-emerald-500/30">
                    <CheckCircle2 className="w-3 h-3" />
                    <span>正常</span>
                  </span>
                ) : (
                  <span className="inline-flex items-center space-x-1 px-2 py-0.5 rounded-full text-[11px] font-medium bg-slate-800 text-slate-400 border border-slate-700">
                    <XCircle className="w-3 h-3" />
                    <span>已禁用</span>
                  </span>
                )}
              </div>

              {/* Login URL Display */}
              <div className="space-y-2 bg-slate-950 p-3 rounded-xl border border-slate-800 text-xs">
                <div className="flex justify-between items-center">
                  <span className="text-slate-400">控制台登录网址:</span>
                  {provider.login_url ? (
                    <a
                      href={provider.login_url}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="inline-flex items-center space-x-1 text-emerald-400 hover:text-emerald-300 font-mono text-[11px] underline truncate max-w-[180px]"
                    >
                      <span className="truncate">{provider.login_url.replace(/^https?:\/\//, '')}</span>
                      <ExternalLink className="w-3 h-3 shrink-0" />
                    </a>
                  ) : (
                    <span className="text-slate-500 text-[11px]">未设置网址</span>
                  )}
                </div>

                {provider.remark && (
                  <div className="pt-1.5 border-t border-slate-800/60 text-slate-400 text-[11px]">
                    {provider.remark}
                  </div>
                )}
              </div>

              {/* Actions */}
              <div className="pt-2 border-t border-slate-800/60 flex items-center justify-between">
                {provider.login_url ? (
                  <a
                    href={provider.login_url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-xs text-emerald-400 hover:text-emerald-300 font-medium inline-flex items-center space-x-1"
                  >
                    <span>跳转控制台</span>
                    <ExternalLink className="w-3 h-3" />
                  </a>
                ) : <div />}

                <div className="flex items-center space-x-2">
                  <button
                    onClick={() => onOpenModal(provider, provider.category)}
                    className="text-xs text-slate-300 hover:text-white px-2 py-1 rounded bg-slate-800"
                  >
                    编辑
                  </button>
                  <button
                    onClick={() => onDelete(provider.id)}
                    className="text-xs text-rose-400 hover:text-rose-300 px-2 py-1 rounded bg-rose-500/10"
                  >
                    删除
                  </button>
                </div>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
}
