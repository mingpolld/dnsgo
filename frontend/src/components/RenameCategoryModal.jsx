import React, { useState, useEffect } from 'react';
import { Edit2, AlertCircle } from 'lucide-react';

export default function RenameCategoryModal({ isOpen, parentName, oldSubName, domainCount, onClose, onSave, loading }) {
  const [newSubName, setNewSubName] = useState('');

  useEffect(() => {
    if (isOpen) {
      setNewSubName(oldSubName || '');
    }
  }, [isOpen, oldSubName]);

  if (!isOpen) return null;

  const handleSubmit = (e) => {
    e.preventDefault();
    if (!newSubName.trim() || newSubName.trim() === oldSubName) {
      onClose();
      return;
    }
    onSave(parentName, oldSubName, newSubName.trim());
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/80 backdrop-blur-sm animate-fadeIn">
      <div className="bg-slate-900 border border-amber-500/30 rounded-2xl w-full max-w-sm overflow-hidden shadow-2xl">
        {/* Header */}
        <div className="p-5 border-b border-slate-800 flex items-center space-x-2">
          <div className="p-2 rounded-xl bg-amber-500/10 text-amber-400 border border-amber-500/20">
            <Edit2 className="w-4 h-4" />
          </div>
          <div>
            <h3 className="font-bold text-white text-sm">重命名二级分类</h3>
            <p className="text-[10px] text-slate-400 mt-0.5">归属一级分类：{parentName}</p>
          </div>
        </div>

        <form onSubmit={handleSubmit} className="p-5 space-y-4">
          <div>
            <label className="block text-[11px] text-slate-300 mb-1 font-medium">
              当前名称：<span className="text-slate-500">{oldSubName}</span>
            </label>
            <input
              type="text"
              value={newSubName}
              onChange={(e) => setNewSubName(e.target.value)}
              placeholder="请输入新的二级分类名称"
              autoFocus
              className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-xs text-white focus:outline-none focus:border-amber-500"
            />
          </div>

          <div className="flex items-start space-x-2 p-3 rounded-xl bg-amber-500/10 border border-amber-500/20">
            <AlertCircle className="w-4 h-4 text-amber-400 shrink-0 mt-0.5" />
            <p className="text-[10px] text-amber-200/70 leading-relaxed">
              修改分类名称将同步更新该分类下的 <strong className="text-amber-400">{domainCount || 0}</strong> 个域名归属，请谨慎操作。
            </p>
          </div>

          {/* Buttons */}
          <div className="flex space-x-3 pt-2">
            <button
              type="button"
              onClick={onClose}
              disabled={loading}
              className="flex-1 py-2 rounded-xl text-xs font-medium text-slate-400 hover:text-white bg-slate-800 hover:bg-slate-700 transition-all"
            >
              取消
            </button>
            <button
              type="submit"
              disabled={loading || !newSubName.trim() || newSubName.trim() === oldSubName}
              className="flex-1 py-2 rounded-xl text-xs font-medium bg-amber-600 hover:bg-amber-500 text-white transition-all shadow-md shadow-amber-600/20 disabled:opacity-50"
            >
              {loading ? '正在保存...' : '确认重命名'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
