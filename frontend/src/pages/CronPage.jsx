import React, { useState, useEffect } from 'react';
import { Clock, Play, Save, ShieldCheck, RefreshCw, CheckCircle2, BellRing, DatabaseBackup } from 'lucide-react';
import { api } from '../services/api';

const WHOIS_PRESETS = [
  { value: '@daily',       title: '每天 00:00 执行一次', desc: '推荐，适合普通域名托管' },
  { value: '0 */12 * * *', title: '每 12 小时执行一次',   desc: '每天 2 次，高频监控' },
  { value: '0 */6 * * *',  title: '每 6 小时执行一次',    desc: '每天 4 次，紧密跟踪' },
  { value: '0 */2 * * *',  title: '每 2 小时执行一次',    desc: '高频巡检，快速跟进' },
];

const ALERT_PRESETS = [
  { value: '0 8 * * *',    title: '每天早上 08:00 推送', desc: '推荐，工作日早晨提醒' },
  { value: '0 9 * * *',    title: '每天早上 09:00 推送', desc: '工作时间开始前提醒' },
  { value: '0 8,20 * * *', title: '每天 08:00 和 20:00', desc: '早晚两次推送提醒' },
  { value: '0 8 * * 1',    title: '每周一 08:00 推送',   desc: '每周汇总一次提醒' },
];

const BACKUP_PRESETS = [
  { value: '0 2 * * *',    title: '每天凌晨 02:00 备份', desc: '推荐，每日低峰期执行' },
  { value: '0 0 * * 0',    title: '每周日 00:00 备份',   desc: '每周进行一次全量备份' },
  { value: '0 */12 * * *', title: '每 12 小时备份一次',  desc: '每天 2 次，防数据丢失' },
  { value: '0 0 1 * *',    title: '每月 1 日 00:00 备份',desc: '月度归档备份' },
];

function Toggle({ value, onChange, color = 'blue' }) {
  const bg = value
    ? color === 'amber' ? 'bg-amber-500' : 'bg-blue-600'
    : 'bg-slate-700';
  return (
    <button
      type="button"
      onClick={() => onChange(!value)}
      className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none ${bg}`}
    >
      <span
        className={`pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out ${value ? 'translate-x-5' : 'translate-x-0'}`}
      />
    </button>
  );
}

function ScheduleSection({
  title, icon: Icon, accentColor, presets, enabled, onToggle,
  scheduleType, onSelectPreset, customExpression, onCustomChange,
  onSave, saving, onRunNow, runningNow, isRunning,
  lastTime, nextTime, statusLabel, formatDate,
  runButtonLabel, runningLabel,
}) {
  const borderClass = accentColor === 'amber'
    ? 'border-amber-500/30'
    : 'border-blue-500/30';
  const titleClass = accentColor === 'amber'
    ? 'text-amber-400'
    : 'text-blue-400';
  const badgeBg = accentColor === 'amber'
    ? 'bg-amber-500/10 text-amber-400 border-amber-500/20'
    : 'bg-blue-500/10 text-blue-400 border-blue-500/20';

  return (
    <div className={`glass-panel rounded-2xl border ${borderClass} overflow-hidden`}>
      {/* Header */}
      <div className="p-5 border-b border-slate-800 flex items-center justify-between">
        <div className="flex items-center space-x-2.5">
          <div className={`p-2 rounded-xl ${badgeBg} border`}>
            <Icon className="w-4 h-4" />
          </div>
          <div>
            <h2 className={`text-sm font-bold ${titleClass}`}>{title}</h2>
            <p className="text-[11px] text-slate-500 mt-0.5">{statusLabel}</p>
          </div>
        </div>
        <div className="flex items-center space-x-2 text-xs text-slate-400">
          <span>{enabled ? '运行中' : '已停止'}</span>
          <Toggle value={enabled} onChange={onToggle} color={accentColor} />
        </div>
      </div>

      {/* Stats row */}
      <div className="grid grid-cols-2 divide-x divide-slate-800 border-b border-slate-800">
        <div className="p-3.5 space-y-0.5">
          <p className="text-[10px] text-slate-500 uppercase tracking-wider">上次执行</p>
          <p className="text-xs font-mono text-slate-300 truncate">{formatDate(lastTime)}</p>
          {isRunning && <p className="text-[10px] text-amber-400 animate-pulse font-medium">正在运行中...</p>}
        </div>
        <div className="p-3.5 space-y-0.5">
          <p className="text-[10px] text-slate-500 uppercase tracking-wider">下次执行</p>
          <p className={`text-xs font-mono truncate ${accentColor === 'amber' ? 'text-amber-300' : 'text-indigo-300'}`}>
            {formatDate(nextTime)}
          </p>
        </div>
      </div>

      {/* Config form */}
      <form onSubmit={onSave} className="p-5 space-y-4">
        {/* Presets grid */}
        <div className="grid grid-cols-2 gap-2">
          {presets.map((item) => (
            <button
              type="button"
              key={item.value}
              onClick={() => onSelectPreset(item.value)}
              className={`p-3 rounded-xl text-left border transition-all cursor-pointer ${
                scheduleType === item.value
                  ? accentColor === 'amber'
                    ? 'bg-amber-500/15 text-amber-300 border-amber-500/50 shadow-md shadow-amber-500/10'
                    : 'bg-blue-600/15 text-blue-400 border-blue-500/50 shadow-md shadow-blue-500/10'
                  : 'bg-slate-900/40 text-slate-300 border-slate-800 hover:bg-slate-800/40'
              }`}
            >
              <div className="text-[11px] font-bold leading-tight">{item.title}</div>
              <div className="text-[10px] font-mono text-slate-500 mt-0.5">{item.value}</div>
              <div className="text-[10px] text-slate-500 mt-0.5">{item.desc}</div>
            </button>
          ))}
        </div>

        {/* Custom cron */}
        <div className="space-y-1.5">
          <div className="flex items-center space-x-2">
            <input
              type="radio"
              id={`custom-${accentColor}`}
              checked={scheduleType === 'custom'}
              onChange={() => onSelectPreset('custom')}
              className="text-blue-500"
            />
            <label htmlFor={`custom-${accentColor}`} className="text-xs text-slate-300">自定义 Cron 表达式</label>
          </div>
          {scheduleType === 'custom' && (
            <input
              type="text"
              value={customExpression}
              onChange={(e) => onCustomChange(e.target.value)}
              placeholder="例如: 0 3 * * * (每天凌晨3点)"
              className="w-full bg-slate-900 border border-slate-700/80 rounded-xl px-3.5 py-2 text-xs font-mono text-white focus:outline-none focus:border-blue-500"
            />
          )}
        </div>

        {/* Buttons */}
        <div className="flex items-center justify-between pt-2 border-t border-slate-800">
          <button
            type="button"
            onClick={onRunNow}
            disabled={runningNow || isRunning}
            className={`flex items-center space-x-1.5 px-3.5 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer disabled:opacity-50 ${
              accentColor === 'amber'
                ? 'bg-amber-600/20 hover:bg-amber-600/30 text-amber-300 border border-amber-500/30'
                : 'bg-emerald-600/20 hover:bg-emerald-600/30 text-emerald-300 border border-emerald-500/30'
            }`}
          >
            <Play className={`w-3.5 h-3.5 ${runningNow || isRunning ? 'animate-spin' : ''}`} />
            <span>{runningNow || isRunning ? runningLabel : runButtonLabel}</span>
          </button>

          <button
            type="submit"
            disabled={saving}
            className={`flex items-center space-x-1.5 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer disabled:opacity-50 shadow-lg ${
              accentColor === 'amber'
                ? 'bg-gradient-to-r from-amber-600 to-orange-600 hover:from-amber-500 hover:to-orange-500 text-white shadow-amber-600/20'
                : 'bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-500 hover:to-indigo-500 text-white shadow-blue-600/20'
            }`}
          >
            <Save className="w-3.5 h-3.5" />
            <span>{saving ? '保存中...' : '保存配置'}</span>
          </button>
        </div>
      </form>
    </div>
  );
}

export default function CronPage({ showToast }) {
  const [loading, setLoading] = useState(true);
  const [cronStatus, setCronStatus] = useState({});

  // WHOIS form state
  const [whoisEnabled, setWhoisEnabled] = useState(true);
  const [whoisType, setWhoisType] = useState('@daily');
  const [whoisCustom, setWhoisCustom] = useState('');
  const [whoisSaving, setWhoisSaving] = useState(false);
  const [whoisRunning, setWhoisRunning] = useState(false);

  // Alert form state
  const [alertEnabled, setAlertEnabled] = useState(true);
  const [alertType, setAlertType] = useState('0 8 * * *');
  const [alertCustom, setAlertCustom] = useState('');
  const [alertSaving, setAlertSaving] = useState(false);
  const [alertRunning, setAlertRunning] = useState(false);

  // Backup form state
  const [backupEnabled, setBackupEnabled] = useState(true);
  const [backupType, setBackupType] = useState('0 2 * * *');
  const [backupCustom, setBackupCustom] = useState('');
  const [backupSaving, setBackupSaving] = useState(false);
  const [backupRunning, setBackupRunning] = useState(false);

  // SSL Cert 状态
  const [certEnabled, setCertEnabled] = useState(true);
  const [certType, setCertType] = useState('0 9 * * *');
  const [certCustom, setCertCustom] = useState('');
  const [certSaving, setCertSaving] = useState(false);
  const [certRunning, setCertRunning] = useState(false);

  const safeToast = (type, msg) => typeof showToast === 'function' && showToast(type, msg);

  const formatDate = (dtStr) => {
    if (!dtStr) return '暂未执行';
    try {
      const dt = new Date(dtStr);
      if (isNaN(dt.getTime())) return '暂无记录';
      return dt.toLocaleString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false });
    } catch { return '暂无记录'; }
  };

  const syncPresetType = (expr, presets, setType, setCustom) => {
    const presetValues = presets.map(p => p.value);
    if (presetValues.includes(expr)) {
      setType(expr);
      setCustom('');
    } else {
      setType('custom');
      setCustom(expr || '');
    }
  };

  const fetchStatus = async () => {
    setLoading(true);
    try {
      const res = await api.getCronStatus();
      if (res?.data) {
        const d = res.data;
        setCronStatus(d);
        setWhoisEnabled(d.whois_enabled !== false);
        setAlertEnabled(d.alert_enabled !== false);
        setBackupEnabled(d.backup_enabled !== false);
        setCertEnabled(d.cert_enabled !== false);
        syncPresetType(d.whois_expression || '@daily', WHOIS_PRESETS, setWhoisType, setWhoisCustom);
        syncPresetType(d.alert_expression || '0 8 * * *', ALERT_PRESETS, setAlertType, setAlertCustom);
        syncPresetType(d.backup_expression || '0 2 * * *', BACKUP_PRESETS, setBackupType, setBackupCustom);
        syncPresetType(d.cert_expression || '0 9 * * *', WHOIS_PRESETS, setCertType, setCertCustom);
      }
    } catch { safeToast('error', '获取定时任务配置失败'); }
    finally { setLoading(false); }
  };

  useEffect(() => { fetchStatus(); }, []);

  const handleSaveWhois = async (e) => {
    e?.preventDefault();
    const expr = whoisType === 'custom' ? whoisCustom.trim() : whoisType;
    if (!expr) return safeToast('warning', '请输入有效的 Cron 表达式');
    setWhoisSaving(true);
    try {
      const res = await api.updateWhoisSchedule(expr, whoisEnabled);
      safeToast('success', res?.message || 'WHOIS 检测规则已保存！');
      if (res?.data) setCronStatus(res.data);
    } catch (err) {
      safeToast('error', err?.response?.data?.error || '保存失败');
    } finally { setWhoisSaving(false); }
  };

  const handleRunWhoisNow = async () => {
    setWhoisRunning(true);
    try {
      const res = await api.runCronNow();
      safeToast('success', res?.message || 'WHOIS 批量更新已触发！');
      setTimeout(fetchStatus, 1000);
    } catch { safeToast('error', '触发失败'); }
    finally { setWhoisRunning(false); }
  };

  const handleSaveAlert = async (e) => {
    e?.preventDefault();
    const expr = alertType === 'custom' ? alertCustom.trim() : alertType;
    if (!expr) return safeToast('warning', '请输入有效的 Cron 表达式');
    setAlertSaving(true);
    try {
      const res = await api.updateAlertSchedule(expr, alertEnabled);
      safeToast('success', res?.message || '告警推送规则已保存！');
      if (res?.data) setCronStatus(res.data);
    } catch (err) {
      safeToast('error', err?.response?.data?.error || '保存失败');
    } finally { setAlertSaving(false); }
  };

  const handleRunAlertNow = async () => {
    setAlertRunning(true);
    try {
      const res = await api.runAlertNow();
      safeToast('success', res?.message || '告警推送检测已触发！');
      setTimeout(fetchStatus, 1000);
    } catch { safeToast('error', '触发失败'); }
    finally { setAlertRunning(false); }
  };

  const handleSaveBackup = async (e) => {
    e?.preventDefault();
    const expr = backupType === 'custom' ? backupCustom.trim() : backupType;
    if (!expr) return safeToast('warning', '请输入有效的 Cron 表达式');
    setBackupSaving(true);
    try {
      const res = await api.updateBackupSchedule(expr, backupEnabled);
      safeToast('success', res?.message || '自动备份规则已保存！');
      if (res?.data) setCronStatus(res.data);
    } catch (err) {
      safeToast('error', err?.response?.data?.error || '保存失败');
    } finally { setBackupSaving(false); }
  };

  const handleRunBackupNow = async () => {
    setBackupRunning(true);
    try {
      const res = await api.runBackupNow();
      safeToast('success', res?.message || '数据自动备份已触发！');
      setTimeout(fetchStatus, 1000);
    } catch { safeToast('error', '触发失败'); }
    finally { setBackupRunning(false); }
  };

  const handleSaveCert = async (e) => {
    e?.preventDefault();
    const expr = certType === 'custom' ? certCustom.trim() : certType;
    if (!expr) return safeToast('warning', '请输入有效的 Cron 表达式');
    setCertSaving(true);
    try {
      const res = await api.updateCertSchedule(expr, certEnabled);
      safeToast('success', res?.message || '域名证书监控定时规则已保存！');
      if (res?.data) setCronStatus(res.data);
    } catch (err) {
      safeToast('error', err?.response?.data?.error || '保存失败');
    } finally { setCertSaving(false); }
  };

  const handleRunCertNow = async () => {
    setCertRunning(true);
    try {
      const res = await api.runCertCheckNow();
      safeToast('success', res?.message || 'SSL 证书巡检已触发！');
      setTimeout(fetchStatus, 1000);
    } catch { safeToast('error', '触发失败'); }
    finally { setCertRunning(false); }
  };

  const s = cronStatus || {};

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between glass-panel p-5 rounded-2xl border border-slate-800/80">
        <div>
          <h1 className="text-xl font-bold text-white flex items-center space-x-2.5">
            <Clock className="w-6 h-6 text-blue-400" />
            <span>定时任务配置（三引擎独立调度）</span>
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            WHOIS 检测、告警推送与自动备份为三套<strong className="text-white">完全独立</strong>的定时任务，各自拥有独立周期、独立开关和独立触发记录。
            系统内置 <span className="text-emerald-400 font-medium">5秒/个</span> 全局 WHOIS 速率保护。
          </p>
        </div>
        <button
          type="button"
          onClick={fetchStatus}
          disabled={loading}
          className="flex items-center space-x-2 bg-slate-800 hover:bg-slate-700 text-slate-300 px-4 py-2 rounded-xl text-xs font-medium transition-all cursor-pointer border border-slate-700/60 shrink-0"
        >
          <RefreshCw className={`w-3.5 h-3.5 ${loading ? 'animate-spin' : ''}`} />
          <span>刷新状态</span>
        </button>
      </div>

      {/* Rate limit badge */}
      <div className="flex items-center space-x-3 px-4 py-3 rounded-xl bg-emerald-500/5 border border-emerald-500/20">
        <ShieldCheck className="w-4 h-4 text-emerald-400 shrink-0" />
        <p className="text-xs text-slate-400">
          <span className="text-emerald-400 font-medium">WHOIS 查询速率保护 5s/个</span>
          &nbsp;— 全系统互斥锁防止并发查询，彻底规避 Verisign、CNNIC、THNIC 等注册局的 IP 封禁风险。
        </p>
      </div>

      {/* Three columns — one per cron */}
      <div className="grid grid-cols-1 xl:grid-cols-3 gap-6">
        {/* ── WHOIS 检测 Cron ── */}
        <ScheduleSection
          title="WHOIS 到期数据检测"
          icon={Clock}
          accentColor="blue"
          presets={WHOIS_PRESETS}
          enabled={whoisEnabled}
          onToggle={setWhoisEnabled}
          scheduleType={whoisType}
          onSelectPreset={(v) => { setWhoisType(v); if (v !== 'custom') setWhoisCustom(''); }}
          customExpression={whoisCustom}
          onCustomChange={setWhoisCustom}
          onSave={handleSaveWhois}
          saving={whoisSaving}
          onRunNow={handleRunWhoisNow}
          runningNow={whoisRunning}
          isRunning={!!s.is_running_whois}
          lastTime={s.last_whois_time}
          nextTime={s.next_whois_time}
          statusLabel="定时查询 WHOIS / RDAP，更新域名到期时间（不推送告警）"
          formatDate={formatDate}
          runButtonLabel="立即执行 WHOIS 更新"
          runningLabel="WHOIS 检测中..."
        />

        {/* ── 告警推送 Cron ── */}
        <ScheduleSection
          title="到期告警推送通知"
          icon={BellRing}
          accentColor="amber"
          presets={ALERT_PRESETS}
          enabled={alertEnabled}
          onToggle={setAlertEnabled}
          scheduleType={alertType}
          onSelectPreset={(v) => { setAlertType(v); if (v !== 'custom') setAlertCustom(''); }}
          customExpression={alertCustom}
          onCustomChange={setAlertCustom}
          onSave={handleSaveAlert}
          saving={alertSaving}
          onRunNow={handleRunAlertNow}
          runningNow={alertRunning}
          isRunning={!!s.is_running_alert}
          lastTime={s.last_alert_time}
          nextTime={s.next_alert_time}
          statusLabel="读取已有到期数据，向配置通道推送告警（不执行 WHOIS 查询）"
          formatDate={formatDate}
          runButtonLabel="立即触发告警推送"
          runningLabel="推送检测中..."
        />

        {/* ── 自动备份 Cron ── */}
        <ScheduleSection
          title="自动备份数据至 Excel"
          icon={DatabaseBackup}
          accentColor="emerald"
          presets={BACKUP_PRESETS}
          enabled={backupEnabled}
          onToggle={setBackupEnabled}
          scheduleType={backupType}
          onSelectPreset={(v) => { setBackupType(v); if (v !== 'custom') setBackupCustom(''); }}
          customExpression={backupCustom}
          onCustomChange={setBackupCustom}
          onSave={handleSaveBackup}
          saving={backupSaving}
          onRunNow={handleRunBackupNow}
          runningNow={backupRunning}
          isRunning={!!s.is_running_backup}
          lastTime={s.last_backup_time}
          nextTime={s.next_backup_time}
          statusLabel="定时全量导出域名数据至 /data/godns 目录"
          formatDate={formatDate}
          runButtonLabel="立即触发备份"
          runningLabel="备份中..."
        />

        {/* ── 域名证书监控 Cron ── */}
        <ScheduleSection
          title="域名 SSL 证书到期监控"
          icon={ShieldCheck}
          accentColor="emerald"
          presets={WHOIS_PRESETS}
          enabled={certEnabled}
          onToggle={setCertEnabled}
          scheduleType={certType}
          onSelectPreset={(v) => { setCertType(v); if (v !== 'custom') setCertCustom(''); }}
          customExpression={certCustom}
          onCustomChange={setCertCustom}
          onSave={handleSaveCert}
          saving={certSaving}
          onRunNow={handleRunCertNow}
          runningNow={certRunning}
          isRunning={!!s.is_running_cert}
          lastTime={s.last_cert_time}
          nextTime={s.next_cert_time}
          statusLabel="仅对「域名分类管理」中开启了 SSL 证书监控的分类执行 TLS 握手探测"
          formatDate={formatDate}
          runButtonLabel="立即全量检测证书"
          runningLabel="正在检测证书..."
        />
      </div>
    </div>
  );
}
