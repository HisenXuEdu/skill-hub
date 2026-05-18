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
  cursor:pointer;transition:all var(--transition);
}
.btn-refresh:hover{background:var(--accent-light)}
.btn-refresh svg{width:14px;height:14px}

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
</script>
</body>
</html>`
