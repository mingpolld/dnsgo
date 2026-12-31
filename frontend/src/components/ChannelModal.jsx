import React, { useState, useEffect } from 'react';
import { X, Send, Mail, MessageSquare, Bot, Globe, Shield } from 'lucide-react';

export default function ChannelModal({ isOpen, channel, onClose, onSave, onTest }) {
  const [name, setName] = useState('');
  const [type, setType] = useState('dingtalk');
  const [enabled, setEnabled] = useState(true);
  const [configJson, setConfigJson] = useState('{}');
  
  // Specific inputs for ease of editing
  const [emailForm, setEmailForm] = useState({ smtp_host: 'smtp.qq.com', smtp_port: 465, username: '', password: '', from: '', to: '' });
  const [webhookUrl, setWebhookUrl] = useState('');
  const [tgForm, setTgForm] = useState({ bot_token: '', chat_id: '' });

  const [testLoading, setTestLoading] = useState(false);
  const [testResult, setTestResult] = useState('');

  useEffect(() => {
    if (channel) {
      setName(channel.name);
      setType(channel.type);
      setEnabled(channel.enabled);
      setConfigJson(channel.config_json || '{}');
      try {
        const parsed = JSON.parse(channel.config_json || '{}');
        if (channel.type === 'email') setEmailForm({ ...emailForm, ...parsed });
        if (channel.type === 'telegram') setTgForm({ ...tgForm, ...parsed });
        if (['dingtalk', 'feishu', 'wechat', 'webhook'].includes(channel.type)) setWebhookUrl(parsed.url || '');
      } catch (e) {}
    } else {
      setName('');
      setType('dingtalk');
      setEnabled(true);
      setConfigJson('{}');
      setWebhookUrl('');
    }
  }, [channel, isOpen]);

  if (!isOpen) return null;

  const buildConfigJson = () => {
    if (type === 'email') return JSON.stringify(emailForm);
    if (type === 'telegram') return JSON.stringify(tgForm);
    if (['dingtalk', 'feishu', 'wechat', 'webhook'].includes(type)) return JSON.stringify({ url: webhookUrl });
    return configJson;
  };

  const handleSave = (e) => {
    e.preventDefault();
    const finalConfig = buildConfigJson();
    onSave({
      name,
      type,
      enabled,
      config_json: finalConfig,
    });
    onClose();
  };

  const handleTest = async () => {
    setTestLoading(true);
    setTestResult('');
    try {
      if (channel?.id) {
        await onTest(channel.id);
        setTestResult('✅ 测试通知发送成功！请检查接收端。');
      } else {
        setTestResult('请先保存通道再进行连通性测试。');
      }
    } catch (err) {
      setTestResult(`❌ 发送失败: ${err.message}`);
    } finally {
      setTestLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/80 backdrop-blur-sm animate-fadeIn">
      <div className="bg-slate-900 border border-slate-800 rounded-2xl w-full max-w-lg overflow-hidden shadow-2xl">
        {/* Header */}
        <div className="px-6 py-4 border-b border-slate-800 flex items-center justify-between">
          <div className="flex items-center space-x-2">
            <Send className="w-5 h-5 text-purple-400" />
            <h3 className="font-bold text-white text-base">
              {channel ? '编辑告警通道' : '新建告警通道'}
            </h3>
          </div>
          <button onClick={onClose} className="text-slate-400 hover:text-white transition-colors">
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Form Body */}
        <form onSubmit={handleSave} className="p-6 space-y-4">
          <div>
            <label className="block text-xs font-medium text-slate-300 mb-1">通道名称 Channel Name *</label>
            <input
              type="text"
              placeholder="例如: 运维团队钉钉机器人"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
              className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white focus:outline-none focus:border-purple-500"
            />
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1">通道类型 Type</label>
              <select
                value={type}
                onChange={(e) => setType(e.target.value)}
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white focus:outline-none focus:border-purple-500"
              >
                <option value="dingtalk">钉钉 Webhook</option>
                <option value="feishu">飞书 Webhook</option>
                <option value="wechat">企业微信 Webhook</option>
                <option value="telegram">Telegram Bot</option>
                <option value="email">Email 邮件 (SMTP)</option>
                <option value="webhook">Custom Webhook</option>
              </select>
            </div>

            <div className="flex items-center pt-5">
              <label className="flex items-center space-x-2 cursor-pointer">
                <input
                  type="checkbox"
                  checked={enabled}
                  onChange={(e) => setEnabled(e.target.checked)}
                  className="w-4 h-4 rounded bg-slate-950 border-slate-800 text-purple-600 focus:ring-0"
                />
                <span className="text-xs text-slate-300">启用该告警通道</span>
              </label>
            </div>
          </div>

          {/* Config Fields depending on Type */}
          {['dingtalk', 'feishu', 'wechat', 'webhook'].includes(type) && (
            <div>
              <label className="block text-xs font-medium text-slate-300 mb-1">Webhook URL *</label>
              <input
                type="text"
                placeholder="https://oapi.dingtalk.com/robot/send?access_token=..."
                value={webhookUrl}
                onChange={(e) => setWebhookUrl(e.target.value)}
                required
                className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white font-mono focus:outline-none focus:border-purple-500"
              />
            </div>
          )}

          {type === 'telegram' && (
            <div className="space-y-3">
              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1">Bot Token *</label>
                <input
                  type="text"
                  placeholder="123456789:ABCdefGhIJKlmNoPQRsTUVwxyZ"
                  value={tgForm.bot_token}
                  onChange={(e) => setTgForm({ ...tgForm, bot_token: e.target.value })}
                  required
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white font-mono focus:outline-none focus:border-purple-500"
                />
              </div>
              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1">Chat ID *</label>
                <input
                  type="text"
                  placeholder="-100123456789"
                  value={tgForm.chat_id}
                  onChange={(e) => setTgForm({ ...tgForm, chat_id: e.target.value })}
                  required
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3.5 py-2 text-sm text-white font-mono focus:outline-none focus:border-purple-500"
                />
              </div>
            </div>
          )}

          {type === 'email' && (
            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1">SMTP Host</label>
                <input
                  type="text"
                  placeholder="smtp.qq.com"
                  value={emailForm.smtp_host}
                  onChange={(e) => setEmailForm({ ...emailForm, smtp_host: e.target.value })}
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white"
                />
              </div>
              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1">SMTP Port</label>
                <input
                  type="number"
                  placeholder="465"
                  value={emailForm.smtp_port}
                  onChange={(e) => setEmailForm({ ...emailForm, smtp_port: parseInt(e.target.value) })}
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white"
                />
              </div>
              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1">发件邮箱 From</label>
                <input
                  type="email"
                  placeholder="sender@qq.com"
                  value={emailForm.from}
                  onChange={(e) => setEmailForm({ ...emailForm, from: e.target.value, username: e.target.value })}
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white"
                />
              </div>
              <div>
                <label className="block text-xs font-medium text-slate-300 mb-1">密码/授权码 Password</label>
                <input
                  type="password"
                  placeholder="SMTP 密码"
                  value={emailForm.password}
                  onChange={(e) => setEmailForm({ ...emailForm, password: e.target.value })}
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white"
                />
              </div>
              <div className="col-span-2">
                <label className="block text-xs font-medium text-slate-300 mb-1">收件邮箱 To</label>
                <input
                  type="email"
                  placeholder="receiver@company.com"
                  value={emailForm.to}
                  onChange={(e) => setEmailForm({ ...emailForm, to: e.target.value })}
                  className="w-full bg-slate-950 border border-slate-800 rounded-xl px-3 py-2 text-xs text-white"
                />
              </div>
            </div>
          )}

          {testResult && (
            <div className="p-3 rounded-xl bg-slate-950 border border-slate-800 text-xs text-slate-300">
              {testResult}
            </div>
          )}

          <div className="pt-3 flex justify-between items-center">
            {channel?.id ? (
              <button
                type="button"
                onClick={handleTest}
                disabled={testLoading}
                className="px-3 py-2 rounded-xl text-xs font-medium bg-purple-600/20 text-purple-300 border border-purple-500/30 hover:bg-purple-600/30 transition-all"
              >
                {testLoading ? '发送中...' : '发送测试数据包'}
              </button>
            ) : <div />}

            <div className="flex space-x-3">
              <button
                type="button"
                onClick={onClose}
                className="px-4 py-2 rounded-xl text-xs font-medium text-slate-400 hover:text-white hover:bg-slate-800"
              >
                取消
              </button>
              <button
                type="submit"
                className="px-4 py-2 rounded-xl text-xs font-medium bg-purple-600 hover:bg-purple-500 text-white transition-all shadow-md shadow-purple-600/20"
              >
                保存配置
              </button>
            </div>
          </div>
        </form>
      </div>
    </div>
  );
}
