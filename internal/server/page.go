package server

const pageHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Skill Hub</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=DM+Sans:ital,opsz,wght@0,9..40,300;0,9..40,400;0,9..40,500;0,9..40,600;0,9..40,700&family=JetBrains+Mono:wght@400;500&display=swap" rel="stylesheet">
<style>
*,*::before,*::after{box-sizing:border-box;margin:0;padding:0}

:root{
  --bg: #fafafa;
  --surface: #ffffff;
  --surface-alt: #f5f5f4;
  --border: #e7e5e4;
  --border-light: #f0eeec;
  --text: #1c1917;
  --text-secondary: #78716c;
  --text-tertiary: #a8a29e;
  --accent: #292524;
  --accent-light: #44403c;
  --accent-subtle: #f5f5f4;
  --link: #2563eb;
  --success: #16a34a;
  --success-bg: #f0fdf4;
  --danger: #dc2626;
  --danger-bg: #fef2f2;
  --radius: 8px;
  --radius-sm: 5px;
  --radius-lg: 12px;
  --shadow-sm: 0 1px 2px rgba(0,0,0,.04);
  --shadow: 0 1px 3px rgba(0,0,0,.06), 0 1px 2px rgba(0,0,0,.04);
  --shadow-lg: 0 4px 12px rgba(0,0,0,.08);
  --font: 'DM Sans', sans-serif;
  --mono: 'JetBrains Mono', monospace;
  --transition: .15s ease;
}

html,body{height:100%}
body{
  font-family:var(--font);
  background:var(--bg);
  color:var(--text);
  font-size:14px;
  line-height:1.6;
  display:flex;
  flex-direction:column;
  -webkit-font-smoothing:antialiased;
}

/* ── Header ──────────────────────────────────────────────── */
.header{
  background:var(--surface);
  border-bottom:1px solid var(--border);
  padding:0 40px;
  height:64px;
  display:flex;
  align-items:center;
  gap:24px;
  position:sticky;top:0;z-index:100;
}

.header-brand{
  display:flex;align-items:center;gap:10px;
  font-size:17px;font-weight:600;letter-spacing:-.02em;
  color:var(--text);
}

.header-brand svg{color:var(--accent)}

.header-meta{
  margin-left:auto;
  display:flex;align-items:center;gap:20px;
}

.meta-item{
  font-size:13px;color:var(--text-secondary);
  display:flex;align-items:center;gap:6px;
}
.meta-item strong{color:var(--text);font-weight:600}

.btn-refresh{
  display:inline-flex;align-items:center;gap:6px;
  background:var(--accent);color:#fff;
  border:none;border-radius:var(--radius);
  padding:8px 16px;
  font-family:var(--font);font-size:13px;font-weight:500;
  cursor:pointer;transition:background var(--transition);
}
.btn-refresh:hover{background:var(--accent-light)}
.btn-refresh svg{width:14px;height:14px}

.btn-icon{
  width:36px;height:36px;flex-shrink:0;
  display:inline-flex;align-items:center;justify-content:center;
  background:var(--surface);
  border:1px solid var(--border);
  border-radius:var(--radius);
  cursor:pointer;color:var(--text-secondary);
  transition:color var(--transition),border-color var(--transition),background var(--transition);
}
.btn-icon:hover{color:var(--text);border-color:var(--text-tertiary);background:var(--surface-alt)}
.btn-icon svg{width:16px;height:16px}

/* ── Settings Drawer ─────────────────────────────────────── */
.drawer-overlay{
  position:fixed;inset:0;
  background:rgba(28,25,23,.32);
  opacity:0;pointer-events:none;
  transition:opacity .18s ease;
  z-index:200;
}
.drawer-overlay.open{opacity:1;pointer-events:auto}

.drawer{
  position:fixed;top:0;right:0;bottom:0;
  width:520px;max-width:92vw;
  background:var(--surface);
  border-left:1px solid var(--border);
  box-shadow:-12px 0 40px rgba(0,0,0,.06);
  transform:translateX(100%);
  transition:transform .22s cubic-bezier(.32,.72,0,1);
  z-index:201;
  display:flex;flex-direction:column;
  overflow:hidden;
}
.drawer.open{transform:translateX(0)}

.drawer-header{
  padding:24px 28px 20px;
  border-bottom:1px solid var(--border-light);
  display:flex;align-items:flex-start;justify-content:space-between;gap:16px;
}
.drawer-title{
  font-size:18px;font-weight:700;letter-spacing:-.02em;
  color:var(--text);line-height:1.3;
}
.drawer-subtitle{
  font-size:12px;color:var(--text-tertiary);
  margin-top:4px;line-height:1.5;
}

.drawer-body{
  flex:1;overflow-y:auto;
  padding:24px 28px 32px;
  display:flex;flex-direction:column;gap:24px;
}

.field{display:flex;flex-direction:column;gap:8px}
.field-label{
  display:flex;align-items:baseline;justify-content:space-between;gap:12px;
  font-size:13px;font-weight:600;color:var(--text);letter-spacing:-.005em;
}
.field-tag{
  font-family:var(--mono);font-size:10px;font-weight:500;
  text-transform:uppercase;letter-spacing:.06em;
  color:var(--text-tertiary);
  background:var(--surface-alt);
  border:1px solid var(--border-light);
  border-radius:var(--radius-sm);
  padding:2px 7px;
}
.field-help{
  font-size:12px;color:var(--text-secondary);line-height:1.55;
}
.field-input{
  width:100%;
  font-family:var(--mono);font-size:13px;font-weight:400;
  color:var(--text);
  background:var(--surface);
  border:1px solid var(--border);
  border-radius:var(--radius);
  padding:11px 13px;
  outline:none;
  transition:border-color var(--transition),box-shadow var(--transition);
}
.field-input::placeholder{color:var(--text-tertiary)}
.field-input:hover{border-color:var(--text-tertiary)}
.field-input:focus{border-color:var(--accent);box-shadow:0 0 0 3px rgba(28,25,23,.06)}
.field-input.invalid{border-color:var(--danger);box-shadow:0 0 0 3px rgba(220,38,38,.08)}
.field-error{
  display:none;
  font-size:12px;color:var(--danger);
  font-family:var(--mono);
}
.field-error.show{display:block}

/* current values strip */
.current-strip{
  background:var(--surface-alt);
  border:1px solid var(--border-light);
  border-radius:var(--radius);
  padding:14px 16px;
  display:flex;flex-direction:column;gap:10px;
}
.current-row{display:flex;flex-direction:column;gap:2px}
.current-key{
  font-size:10px;font-weight:600;
  text-transform:uppercase;letter-spacing:.08em;
  color:var(--text-tertiary);
}
.current-val{
  font-family:var(--mono);font-size:12px;
  color:var(--text-secondary);
  word-break:break-all;
}
.current-val.empty{color:var(--text-tertiary);font-style:italic}

.config-meta{
  font-size:11px;color:var(--text-tertiary);
  font-family:var(--mono);
  word-break:break-all;
  padding-top:4px;
  border-top:1px dashed var(--border-light);
  margin-top:4px;
}

.drawer-footer{
  padding:16px 28px;
  border-top:1px solid var(--border-light);
  display:flex;align-items:center;justify-content:flex-end;gap:10px;
  background:var(--surface);
}
.btn-secondary{
  background:var(--surface);
  border:1px solid var(--border);
  border-radius:var(--radius);
  padding:9px 16px;
  font-family:var(--font);font-size:13px;font-weight:500;
  color:var(--text-secondary);cursor:pointer;
  transition:color var(--transition),border-color var(--transition),background var(--transition);
}
.btn-secondary:hover{color:var(--text);border-color:var(--text-tertiary);background:var(--surface-alt)}
.btn-primary{
  display:inline-flex;align-items:center;gap:7px;
  background:var(--accent);color:#fff;
  border:none;border-radius:var(--radius);
  padding:9px 18px;
  font-family:var(--font);font-size:13px;font-weight:500;
  cursor:pointer;
  transition:background var(--transition),opacity var(--transition);
}
.btn-primary:hover{background:var(--accent-light)}
.btn-primary[disabled]{opacity:.55;cursor:not-allowed;background:var(--accent)}
.btn-primary svg{width:14px;height:14px}
.btn-primary .spinner{
  width:13px;height:13px;border-radius:50%;
  border:2px solid rgba(255,255,255,.35);
  border-top-color:#fff;
  animation:spin .7s linear infinite;
}
@keyframes spin{to{transform:rotate(360deg)}}

/* ── Layout ──────────────────────────────────────────────── */
.layout{display:flex;flex:1;overflow:hidden}

/* ── Skill List Panel ────────────────────────────────────── */
.panel-list{
  flex:1;overflow-y:auto;
  padding:32px 40px;
}

.section-title{
  font-size:12px;font-weight:600;
  color:var(--text-tertiary);
  text-transform:uppercase;letter-spacing:.08em;
  margin-bottom:20px;
}

.skill-table{
  width:100%;border-collapse:collapse;
}

.skill-row{
  cursor:pointer;
  transition:background var(--transition);
  border-bottom:1px solid var(--border-light);
}
.skill-row:last-child{border-bottom:none}
.skill-row:hover{background:var(--surface-alt)}
.skill-row.active{background:var(--accent-subtle)}

.skill-row td{
  padding:16px 0;
  vertical-align:middle;
}
.skill-row td:first-child{padding-left:16px;border-radius:var(--radius) 0 0 var(--radius)}
.skill-row td:last-child{padding-right:16px;border-radius:0 var(--radius) var(--radius) 0}

.skill-name{
  font-size:15px;font-weight:600;
  color:var(--text);letter-spacing:-.01em;
}

.skill-files{
  font-size:12px;color:var(--text-tertiary);
  font-family:var(--mono);font-weight:400;
}

.binding-count{
  display:inline-flex;align-items:center;gap:5px;
  font-size:12px;font-weight:500;
  color:var(--text-secondary);
  background:var(--surface-alt);
  border:1px solid var(--border);
  border-radius:20px;
  padding:3px 10px;
}
.binding-count svg{width:12px;height:12px;color:var(--text-tertiary)}

.skill-arrow{
  color:var(--text-tertiary);
  transition:transform var(--transition);
}
.skill-row:hover .skill-arrow{transform:translateX(2px);color:var(--text-secondary)}

/* ── Detail Panel ────────────────────────────────────────── */
.panel-detail{
  width:480px;min-width:400px;
  background:var(--surface);
  border-left:1px solid var(--border);
  overflow-y:auto;
  display:flex;flex-direction:column;
  transition:width .2s ease,min-width .2s ease,opacity .2s ease;
}
.panel-detail.hidden{width:0;min-width:0;opacity:0;border-left:none;overflow:hidden;pointer-events:none}

.detail-header{
  padding:28px 28px 20px;
  border-bottom:1px solid var(--border-light);
  position:sticky;top:0;background:var(--surface);z-index:10;
}

.detail-top{display:flex;align-items:flex-start;justify-content:space-between;margin-bottom:12px}

.detail-name{
  font-size:22px;font-weight:700;
  letter-spacing:-.03em;
  color:var(--text);
  line-height:1.2;
}

.btn-close{
  width:32px;height:32px;
  display:flex;align-items:center;justify-content:center;
  border:none;background:var(--surface-alt);
  border-radius:var(--radius-sm);
  cursor:pointer;color:var(--text-secondary);
  transition:all var(--transition);
  flex-shrink:0;
}
.btn-close:hover{background:var(--border);color:var(--text)}
.btn-close svg{width:16px;height:16px}

.detail-path{
  font-family:var(--mono);font-size:12px;
  color:var(--text-tertiary);
  word-break:break-all;line-height:1.5;
}

.detail-body{padding:24px 28px;display:flex;flex-direction:column;gap:28px}

.detail-section{}
.detail-section-title{
  font-size:11px;font-weight:600;
  text-transform:uppercase;letter-spacing:.08em;
  color:var(--text-tertiary);
  margin-bottom:12px;
  display:flex;align-items:center;gap:6px;
}
.detail-section-title svg{width:13px;height:13px}

/* Files */
.file-chips{display:flex;flex-wrap:wrap;gap:6px}
.file-chip{
  font-family:var(--mono);font-size:11px;font-weight:500;
  background:var(--surface-alt);
  border:1px solid var(--border);
  border-radius:var(--radius-sm);
  padding:4px 10px;
  color:var(--text-secondary);
}

/* Bindings */
.binding-list{display:flex;flex-direction:column;gap:10px;list-style:none}
.binding-card{
  background:var(--surface-alt);
  border:1px solid var(--border-light);
  border-radius:var(--radius);
  padding:14px 16px;
  display:flex;align-items:center;gap:14px;
  transition:border-color var(--transition);
}
.binding-card:hover{border-color:var(--border)}

.binding-icon{
  width:36px;height:36px;flex-shrink:0;
  background:var(--surface);
  border:1px solid var(--border);
  border-radius:var(--radius-sm);
  display:flex;align-items:center;justify-content:center;
  color:var(--text-secondary);
}
.binding-icon svg{width:16px;height:16px}

.binding-info{flex:1;min-width:0}
.binding-project{font-size:13px;font-weight:600;color:var(--text)}
.binding-symlink{
  font-family:var(--mono);font-size:11px;
  color:var(--text-tertiary);
  margin-top:2px;
  white-space:nowrap;overflow:hidden;text-overflow:ellipsis;
}

.btn-unbind{
  flex-shrink:0;
  background:none;border:1px solid var(--border);
  border-radius:var(--radius-sm);
  padding:6px 12px;
  font-family:var(--font);font-size:12px;font-weight:500;
  color:var(--text-secondary);
  cursor:pointer;transition:all var(--transition);
}
.btn-unbind:hover{border-color:var(--danger);color:var(--danger);background:var(--danger-bg)}

/* ── Empty / Placeholder ─────────────────────────────────── */
.empty-state{
  display:flex;flex-direction:column;
  align-items:center;justify-content:center;
  padding:80px 20px;text-align:center;
  color:var(--text-tertiary);gap:12px;
}
.empty-state svg{width:48px;height:48px;color:var(--border);margin-bottom:4px}
.empty-state h3{font-size:16px;font-weight:600;color:var(--text-secondary)}
.empty-state p{font-size:13px;max-width:300px;line-height:1.6}

.detail-placeholder{
  display:flex;flex-direction:column;
  align-items:center;justify-content:center;
  height:100%;color:var(--text-tertiary);
  gap:8px;padding:40px;text-align:center;
}
.detail-placeholder svg{width:32px;height:32px;color:var(--border)}
.detail-placeholder p{font-size:13px}

/* ── Toast ───────────────────────────────────────────────── */
.toast{
  position:fixed;bottom:24px;right:24px;
  background:var(--surface);
  border:1px solid var(--border);
  border-radius:var(--radius);
  padding:12px 20px;
  box-shadow:var(--shadow-lg);
  font-size:13px;font-weight:500;
  z-index:999;
  transition:opacity .25s,transform .25s;
  opacity:0;transform:translateY(8px);
  pointer-events:none;
  display:flex;align-items:center;gap:8px;
}
.toast.show{opacity:1;transform:translateY(0);pointer-events:auto}
.toast.success{border-color:#bbf7d0;color:var(--success)}
.toast.error{border-color:#fecaca;color:var(--danger)}
.toast svg{width:16px;height:16px;flex-shrink:0}

/* ── Responsive ──────────────────────────────────────────── */
@media(max-width:900px){
  .header{padding:0 20px}
  .panel-list{padding:24px 20px}
  .layout{flex-direction:column}
  .panel-detail{width:100%!important;min-width:0!important;border-left:none;border-top:1px solid var(--border);max-height:60vh}
  .panel-detail.hidden{max-height:0;opacity:0}
}
</style>
</head>
<body>

<!-- ── Header ──────────────────────────────────────────── -->
<header class="header">
  <div class="header-brand">
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2L2 7l10 5 10-5-10-5z"/><path d="M2 17l10 5 10-5"/><path d="M2 12l10 5 10-5"/></svg>
    Skill Hub
  </div>
  <div class="header-meta">
    <span class="meta-item"><strong id="stat-skills">0</strong> skills</span>
    <span class="meta-item"><strong id="stat-bindings">0</strong> bindings</span>
    <button class="btn-icon" id="btn-settings" onclick="openSettings()" title="Settings" aria-label="Open settings">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg>
    </button>
    <button class="btn-refresh" onclick="loadSkills()">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="23 4 23 10 17 10"/><path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"/></svg>
      Refresh
    </button>
  </div>
</header>

<!-- ── Layout ──────────────────────────────────────────── -->
<div class="layout">

  <!-- Skill List -->
  <div class="panel-list" id="panel-list">
    <div class="section-title">Skills</div>
    <table class="skill-table" id="skill-table">
      <tbody id="skill-tbody"></tbody>
    </table>
    <div id="empty-container"></div>
  </div>

  <!-- Detail Panel -->
  <div class="panel-detail hidden" id="panel-detail">
    <div class="detail-placeholder" id="detail-content">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="18" height="18" rx="2"/><path d="M9 9h6v6H9z"/></svg>
      <p>Select a skill to view details</p>
    </div>
  </div>

</div>

<!-- ── Settings Drawer ──────────────────────────────────── -->
<div class="drawer-overlay" id="drawer-overlay" onclick="closeSettings()"></div>
<aside class="drawer" id="drawer" role="dialog" aria-labelledby="drawer-title" aria-modal="true">
  <div class="drawer-header">
    <div>
      <div class="drawer-title" id="drawer-title">Paths</div>
      <div class="drawer-subtitle">Where skill-hub looks for skills and project bindings. Saved changes apply immediately and are persisted to disk.</div>
    </div>
    <button class="btn-close" onclick="closeSettings()" aria-label="Close settings">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
    </button>
  </div>

  <form class="drawer-body" id="settings-form" onsubmit="event.preventDefault(); saveSettings()">

    <div class="current-strip" id="current-strip">
      <div class="current-row">
        <span class="current-key">Currently active · skills_dir</span>
        <span class="current-val" id="current-skills">—</span>
      </div>
      <div class="current-row">
        <span class="current-key">Currently active · search_root</span>
        <span class="current-val" id="current-search">—</span>
      </div>
      <div class="current-row">
        <span class="current-key">Currently active · global_dirs</span>
        <span class="current-val" id="current-globals">—</span>
      </div>
      <div class="config-meta" id="current-config-path"></div>
    </div>

    <div class="field">
      <label class="field-label" for="input-skills">
        Skills directory
        <span class="field-tag">skills_dir</span>
      </label>
      <div class="field-help">Each subdirectory inside this folder is treated as one skill. Symlinks in projects point back here.</div>
      <input class="field-input" id="input-skills" name="skills_dir" type="text" autocomplete="off" spellcheck="false" placeholder="/absolute/path/to/skills">
      <div class="field-error" id="error-skills"></div>
    </div>

    <div class="field">
      <label class="field-label" for="input-search">
        Search root
        <span class="field-tag">search_root</span>
      </label>
      <div class="field-help">A parent directory whose immediate children are scanned for <code style="font-family:var(--mono);font-size:11px;background:var(--surface-alt);padding:1px 5px;border-radius:3px">.codebuddy/skills</code> or <code style="font-family:var(--mono);font-size:11px;background:var(--surface-alt);padding:1px 5px;border-radius:3px">.claude/skills</code> symlinks.</div>
      <input class="field-input" id="input-search" name="search_root" type="text" autocomplete="off" spellcheck="false" placeholder="/absolute/path/to/projects">
      <div class="field-error" id="error-search"></div>
    </div>

    <div class="field">
      <label class="field-label" for="input-globals">
        Global skills directories
        <span class="field-tag">global_dirs</span>
      </label>
      <div class="field-help">Additional directories scanned for symlinks pointing into <code style="font-family:var(--mono);font-size:11px;background:var(--surface-alt);padding:1px 5px;border-radius:3px">skills_dir</code>. One absolute path per line. Leave empty to disable.</div>
      <textarea class="field-input" id="input-globals" name="global_dirs" rows="3" autocomplete="off" spellcheck="false" placeholder="/absolute/path/to/global/skills" style="resize:vertical;min-height:72px;line-height:1.5"></textarea>
      <div class="field-error" id="error-globals"></div>
    </div>

  </form>

  <div class="drawer-footer">
    <button type="button" class="btn-secondary" onclick="closeSettings()">Cancel</button>
    <button type="button" class="btn-primary" id="btn-save" onclick="saveSettings()">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"/></svg>
      <span>Save changes</span>
    </button>
  </div>
</aside>

<div class="toast" id="toast"></div>

<script>
let allSkills = [];
let activeIdx = -1;

document.addEventListener('DOMContentLoaded', loadSkills);

async function loadSkills() {
  try {
    const res = await fetch('/api/skills');
    if (!res.ok) throw new Error(await res.text());
    allSkills = await res.json();
    if (!allSkills) allSkills = [];
    renderList();
    updateStats();
    if (activeIdx >= 0 && activeIdx < allSkills.length) renderDetail();
  } catch(e) {
    showToast('Failed to load: ' + e.message, 'error');
  }
}

function updateStats() {
  document.getElementById('stat-skills').textContent = allSkills.length;
  const b = allSkills.reduce((n, s) => n + (s.bindings ? s.bindings.length : 0), 0);
  document.getElementById('stat-bindings').textContent = b;
}

function renderList() {
  const tbody = document.getElementById('skill-tbody');
  const empty = document.getElementById('empty-container');

  if (allSkills.length === 0) {
    tbody.innerHTML = '';
    empty.innerHTML = '<div class="empty-state">' +
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/></svg>' +
      '<h3>No skills found</h3>' +
      '<p>Add skill subdirectories to your skills directory to get started.</p></div>';
    return;
  }

  empty.innerHTML = '';
  tbody.innerHTML = allSkills.map((sk, i) => {
    const bc = sk.bindings ? sk.bindings.length : 0;
    const fc = sk.files ? sk.files.length : 0;
    const cls = i === activeIdx ? ' active' : '';
    return '<tr class="skill-row' + cls + '" onclick="selectSkill(' + i + ')">' +
      '<td><div class="skill-name">' + esc(sk.name) + '</div>' +
        '<div class="skill-files">' + fc + ' file' + (fc!==1?'s':'') + '</div></td>' +
      '<td style="text-align:right">' +
        '<span class="binding-count">' +
          '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>' +
          bc +
        '</span>' +
      '</td>' +
      '<td style="width:24px">' +
        '<span class="skill-arrow"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="9 18 15 12 9 6"/></svg></span>' +
      '</td>' +
    '</tr>';
  }).join('');
}

function selectSkill(idx) {
  activeIdx = idx;
  renderList();
  renderDetail();
}

function renderDetail() {
  const panel = document.getElementById('panel-detail');
  panel.classList.remove('hidden');

  if (activeIdx < 0 || activeIdx >= allSkills.length) {
    document.getElementById('detail-content').innerHTML =
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="18" height="18" rx="2"/><path d="M9 9h6v6H9z"/></svg>' +
      '<p>Select a skill to view details</p>';
    return;
  }

  const sk = allSkills[activeIdx];
  const bc = sk.bindings ? sk.bindings.length : 0;
  const fc = sk.files ? sk.files.length : 0;

  let html = '<div class="detail-header">' +
    '<div class="detail-top">' +
      '<div class="detail-name">' + esc(sk.name) + '</div>' +
      '<button class="btn-close" onclick="closeDetail()">' +
        '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>' +
      '</button>' +
    '</div>' +
    '<div class="detail-path">' + esc(sk.path) + '</div>' +
  '</div><div class="detail-body">';

  // Files section
  html += '<div class="detail-section">' +
    '<div class="detail-section-title">' +
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>' +
      'Files (' + fc + ')' +
    '</div>';
  if (fc === 0) {
    html += '<p style="color:var(--text-tertiary);font-size:13px">No files in this skill directory</p>';
  } else {
    html += '<div class="file-chips">';
    sk.files.forEach(f => { html += '<span class="file-chip">' + esc(f) + '</span>'; });
    html += '</div>';
  }
  html += '</div>';

  // Bindings section
  html += '<div class="detail-section">' +
    '<div class="detail-section-title">' +
      '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>' +
      'Bindings (' + bc + ')' +
    '</div>';
  if (bc === 0) {
    html += '<p style="color:var(--text-tertiary);font-size:13px">Not linked to any project</p>';
  } else {
    html += '<ul class="binding-list">';
    sk.bindings.forEach(b => {
      html += '<li class="binding-card">' +
        '<div class="binding-icon"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg></div>' +
        '<div class="binding-info">' +
          '<div class="binding-project">' + esc(b.project_name) + '</div>' +
          '<div class="binding-symlink" title="' + esc(b.symlink_path) + '">' + esc(b.symlink_path) + '</div>' +
        '</div>' +
        '<button class="btn-unbind" onclick="unbind(event,' + JSON.stringify(b.symlink_path) + ')">Unbind</button>' +
      '</li>';
    });
    html += '</ul>';
  }
  html += '</div></div>';

  panel.innerHTML = html;
}

async function unbind(event, symlinkPath) {
  event.stopPropagation();
  if (!confirm('Remove this binding?\\n\\n' + symlinkPath)) return;
  try {
    const res = await fetch('/api/bindings?path=' + encodeURIComponent(symlinkPath), {method:'DELETE'});
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || 'unknown error');
    showToast('Binding removed successfully', 'success');
    await loadSkills();
  } catch(e) {
    showToast('Failed: ' + e.message, 'error');
  }
}

function closeDetail() {
  activeIdx = -1;
  renderList();
  document.getElementById('panel-detail').classList.add('hidden');
}

function esc(s) {
  if (s == null) return '';
  return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
}

let toastTimer;
function showToast(msg, type) {
  const el = document.getElementById('toast');
  el.innerHTML = (type === 'success'
    ? '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/><polyline points="22 4 12 14.01 9 11.01"/></svg>'
    : '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="15" y1="9" x2="9" y2="15"/><line x1="9" y1="9" x2="15" y2="15"/></svg>')
    + esc(msg);
  el.className = 'toast show ' + (type || '');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { el.className = 'toast'; }, 3000);
}

/* ───────── Settings drawer ───────── */
let settingsCache = null;

async function openSettings() {
  // 先打开抽屉，同时拉最新配置；让 UI 有即时反馈
  document.getElementById('drawer').classList.add('open');
  document.getElementById('drawer-overlay').classList.add('open');
  document.body.style.overflow = 'hidden';
  // ESC 关
  document.addEventListener('keydown', escToClose);

  try {
    const res = await fetch('/api/config');
    if (!res.ok) throw new Error(await res.text());
    settingsCache = await res.json();
    fillSettingsForm(settingsCache);
  } catch (e) {
    showToast('Failed to load config: ' + e.message, 'error');
  }
}

function fillSettingsForm(cfg) {
  const skEl = document.getElementById('current-skills');
  const srEl = document.getElementById('current-search');
  const gdEl = document.getElementById('current-globals');
  skEl.textContent = cfg.skills_dir || '(unset)';
  srEl.textContent = cfg.search_root || '(unset)';
  skEl.classList.toggle('empty', !cfg.skills_dir);
  srEl.classList.toggle('empty', !cfg.search_root);

  const globals = Array.isArray(cfg.global_dirs) ? cfg.global_dirs.filter(Boolean) : [];
  gdEl.textContent = globals.length ? globals.join('  ·  ') : '(none)';
  gdEl.classList.toggle('empty', globals.length === 0);

  const meta = document.getElementById('current-config-path');
  meta.textContent = cfg.config_path ? 'config: ' + cfg.config_path : '';

  document.getElementById('input-skills').value = cfg.skills_dir || '';
  document.getElementById('input-search').value = cfg.search_root || '';
  document.getElementById('input-globals').value = globals.join('\n');
  clearFieldError('skills');
  clearFieldError('search');
  clearFieldError('globals');
}

function closeSettings() {
  document.getElementById('drawer').classList.remove('open');
  document.getElementById('drawer-overlay').classList.remove('open');
  document.body.style.overflow = '';
  document.removeEventListener('keydown', escToClose);
}

function escToClose(e) {
  if (e.key === 'Escape') closeSettings();
}

function setFieldError(name, msg) {
  document.getElementById('input-' + name).classList.add('invalid');
  const el = document.getElementById('error-' + name);
  el.textContent = msg;
  el.classList.add('show');
}
function clearFieldError(name) {
  document.getElementById('input-' + name).classList.remove('invalid');
  const el = document.getElementById('error-' + name);
  el.textContent = '';
  el.classList.remove('show');
}

async function saveSettings() {
  const skills = document.getElementById('input-skills').value.trim();
  const search = document.getElementById('input-search').value.trim();
  // global_dirs: 每行一个路径；同时容忍逗号 / 分号分隔，方便复制粘贴
  const rawGlobals = document.getElementById('input-globals').value;
  const globals = rawGlobals
    .split(/[\n,;]+/)
    .map(s => s.trim())
    .filter(Boolean);

  let bad = false;
  if (!skills) { setFieldError('skills', 'required'); bad = true; } else clearFieldError('skills');
  if (!search) { setFieldError('search', 'required'); bad = true; } else clearFieldError('search');
  clearFieldError('globals');
  if (bad) return;

  const btn = document.getElementById('btn-save');
  const label = btn.querySelector('span');
  const icon = btn.querySelector('svg');
  btn.disabled = true;
  if (icon) icon.style.display = 'none';
  // 注入 spinner
  let sp = btn.querySelector('.spinner');
  if (!sp) {
    sp = document.createElement('span');
    sp.className = 'spinner';
    btn.insertBefore(sp, label);
  }
  const oldLabel = label.textContent;
  label.textContent = 'Saving…';

  try {
    const res = await fetch('/api/config', {
      method: 'PUT',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({skills_dir: skills, search_root: search, global_dirs: globals}),
    });
    const data = await res.json();
    if (!res.ok) {
      // 把后端校验错误尽量定位到对应字段
      const msg = data.error || 'unknown error';
      if (/skills_dir/i.test(msg)) setFieldError('skills', msg);
      else if (/search_root/i.test(msg)) setFieldError('search', msg);
      else if (/global/i.test(msg)) setFieldError('globals', msg);
      throw new Error(msg);
    }
    settingsCache = data;
    fillSettingsForm(data);
    showToast('Paths updated · scanner reloaded', 'success');
    closeSettings();
    await loadSkills();
  } catch (e) {
    showToast('Failed: ' + e.message, 'error');
  } finally {
    btn.disabled = false;
    if (sp) sp.remove();
    if (icon) icon.style.display = '';
    label.textContent = oldLabel;
  }
}
</script>
</body>
</html>`
