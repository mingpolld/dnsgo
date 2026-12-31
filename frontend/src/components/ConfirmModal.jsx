import React from 'react';
import { AlertTriangle, X } from 'lucide-react';

export default function ConfirmModal({ isOpen, title, message, confirmText, onConfirm, onClose, loading }) {
  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/80 backdrop-blur-sm animate-fadeIn">
      <div className="bg-slate-900 border border-slate-800 rounded-2xl w-full max-w-sm overflow-hidden shadow-2xl">
        {/* Header */}
        <div className="p-6 text-center space-y-3">
          <div className="w-12 h-12 rounded-2xl bg-rose-500/10 text-rose-400 border border-rose-500/20 flex items-center justify-center mx-auto">
            <AlertTriangle className="w-6 h-6 animate-pulse" />
          </div>

          <div>
            <h3 className="font-bold text-white text-base">{title || '确认删除提示'}</h3>
            <p className="text-xs text-slate-400 mt-1.5 leading-relaxed">
              {message || '确定要删除该项记录吗？此操作将无法撤销。'}
            </p>
          </div>
        </div>

        {/* Buttons */}
        <div className="px-6 py-4 bg-slate-950/60 border-t border-slate-800/80 flex space-x-3">
          <button
            type="button"
            onClick={onClose}
            className="flex-1 py-2 rounded-xl text-xs font-medium text-slate-400 hover:text-white bg-slate-800 hover:bg-slate-700 transition-all"
          >
            取消
          </button>
          <button
            type="button"
            onClick={onConfirm}
            disabled={loading}
            className="flex-1 py-2 rounded-xl text-xs font-medium bg-rose-600 hover:bg-rose-500 text-white transition-all shadow-md shadow-rose-600/20"
          >
            {loading ? '处理中...' : (confirmText || '确认删除')}
          </button>
        </div>
      </div>
    </div>
  );
}
