import React, { useState } from 'react';
import { FolderTree, Plus, ArrowRight, CornerDownRight, Folder, Sparkles, Trash2, Edit2 } from 'lucide-react';
import RenameCategoryModal from '../components/RenameCategoryModal';

export default function CategoriesPage({ groupStats, onSelectGroup, onCreateCategory, onDeleteCategory, onRenameCategory }) {
  const [isCreatingParent, setIsCreatingParent] = useState(false);
  const [parentInput, setParentInput] = useState('');
  const [subInput, setSubInput] = useState('');

  const [activeParentForSub, setActiveParentForSub] = useState(null);
  const [subNameInput, setSubNameInput] = useState('');

  const [editingSub, setEditingSub] = useState(null); // { parentName, oldSubName, domainCount }
  const [renaming, setRenaming] = useState(false);

  const handleCreateNewCategory = async (e) => {
    e.preventDefault();
    if (!parentInput.trim()) return;

    await onCreateCategory(parentInput.trim(), subInput.trim());
    setParentInput('');
    setSubInput('');
    setIsCreatingParent(false);
  };

  const handleCreateSubCategory = async (e, parentName) => {
    e.preventDefault();
    if (!subNameInput.trim()) return;

    await onCreateCategory(parentName, subNameInput.trim());
    setSubNameInput('');
    setActiveParentForSub(null);
  };

  const handleRenameSubCategorySubmit = async (parentName, oldSubName, newSubName) => {
    setRenaming(true);
    try {
      if (onRenameCategory) {
        await onRenameCategory(parentName, oldSubName, newSubName);
      }
      setEditingSub(null);
    } finally {
      setRenaming(false);
    }
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="glass-panel p-6 rounded-2xl flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 border border-slate-800">
        <div>
          <div className="flex items-center space-x-2">
            <FolderTree className="w-6 h-6 text-amber-400" />
            <h2 className="text-xl font-bold text-white tracking-wide">二级业务分类管理 Multi-Level Categories</h2>
          </div>
          <p className="text-xs text-slate-400 mt-1">
            包含依赖安全保护：当二级分类包含域名或一级分类下存在子分类/域名时，禁止直接删除。
          </p>
        </div>

        <button
          onClick={() => setIsCreatingParent(true)}
          className="flex items-center space-x-1.5 px-4 py-2 rounded-xl bg-amber-600 hover:bg-amber-500 text-white text-xs font-medium transition-all shadow-md shadow-amber-600/20"
        >
          <Plus className="w-4 h-4" />
          <span>独立新增分类</span>
        </button>
      </div>

      {/* Standalone New Category Form */}
      {isCreatingParent && (
        <form onSubmit={handleCreateNewCategory} className="p-5 rounded-2xl glass-card border border-amber-500/30 space-y-4 animate-fadeIn">
          <div className="flex items-center justify-between">
            <h4 className="text-xs font-bold text-amber-300 flex items-center space-x-1.5">
              <Sparkles className="w-4 h-4" />
              <span>新建独立业务分类（不关联域名）</span>
            </h4>
            <button
              type="button"
              onClick={() => setIsCreatingParent(false)}
              className="text-xs text-slate-400 hover:text-white"
            >
              关闭
            </button>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block text-[11px] text-slate-300 mb-1 font-medium">一级主业务线名称 *</label>
              <input
                type="text"
                placeholder="例如: 财务结算 / 国际业务"
                value={parentInput}
                onChange={(e) => setParentInput(e.target.value)}
                required
                autoFocus
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-xs text-white focus:outline-none focus:border-amber-500"
              />
            </div>

            <div>
              <label className="block text-[11px] text-slate-300 mb-1 font-medium">二级子项目/节点 (Optional)</label>
              <input
                type="text"
                placeholder="例如: 银联接口 / 欧洲机房"
                value={subInput}
                onChange={(e) => setSubInput(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-xs text-white focus:outline-none focus:border-amber-500"
              />
            </div>
          </div>

          <div className="flex justify-end space-x-2 pt-1">
            <button
              type="button"
              onClick={() => setIsCreatingParent(false)}
              className="px-3 py-1.5 text-xs text-slate-400 hover:text-white"
            >
              取消
            </button>
            <button
              type="submit"
              className="px-4 py-1.5 rounded-xl bg-amber-600 hover:bg-amber-500 text-white text-xs font-medium shadow"
            >
              保存分类
            </button>
          </div>
        </form>
      )}

      {/* Categories Tree Grid */}
      <div className="space-y-6">
        {(!groupStats || groupStats.length === 0) ? (
          <div className="text-center py-12 rounded-2xl glass-card border border-slate-800/80">
            <FolderTree className="w-12 h-12 text-slate-600 mx-auto mb-3" />
            <h4 className="text-sm font-medium text-slate-300">暂无层级分类结构</h4>
            <p className="text-xs text-slate-500 mt-1">点击右上角“独立新增分类”进行创建。</p>
          </div>
        ) : (
          groupStats.map((parent, pIdx) => (
            <div
              key={pIdx}
              className="p-6 rounded-2xl glass-card border border-slate-800 space-y-4 shadow-lg"
            >
              {/* Parent Header */}
              <div className="flex flex-col sm:flex-row justify-between items-start sm:items-center gap-3 pb-4 border-b border-slate-800/80">
                <div className="flex items-center space-x-3">
                  <div className="p-3 rounded-xl bg-amber-500/10 text-amber-400 border border-amber-500/20">
                    <Folder className="w-6 h-6" />
                  </div>
                  <div>
                    <div className="flex items-center space-x-2">
                      <span className="text-xs font-mono text-amber-400/80 uppercase font-bold tracking-wider">
                        一级分类
                      </span>
                      <h3 className="font-bold text-white text-lg">{parent.parent_name}</h3>
                    </div>
                    <p className="text-xs text-slate-400 font-mono mt-0.5">
                      包含 <strong className="text-white font-bold">{parent.total_count}</strong> 个域名监控资产 · 包含 <strong className="text-amber-300 font-bold">{parent.sub_categories?.length || 0}</strong> 个二级字节点
                    </p>
                  </div>
                </div>

                <div className="flex items-center space-x-2">
                  <button
                    onClick={() => setActiveParentForSub(activeParentForSub === parent.parent_name ? null : parent.parent_name)}
                    className="flex items-center space-x-1 px-3 py-1.5 rounded-xl bg-slate-800 hover:bg-slate-700 text-amber-400 text-xs font-medium transition-colors"
                  >
                    <Plus className="w-3.5 h-3.5" />
                    <span>加二级分类</span>
                  </button>

                  <button
                    onClick={() => onSelectGroup(parent.parent_name)}
                    className="flex items-center space-x-1.5 px-3 py-1.5 rounded-xl bg-blue-600/20 hover:bg-blue-600/30 text-blue-300 border border-blue-500/30 text-xs font-medium transition-colors"
                  >
                    <span>看全量</span>
                    <ArrowRight className="w-3.5 h-3.5" />
                  </button>

                  <button
                    title="删除一级分类"
                    onClick={() => onDeleteCategory(parent.parent_name, '')}
                    className="p-1.5 rounded-xl bg-slate-800 hover:bg-rose-500/20 text-slate-400 hover:text-rose-400 border border-slate-700 hover:border-rose-500/30 transition-colors"
                  >
                    <Trash2 className="w-4 h-4" />
                  </button>
                </div>
              </div>

              {/* Inline Add Sub-Category Input */}
              {activeParentForSub === parent.parent_name && (
                <form
                  onSubmit={(e) => handleCreateSubCategory(e, parent.parent_name)}
                  className="p-3.5 rounded-xl bg-slate-950/80 border border-amber-500/30 flex items-center space-x-2 animate-fadeIn"
                >
                  <CornerDownRight className="w-4 h-4 text-amber-400 shrink-0" />
                  <span className="text-xs text-slate-400 font-mono">{parent.parent_name} /</span>
                  <input
                    type="text"
                    placeholder="输入新二级分类子项名称"
                    value={subNameInput}
                    onChange={(e) => setSubNameInput(e.target.value)}
                    autoFocus
                    required
                    className="flex-1 bg-slate-900 border border-slate-800 rounded-lg px-3 py-1.5 text-xs text-white focus:outline-none focus:border-amber-500"
                  />
                  <button
                    type="submit"
                    className="px-3 py-1.5 rounded-lg bg-amber-600 hover:bg-amber-500 text-white text-xs font-medium"
                  >
                    保存二级分类
                  </button>
                </form>
              )}

              {/* Sub Categories Grid */}
              <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3 pt-1">
                {parent.sub_categories?.map((sub, sIdx) => sub && (
                  <div
                    key={sIdx}
                    className="p-4 rounded-xl bg-slate-950/60 border border-slate-800/80 hover:border-amber-500/40 transition-all flex flex-col justify-between space-y-3 group"
                  >
                    <div className="flex items-center justify-between">
                      <div className="flex items-center space-x-2 overflow-hidden pr-2 flex-1">
                        <CornerDownRight className="w-4 h-4 text-slate-500 group-hover:text-amber-400 transition-colors shrink-0" />
                        <span className="font-bold text-slate-200 text-sm truncate">{sub.sub_name}</span>
                      </div>

                      <div className="flex items-center space-x-1.5 shrink-0">
                        <span className={`text-[10px] font-mono px-2 py-0.5 rounded border ${
                          sub.total_count === 0
                            ? 'bg-slate-800/50 text-slate-500 border-slate-800'
                            : 'bg-slate-800 text-slate-300 border-slate-700'
                        }`}>
                          {sub.total_count || 0} 域名
                        </span>
                        {sub.sub_name !== '全量节点' && sub.sub_name !== '默认节点' && (
                          <button
                            title="重命名分类"
                            onClick={() => {
                              setEditingSub({ 
                                parentName: parent.parent_name, 
                                oldSubName: sub.sub_name,
                                domainCount: sub.total_count
                              });
                            }}
                            className="p-1 rounded-lg text-slate-500 hover:text-amber-400 hover:bg-slate-800 transition-colors"
                          >
                            <Edit2 className="w-3.5 h-3.5" />
                          </button>
                        )}
                        <button
                          title="删除二级分类"
                          onClick={() => onDeleteCategory(parent.parent_name, sub.sub_name === '全量节点' ? '' : sub.sub_name)}
                          className="p-1 rounded-lg text-slate-500 hover:text-rose-400 hover:bg-slate-800 transition-colors"
                        >
                          <Trash2 className="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </div>

                    {/* Breakdown counts */}
                    <div className="flex items-center justify-between text-[11px] font-mono pt-1 text-slate-400 border-t border-slate-800/60">
                      <span className="text-emerald-400">正常: {sub.normal_count || 0}</span>
                      <span className="text-amber-400">预警: {sub.expiring_count || 0}</span>
                      <span className="text-rose-400">过期: {sub.expired_count || 0}</span>
                    </div>

                    <button
                      onClick={() => onSelectGroup(sub.full_name)}
                      className="w-full py-1.5 rounded-lg bg-slate-900 group-hover:bg-slate-800 text-[11px] font-medium text-slate-300 group-hover:text-white flex items-center justify-center space-x-1 transition-all"
                    >
                      <span>进入此二级分类</span>
                      <ArrowRight className="w-3 h-3" />
                    </button>
                  </div>
                ))}
              </div>
            </div>
          ))
        )}
      </div>

      <RenameCategoryModal
        isOpen={!!editingSub}
        parentName={editingSub?.parentName}
        oldSubName={editingSub?.oldSubName}
        domainCount={editingSub?.domainCount}
        onClose={() => setEditingSub(null)}
        onSave={handleRenameSubCategorySubmit}
        loading={renaming}
      />
    </div>
  );
}
