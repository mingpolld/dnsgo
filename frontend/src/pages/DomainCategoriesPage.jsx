import React, { useState } from 'react';
import { Tags, Plus, Edit2, Trash2, X, Check, ShieldCheck } from 'lucide-react';

export default function DomainCategoriesPage({
  domainCategories = [],
  onCreateCategory,
  onUpdateCategory,
  onDeleteCategory,
}) {
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [enableCertCheck, setEnableCertCheck] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const [editingId, setEditingId] = useState(null);
  const [editName, setEditName] = useState('');
  const [editDescription, setEditDescription] = useState('');
  const [editEnableCertCheck, setEditEnableCertCheck] = useState(false);

  const handleAdd = async (e) => {
    e.preventDefault();
    if (!name.trim()) return;
    setSubmitting(true);
    try {
      await onCreateCategory({
        name: name.trim(),
        description: description.trim(),
        enable_cert_check: enableCertCheck,
      });
      setName('');
      setDescription('');
      setEnableCertCheck(false);
    } finally {
      setSubmitting(false);
    }
  };

  const startEdit = (cat) => {
    setEditingId(cat.id);
    setEditName(cat.name);
    setEditDescription(cat.description || '');
    setEditEnableCertCheck(!!cat.enable_cert_check);
  };

  const cancelEdit = () => {
    setEditingId(null);
    setEditName('');
    setEditDescription('');
    setEditEnableCertCheck(false);
  };

  const handleSaveEdit = async (id) => {
    if (!editName.trim()) return;
    await onUpdateCategory(id, {
      name: editName.trim(),
      description: editDescription.trim(),
      enable_cert_check: editEnableCertCheck,
    });
    cancelEdit();
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="glass-panel p-6 rounded-2xl flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4">
        <div>
          <h2 className="text-xl font-bold text-white tracking-wide flex items-center space-x-2">
            <Tags className="w-5 h-5 text-blue-400" />
            <span>域名分类管理 Domain Categories</span>
          </h2>
          <p className="text-xs text-slate-400 mt-1">
            手动新增及管理业务域名分类详情，可按分类精准控制是否开启 SSL 证书到期监控。未指定的域名默认归属为「未分类」。
          </p>
        </div>
      </div>

      {/* Add Form */}
      <form onSubmit={handleAdd} className="glass-panel p-6 rounded-2xl border border-slate-800/80 space-y-4">
        <h3 className="text-sm font-semibold text-white flex items-center space-x-2">
          <Plus className="w-4 h-4 text-blue-400" />
          <span>新增域名分类</span>
        </h3>
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 items-end">
          <div>
            <label className="block text-xs text-slate-400 mb-1.5">分类名称 *</label>
            <input
              type="text"
              required
              placeholder="例如: 官方主站、支付API"
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white focus:outline-none focus:border-blue-500"
            />
          </div>
          <div className="md:col-span-2">
            <label className="block text-xs text-slate-400 mb-1.5">分类详情 / 描述</label>
            <input
              type="text"
              placeholder="输入该业务域名分类的用途说明或备注详情"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white focus:outline-none focus:border-blue-500"
            />
          </div>
          <div className="flex items-center justify-between gap-3">
            <label className="flex items-center space-x-2 text-xs text-slate-300 cursor-pointer select-none">
              <input
                type="checkbox"
                checked={enableCertCheck}
                onChange={(e) => setEnableCertCheck(e.target.checked)}
                className="rounded border-slate-700 bg-slate-950 text-emerald-500 focus:ring-emerald-500"
              />
              <span className="flex items-center space-x-1">
                <ShieldCheck className="w-3.5 h-3.5 text-emerald-400" />
                <span>SSL 证书监控</span>
              </span>
            </label>
            <button
              type="submit"
              disabled={submitting}
              className="px-5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white text-sm font-medium transition-all shadow-md shadow-blue-600/20 disabled:opacity-50 shrink-0"
            >
              {submitting ? '添加中...' : '确认新增'}
            </button>
          </div>
        </div>
      </form>

      {/* Categories List */}
      <div className="glass-panel rounded-2xl border border-slate-800/80 overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full text-left border-collapse text-sm">
            <thead>
              <tr className="bg-slate-900/80 border-b border-slate-800 text-slate-400 font-medium text-xs uppercase tracking-wider">
                <th className="py-3.5 px-5">分类名称</th>
                <th className="py-3.5 px-5">分类详情 / 描述</th>
                <th className="py-3.5 px-5">SSL 证书监控</th>
                <th className="py-3.5 px-5">关联域名数</th>
                <th className="py-3.5 px-5 text-right">操作</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800/60">
              {domainCategories.length === 0 ? (
                <tr>
                  <td colSpan={5} className="py-12 text-center text-slate-500">
                    暂无自定义域名分类，请在上方新增。
                  </td>
                </tr>
              ) : (
                domainCategories.map((cat) => (
                  <tr key={cat.id} className="hover:bg-slate-800/40 transition-colors text-slate-300">
                    <td className="py-3.5 px-5 font-medium text-white">
                      {editingId === cat.id ? (
                        <input
                          type="text"
                          value={editName}
                          onChange={(e) => setEditName(e.target.value)}
                          className="bg-slate-950 border border-blue-500 rounded-lg px-2.5 py-1 text-xs text-white focus:outline-none"
                        />
                      ) : (
                        <span className="px-2.5 py-1 rounded-lg bg-blue-500/10 text-blue-300 border border-blue-500/20 text-xs">
                          {cat.name}
                        </span>
                      )}
                    </td>
                    <td className="py-3.5 px-5 text-xs text-slate-400">
                      {editingId === cat.id ? (
                        <input
                          type="text"
                          value={editDescription}
                          onChange={(e) => setEditDescription(e.target.value)}
                          className="w-full bg-slate-950 border border-blue-500 rounded-lg px-2.5 py-1 text-xs text-white focus:outline-none"
                        />
                      ) : (
                        cat.description || '暂无详情描述'
                      )}
                    </td>
                    <td className="py-3.5 px-5 text-xs">
                      {editingId === cat.id ? (
                        <label className="inline-flex items-center space-x-1.5 cursor-pointer">
                          <input
                            type="checkbox"
                            checked={editEnableCertCheck}
                            onChange={(e) => setEditEnableCertCheck(e.target.checked)}
                            className="rounded border-slate-700 bg-slate-950 text-emerald-500 focus:ring-emerald-500"
                          />
                          <span className="text-slate-300">{editEnableCertCheck ? '已开启' : '未开启'}</span>
                        </label>
                      ) : cat.enable_cert_check ? (
                        <span className="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-full bg-emerald-500/10 text-emerald-400 border border-emerald-500/30 text-[11px]">
                          <ShieldCheck className="w-3 h-3" />
                          <span>已开启</span>
                        </span>
                      ) : (
                        <span className="inline-flex items-center px-2.5 py-0.5 rounded-full bg-slate-800 text-slate-400 border border-slate-700 text-[11px]">
                          未开启
                        </span>
                      )}
                    </td>
                    <td className="py-3.5 px-5 font-mono text-xs text-slate-300">
                      {cat.domain_count || 0} 个
                    </td>
                    <td className="py-3.5 px-5 text-right">
                      {editingId === cat.id ? (
                        <div className="flex items-center justify-end space-x-2">
                          <button
                            onClick={() => handleSaveEdit(cat.id)}
                            className="p-1.5 rounded-lg text-emerald-400 hover:bg-emerald-500/10"
                            title="保存"
                          >
                            <Check className="w-4 h-4" />
                          </button>
                          <button
                            onClick={cancelEdit}
                            className="p-1.5 rounded-lg text-slate-400 hover:bg-slate-800"
                            title="取消"
                          >
                            <X className="w-4 h-4" />
                          </button>
                        </div>
                      ) : (
                        <div className="flex items-center justify-end space-x-2">
                          <button
                            onClick={() => startEdit(cat)}
                            className="p-1.5 rounded-lg text-slate-400 hover:text-blue-400 hover:bg-slate-800"
                            title="编辑分类"
                          >
                            <Edit2 className="w-4 h-4" />
                          </button>
                          <button
                            onClick={() => onDeleteCategory(cat)}
                            className="p-1.5 rounded-lg text-slate-400 hover:text-rose-400 hover:bg-slate-800"
                            title="删除分类"
                          >
                            <Trash2 className="w-4 h-4" />
                          </button>
                        </div>
                      )}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
