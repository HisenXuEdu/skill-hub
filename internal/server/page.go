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
.btn-refresh:disabled{opacity:.6;cursor:not-allowed}
.btn-refresh svg{width:14px;height:14px}

.btn-icon{
  width:36px;height:36px;flex-shrink:0;
  display:inline-flex;align-items:center;justify-content:center;
  background:var(--surface);
  border:1px solid var(--border);
  border-radius:var(--radius);
  cursor:pointer;color:var(--text-secondary);
  transition:color var(--transition),border-color var(--transition),background var(--transition);
  position:relative;
}
.btn-icon:hover{color:var(--text);border-color:var(--text-tertiary);background:var(--surface-alt)}
.btn-icon svg{width:16px;height:16px}

/* tiny "unread" / sync indicator on header icons */
.btn-icon .dot{
  position:absolute;top:6px;right:6px;
  width:8px;height:8px;border-radius:50%;
  background:var(--danger);
  border:2px solid var(--surface);
  display:none;
}
.btn-icon.has-changes .dot{display:block}
.btn-icon .badge{
  position:absolute;top:-4px;right:-4px;
  background:var(--accent);color:#fff;
  font-family:var(--mono);font-size:9px;font-weight:600;
  letter-spacing:.04em;
  padding:2px 5px;border-radius:8px;
  line-height:1;
  border:2px solid var(--surface);
  display:none;
}
.btn-icon .badge.show{display:block}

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

/* ── Git Drawer (left side) ──────────────────────────────── */
.drawer-left{
  position:fixed;top:0;left:0;bottom:0;
  width:560px;max-width:94vw;
  background:var(--surface);
  border-right:1px solid var(--border);
  box-shadow:12px 0 40px rgba(0,0,0,.06);
  transform:translateX(-100%);
  transition:transform .22s cubic-bezier(.32,.72,0,1);
  z-index:201;
  display:flex;flex-direction:column;
  overflow:hidden;
}
.drawer-left.open{transform:translateX(0)}

.git-summary{
  display:flex;flex-direction:column;gap:10px;
  padding:14px 16px;
  background:var(--surface-alt);
  border:1px solid var(--border-light);
  border-radius:var(--radius);
}
.git-row{
  display:flex;align-items:center;gap:10px;
  font-size:12px;color:var(--text-secondary);
}
.git-row .k{
  font-size:10px;font-weight:600;
  text-transform:uppercase;letter-spacing:.08em;
  color:var(--text-tertiary);
  min-width:80px;
}
.git-row .v{
  font-family:var(--mono);font-size:12px;
  color:var(--text);
  word-break:break-all;
  flex:1;
}
.git-row .v.muted{color:var(--text-tertiary);font-style:italic}

.git-branch-pill{
  display:inline-flex;align-items:center;gap:6px;
  font-family:var(--mono);font-size:12px;font-weight:600;
  color:var(--text);
  background:var(--surface);
  border:1px solid var(--border);
  border-radius:20px;
  padding:3px 10px 3px 8px;
}
.git-branch-pill svg{width:11px;height:11px;color:var(--text-secondary)}

.sync-pills{display:inline-flex;gap:6px;align-items:center}
.sync-pill{
  display:inline-flex;align-items:center;gap:4px;
  font-family:var(--mono);font-size:11px;font-weight:600;
  color:var(--text-secondary);
  background:var(--surface);
  border:1px solid var(--border);
  border-radius:14px;
  padding:2px 8px;
}
.sync-pill.ahead{color:var(--success);border-color:#bbf7d0;background:var(--success-bg)}
.sync-pill.behind{color:#b45309;border-color:#fde68a;background:#fffbeb}
.sync-pill svg{width:10px;height:10px}

.git-actions{
  display:flex;gap:8px;
  padding:0 0 4px 0;
}
.git-actions .btn-action{
  flex:1;
  display:inline-flex;align-items:center;justify-content:center;gap:7px;
  background:var(--surface);
  border:1px solid var(--border);
  border-radius:var(--radius);
  padding:11px 14px;
  font-family:var(--font);font-size:13px;font-weight:600;
  color:var(--text);cursor:pointer;
  transition:all var(--transition);
  letter-spacing:-.005em;
}
.git-actions .btn-action:hover{border-color:var(--text);background:var(--surface-alt)}
.git-actions .btn-action[disabled]{opacity:.5;cursor:not-allowed;background:var(--surface-alt)}
.git-actions .btn-action svg{width:14px;height:14px}
.git-actions .btn-action.primary{background:var(--accent);color:#fff;border-color:var(--accent)}
.git-actions .btn-action.primary:hover{background:var(--accent-light)}
.git-actions .btn-action .spinner{
  width:13px;height:13px;border-radius:50%;
  border:2px solid currentColor;
  border-top-color:transparent;
  opacity:.6;
  animation:spin .7s linear infinite;
}

.commit-msg-wrap{display:flex;flex-direction:column;gap:6px}
.commit-msg-wrap label{
  font-size:10px;font-weight:600;
  text-transform:uppercase;letter-spacing:.08em;
  color:var(--text-tertiary);
}
.commit-msg-wrap input{
  font-family:var(--font);font-size:13px;
  color:var(--text);
  background:var(--surface);
  border:1px solid var(--border);
  border-radius:var(--radius);
  padding:9px 12px;
  outline:none;
  transition:border-color var(--transition),box-shadow var(--transition);
}
.commit-msg-wrap input:hover{border-color:var(--text-tertiary)}
.commit-msg-wrap input:focus{border-color:var(--accent);box-shadow:0 0 0 3px rgba(28,25,23,.06)}

/* Changes list */
.changes-header{
  display:flex;align-items:baseline;justify-content:space-between;
  margin-top:4px;
}
.changes-header h4{
  font-size:11px;font-weight:600;
  text-transform:uppercase;letter-spacing:.08em;
  color:var(--text-tertiary);
}
.changes-header .count{
  font-family:var(--mono);font-size:11px;
  color:var(--text-tertiary);
}

.change-list{
  display:flex;flex-direction:column;gap:2px;
  list-style:none;
}
.change-item{
  display:flex;align-items:center;gap:10px;
  padding:8px 12px;
  border-radius:var(--radius-sm);
  cursor:pointer;
  transition:background var(--transition);
  border:1px solid transparent;
}
.change-item:hover{background:var(--surface-alt)}
.change-item.active{
  background:var(--surface-alt);
  border-color:var(--border);
}
.change-status{
  flex-shrink:0;
  width:18px;height:18px;
  display:inline-flex;align-items:center;justify-content:center;
  font-family:var(--mono);font-size:10px;font-weight:700;
  border-radius:4px;
  color:#fff;
  letter-spacing:-.02em;
}
.change-status[data-s="M"]{background:#b45309}     /* amber */
.change-status[data-s="A"]{background:#16a34a}     /* green */
.change-status[data-s="D"]{background:#dc2626}     /* red */
.change-status[data-s="R"]{background:#7c3aed}     /* violet */
.change-status[data-s="C"]{background:#0891b2}     /* cyan */
.change-status[data-s="U"]{background:#dc2626}     /* red conflict */
.change-status[data-s="?"]{background:#78716c}     /* stone untracked */
.change-status[data-s="T"]{background:#475569}

.change-path{
  font-family:var(--mono);font-size:12px;
  color:var(--text);
  flex:1;min-width:0;
  white-space:nowrap;overflow:hidden;text-overflow:ellipsis;
  direction:rtl;text-align:left;
}
.change-orig{
  font-family:var(--mono);font-size:10px;
  color:var(--text-tertiary);
  flex-shrink:0;
}

.git-empty{
  padding:40px 20px;text-align:center;
  display:flex;flex-direction:column;align-items:center;gap:10px;
  color:var(--text-tertiary);
}
.git-empty svg{width:36px;height:36px;color:var(--border)}
.git-empty p{font-size:13px;max-width:280px;line-height:1.5}

/* Diff viewer modal-ish bottom panel */
.diff-panel{
  border-top:1px solid var(--border-light);
  background:var(--surface-alt);
  display:flex;flex-direction:column;
  max-height:60%;
  overflow:hidden;
}
.diff-panel-head{
  display:flex;align-items:center;gap:10px;
  padding:10px 16px;
  background:var(--surface);
  border-bottom:1px solid var(--border-light);
}
.diff-panel-head .file{
  font-family:var(--mono);font-size:12px;font-weight:500;
  color:var(--text);
  flex:1;min-width:0;
  white-space:nowrap;overflow:hidden;text-overflow:ellipsis;
  direction:rtl;text-align:left;
}
.diff-panel-head .close{
  width:24px;height:24px;
  display:flex;align-items:center;justify-content:center;
  background:none;border:none;border-radius:4px;
  cursor:pointer;color:var(--text-tertiary);
}
.diff-panel-head .close:hover{background:var(--surface-alt);color:var(--text)}
.diff-panel-head .close svg{width:14px;height:14px}

.diff-body{
  flex:1;overflow:auto;
  font-family:var(--mono);font-size:11.5px;line-height:1.55;
  padding:8px 0;
  background:#1c1917;color:#e7e5e4;
}
.diff-body pre{
  margin:0;padding:0;
}
.diff-body .ln{display:block;padding:0 16px;white-space:pre}
.diff-body .ln.add{background:rgba(22,163,74,.16);color:#86efac}
.diff-body .ln.del{background:rgba(220,38,38,.18);color:#fca5a5}
.diff-body .ln.hunk{color:#7dd3fc;background:rgba(125,211,252,.08)}
.diff-body .ln.meta{color:#a8a29e}
.diff-empty{
  padding:30px 20px;text-align:center;
  color:var(--text-tertiary);font-size:13px;
}

/* Output log (push/pull) */
.git-log{
  font-family:var(--mono);font-size:11.5px;line-height:1.6;
  background:#1c1917;color:#e7e5e4;
  border-radius:var(--radius);
  padding:14px 16px;
  white-space:pre-wrap;word-break:break-all;
  max-height:240px;overflow:auto;
}
.git-log.error{color:#fca5a5}
.git-log .cmd{color:#fbbf24}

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
.btn-unbind:disabled{opacity:.6;cursor:not-allowed;border-color:var(--border);color:var(--text-tertiary);background:none}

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

/* ── Confirm Modal ──────────────────────────────────────── */
.confirm-overlay{
  position:fixed;inset:0;
  background:rgba(28,25,23,.48);
  backdrop-filter:blur(3px);
  -webkit-backdrop-filter:blur(3px);
  display:flex;align-items:center;justify-content:center;
  z-index:500;
  opacity:0;
  animation:confirmFadeIn .18s ease forwards;
}
@keyframes confirmFadeIn{to{opacity:1}}

.confirm-card{
  background:var(--surface);
  border:1px solid var(--border);
  border-radius:var(--radius-lg);
  box-shadow:0 20px 60px rgba(0,0,0,.18),0 2px 8px rgba(0,0,0,.06);
  width:420px;max-width:90vw;
  overflow:hidden;
  transform:translateY(8px) scale(.97);
  animation:confirmSlideIn .22s cubic-bezier(.32,.72,0,1) forwards;
}
@keyframes confirmSlideIn{to{transform:translateY(0) scale(1)}}

.confirm-body{
  padding:28px 28px 20px;
  display:flex;flex-direction:column;gap:14px;
}

.confirm-icon{
  width:40px;height:40px;
  border-radius:50%;
  background:var(--danger-bg);
  border:1px solid #fecaca;
  display:flex;align-items:center;justify-content:center;
  color:var(--danger);
  flex-shrink:0;
}
.confirm-icon svg{width:18px;height:18px}

.confirm-title{
  font-size:16px;font-weight:700;
  letter-spacing:-.02em;
  color:var(--text);
  line-height:1.3;
}

.confirm-desc{
  font-size:13px;color:var(--text-secondary);
  line-height:1.55;
}

.confirm-path{
  font-family:var(--mono);font-size:12px;
  color:var(--text);
  background:var(--surface-alt);
  border:1px solid var(--border-light);
  border-radius:var(--radius-sm);
  padding:10px 13px;
  word-break:break-all;
  line-height:1.5;
}

.confirm-footer{
  padding:16px 28px;
  border-top:1px solid var(--border-light);
  display:flex;align-items:center;justify-content:flex-end;gap:10px;
  background:var(--surface-alt);
}

.confirm-footer .btn-cancel{
  background:var(--surface);
  border:1px solid var(--border);
  border-radius:var(--radius);
  padding:9px 18px;
  font-family:var(--font);font-size:13px;font-weight:500;
  color:var(--text-secondary);cursor:pointer;
  transition:all var(--transition);
}
.confirm-footer .btn-cancel:hover{color:var(--text);border-color:var(--text-tertiary);background:var(--surface)}

.confirm-footer .btn-danger{
  display:inline-flex;align-items:center;gap:7px;
  background:var(--danger);color:#fff;
  border:none;border-radius:var(--radius);
  padding:9px 18px;
  font-family:var(--font);font-size:13px;font-weight:600;
  cursor:pointer;
  transition:background var(--transition),opacity var(--transition);
  letter-spacing:-.005em;
}
.confirm-footer .btn-danger:hover{background:#b91c1c}
.confirm-footer .btn-danger:focus-visible{outline:2px solid var(--danger);outline-offset:2px}
.confirm-footer .btn-danger .spinner{
  width:13px;height:13px;border-radius:50%;
  border:2px solid rgba(255,255,255,.35);
  border-top-color:#fff;
  animation:spin .7s linear infinite;
}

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

/* ── Commands Drawer ─────────────────────────────────────── */
.cmd-intro{
  font-size:13px;color:var(--text-secondary);line-height:1.6;
  padding-bottom:4px;
}
.cmd-intro code{
  font-family:var(--mono);font-size:12px;
  background:var(--surface-alt);
  border:1px solid var(--border-light);
  padding:1px 6px;border-radius:4px;
  color:var(--text);
}

.cmd-group{display:flex;flex-direction:column;gap:10px}
.cmd-group-head{
  display:flex;align-items:baseline;gap:10px;
  padding-bottom:6px;
  border-bottom:1px solid var(--border-light);
}
.cmd-group-title{
  font-size:11px;font-weight:600;
  text-transform:uppercase;letter-spacing:.1em;
  color:var(--text-tertiary);
}
.cmd-group-hint{
  font-size:11px;color:var(--text-tertiary);
  font-family:var(--mono);
}

.cmd-list{
  display:flex;flex-direction:column;gap:6px;
  list-style:none;
}
.cmd-item{
  display:grid;
  grid-template-columns:1fr auto;
  align-items:start;
  gap:8px 14px;
  padding:12px 14px;
  background:var(--surface);
  border:1px solid var(--border-light);
  border-radius:var(--radius);
  transition:border-color var(--transition),background var(--transition);
}
.cmd-item:hover{border-color:var(--border);background:var(--surface-alt)}

.cmd-line{
  font-family:var(--mono);font-size:12.5px;
  color:var(--text);
  line-height:1.5;
  word-break:break-word;
  display:flex;align-items:baseline;gap:7px;
  min-width:0;
}
.cmd-prompt{
  color:var(--text-tertiary);
  font-weight:500;
  user-select:none;
  flex-shrink:0;
}
.cmd-bin{font-weight:600;color:var(--text)}
.cmd-sub{color:var(--text);font-weight:500}
.cmd-arg{color:#7c3aed}    /* required arg */
.cmd-opt{color:#b45309}    /* optional arg */
.cmd-flag{color:#0891b2}   /* flag */

.cmd-copy{
  flex-shrink:0;
  display:inline-flex;align-items:center;justify-content:center;
  width:28px;height:28px;
  background:transparent;
  border:1px solid transparent;
  border-radius:var(--radius-sm);
  cursor:pointer;color:var(--text-tertiary);
  transition:all var(--transition);
  margin-top:-3px;
}
.cmd-item:hover .cmd-copy{border-color:var(--border)}
.cmd-copy:hover{color:var(--text);background:var(--surface);border-color:var(--border)!important}
.cmd-copy svg{width:13px;height:13px}
.cmd-copy.copied{color:var(--success);border-color:#bbf7d0!important;background:var(--success-bg)!important}

.cmd-desc{
  grid-column:1 / -1;
  font-size:12.5px;color:var(--text-secondary);
  line-height:1.55;
}
.cmd-desc .tag{
  display:inline-block;
  font-family:var(--mono);font-size:10px;font-weight:600;
  text-transform:uppercase;letter-spacing:.06em;
  color:var(--text-tertiary);
  background:var(--surface-alt);
  border:1px solid var(--border-light);
  padding:1px 6px;border-radius:4px;
  margin-right:6px;vertical-align:1px;
}
.cmd-desc code{
  font-family:var(--mono);font-size:11.5px;
  color:var(--text);
  background:var(--surface-alt);
  border:1px solid var(--border-light);
  padding:0 5px;border-radius:3px;
}

.cmd-legend{
  display:flex;flex-wrap:wrap;gap:6px 14px;
  padding:10px 12px;
  background:var(--surface-alt);
  border:1px dashed var(--border);
  border-radius:var(--radius);
  font-family:var(--mono);font-size:11px;
}
.cmd-legend span{display:inline-flex;align-items:center;gap:5px;color:var(--text-secondary)}
.cmd-legend .swatch{
  display:inline-block;width:8px;height:8px;border-radius:2px;
}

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
    <button class="btn-icon" id="btn-commands" onclick="openCommands()" title="Commands reference" aria-label="Open commands reference">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="4 17 10 11 4 5"/><line x1="12" y1="19" x2="20" y2="19"/></svg>
    </button>
    <button class="btn-icon" id="btn-git" onclick="openGit()" title="Git · sync skills repo" aria-label="Open git panel">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="18" cy="18" r="3"/><circle cx="6" cy="6" r="3"/><path d="M13 6h3a2 2 0 0 1 2 2v7"/><line x1="6" y1="9" x2="6" y2="21"/></svg>
      <span class="dot"></span>
      <span class="badge" id="git-badge"></span>
    </button>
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

<!-- ── Git Drawer (left) ────────────────────────────────── -->
<aside class="drawer-left" id="drawer-git" role="dialog" aria-labelledby="git-drawer-title" aria-modal="true">
  <div class="drawer-header">
    <div>
      <div class="drawer-title" id="git-drawer-title">Sync skills</div>
      <div class="drawer-subtitle">Track, pull and push changes inside the skills repository. All commands run in <span style="font-family:var(--mono);font-size:11px;background:var(--surface-alt);padding:1px 5px;border-radius:3px" id="git-dir-label">skills_dir</span>.</div>
    </div>
    <button class="btn-close" onclick="closeGit()" aria-label="Close git panel">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
    </button>
  </div>

  <div class="drawer-body" id="git-drawer-body">
    <div class="git-summary" id="git-summary">
      <div class="git-row">
        <span class="k">Branch</span>
        <span class="v" id="git-branch-cell"><span class="git-branch-pill"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="6" y1="3" x2="6" y2="15"/><circle cx="18" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><path d="M18 9a9 9 0 0 1-9 9"/></svg><span id="git-branch">—</span></span></span>
      </div>
      <div class="git-row">
        <span class="k">Upstream</span>
        <span class="v" id="git-upstream">—</span>
      </div>
      <div class="git-row">
        <span class="k">Sync</span>
        <span class="v" id="git-sync"><span class="sync-pills" id="git-sync-pills"></span></span>
      </div>
      <div class="git-row" id="git-lastcommit-row" style="display:none">
        <span class="k">Last commit</span>
        <span class="v" id="git-lastcommit"></span>
      </div>
    </div>

    <div class="commit-msg-wrap">
      <label for="git-msg">Commit message (used by push)</label>
      <input id="git-msg" type="text" autocomplete="off" spellcheck="false" placeholder="update skills" value="update skills">
    </div>

    <div class="git-actions">
      <button type="button" class="btn-action" id="btn-pull" onclick="gitPull()">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><polyline points="19 12 12 19 5 12"/></svg>
        <span>Pull</span>
      </button>
      <button type="button" class="btn-action primary" id="btn-push" onclick="gitPush()">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 19V5"/><polyline points="5 12 12 5 19 12"/></svg>
        <span>Commit &amp; Push</span>
      </button>
      <button type="button" class="btn-icon" onclick="refreshGit()" title="Refresh status" aria-label="Refresh git status" style="width:42px;height:auto">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="23 4 23 10 17 10"/><path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"/></svg>
      </button>
    </div>

    <div class="changes-header">
      <h4>Changes</h4>
      <span class="count" id="git-changes-count">0 files</span>
    </div>
    <div id="git-changes-container"></div>

    <div id="git-output-container"></div>
  </div>

  <div class="diff-panel" id="diff-panel" style="display:none">
    <div class="diff-panel-head">
      <span class="file" id="diff-file" title=""></span>
      <button class="close" onclick="closeDiff()" aria-label="Close diff">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
      </button>
    </div>
    <div class="diff-body" id="diff-body"><div class="diff-empty">Loading…</div></div>
  </div>
</aside>

<!-- ── Commands Drawer (right, reuses .drawer styles) ───── -->
<aside class="drawer" id="drawer-commands" role="dialog" aria-labelledby="commands-drawer-title" aria-modal="true">
  <div class="drawer-header">
    <div>
      <div class="drawer-title" id="commands-drawer-title">Commands</div>
      <div class="drawer-subtitle">Everything <span style="font-family:var(--mono);font-size:11px;background:var(--surface-alt);padding:1px 5px;border-radius:3px">skill-hub</span> can do from your terminal. Click any line to copy it.</div>
    </div>
    <button class="btn-close" onclick="closeCommands()" aria-label="Close commands reference">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
    </button>
  </div>

  <div class="drawer-body">

    <div class="cmd-intro">
      Two binaries cooperate behind the same <code>skill-hub</code> command:
      a small <strong>launcher script</strong> manages the background Web UI
      (start / stop / logs / rebuild) and forwards everything else to the real
      <strong>Go binary</strong>, which owns the CLI subcommands and the HTTP server.
    </div>

    <div class="cmd-legend" aria-label="Argument legend">
      <span><span class="swatch" style="background:#7c3aed"></span><span class="cmd-arg">&lt;required&gt;</span></span>
      <span><span class="swatch" style="background:#b45309"></span><span class="cmd-opt">[optional]</span></span>
      <span><span class="swatch" style="background:#0891b2"></span><span class="cmd-flag">--flag</span></span>
    </div>

    <!-- Launcher -->
    <div class="cmd-group">
      <div class="cmd-group-head">
        <span class="cmd-group-title">Launcher · background service</span>
        <span class="cmd-group-hint">script/skill-hub.sh</span>
      </div>
      <ul class="cmd-list" id="cmd-list-launcher"></ul>
    </div>

    <!-- Skill operations -->
    <div class="cmd-group">
      <div class="cmd-group-head">
        <span class="cmd-group-title">Skills</span>
        <span class="cmd-group-hint">list · bind</span>
      </div>
      <ul class="cmd-list" id="cmd-list-skills"></ul>
    </div>

    <!-- Git sync -->
    <div class="cmd-group">
      <div class="cmd-group-head">
        <span class="cmd-group-title">Git sync</span>
        <span class="cmd-group-hint">runs inside skills_dir</span>
      </div>
      <ul class="cmd-list" id="cmd-list-git"></ul>
    </div>

    <!-- Config -->
    <div class="cmd-group">
      <div class="cmd-group-head">
        <span class="cmd-group-title">Config</span>
        <span class="cmd-group-hint">~/.config/skill-hub/config.toml</span>
      </div>
      <ul class="cmd-list" id="cmd-list-config"></ul>
    </div>

    <!-- Shell completion -->
    <div class="cmd-group">
      <div class="cmd-group-head">
        <span class="cmd-group-title">Shell completion</span>
        <span class="cmd-group-hint">bash · zsh</span>
      </div>
      <ul class="cmd-list" id="cmd-list-completion"></ul>
    </div>

    <!-- Flags (override) -->
    <div class="cmd-group">
      <div class="cmd-group-head">
        <span class="cmd-group-title">Flags · temporary overrides</span>
        <span class="cmd-group-hint">flag &gt; env &gt; config</span>
      </div>
      <ul class="cmd-list" id="cmd-list-flags"></ul>
    </div>

  </div>
</aside>

<!-- ── Settings Drawer ──────────────────────────────────── -->
<div class="drawer-overlay" id="drawer-overlay" onclick="closeAllDrawers()"></div>
<aside class="drawer" id="drawer" role="dialog" aria-labelledby="drawer-title" aria-modal="true">
  <div class="drawer-header">
    <div>
      <div class="drawer-title" id="drawer-title">Paths</div>
      <div class="drawer-subtitle">Where skill-hub looks for skills and project bindings. Saved changes apply immediately and are persisted to disk. Paths starting with <code style="font-family:var(--mono);font-size:11px;background:var(--surface-alt);padding:1px 5px;border-radius:3px">~</code> will be expanded to your home directory on save.</div>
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
  const btn = document.querySelector('.btn-refresh');
  const icon = btn.querySelector('svg');
  const oldText = btn.textContent.trim();
  btn.disabled = true;
  icon.style.animation = 'spin .7s linear infinite';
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
  } finally {
    btn.disabled = false;
    icon.style.animation = '';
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
        '<button class="btn-unbind" data-path="' + esc(b.symlink_path) + '" onclick="unbind(event, this)">Unbind</button>' +
      '</li>';
    });
    html += '</ul>';
  }
  html += '</div></div>';

  panel.innerHTML = html;
}

async function unbind(event, btnEl) {
  event.stopPropagation();
  const symlinkPath = btnEl.getAttribute('data-path');
  const confirmed = await showConfirm(symlinkPath);
  if (!confirmed) return;
  const oldText = btnEl.textContent;
  btnEl.disabled = true;
  btnEl.textContent = 'Removing…';
  btnEl.style.opacity = '.6';
  try {
    const res = await fetch('/api/bindings?path=' + encodeURIComponent(symlinkPath), {method:'DELETE'});
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || 'unknown error');
    showToast('Binding removed successfully', 'success');
    await loadSkills();
  } catch(e) {
    showToast('Failed: ' + e.message, 'error');
    btnEl.disabled = false;
    btnEl.textContent = oldText;
    btnEl.style.opacity = '';
  }
}

function showConfirm(symlinkPath) {
  return new Promise(resolve => {
    const overlay = document.createElement('div');
    overlay.className = 'confirm-overlay';
    overlay.innerHTML =
      '<div class="confirm-card">' +
        '<div class="confirm-body">' +
          '<div class="confirm-icon">' +
            '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>' +
          '</div>' +
          '<div class="confirm-title">Remove binding</div>' +
          '<div class="confirm-desc">This will delete the symlink. The skill itself remains in the hub and can be re-bound later.</div>' +
          '<div class="confirm-path">' + esc(symlinkPath) + '</div>' +
        '</div>' +
        '<div class="confirm-footer">' +
          '<button type="button" class="btn-cancel">Cancel</button>' +
          '<button type="button" class="btn-danger">' +
            '<svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>' +
            '<span>Remove</span>' +
          '</button>' +
        '</div>' +
      '</div>';

    function dismiss(value) {
      overlay.style.opacity = '0';
      overlay.style.transition = 'opacity .15s ease';
      setTimeout(() => { overlay.remove(); }, 160);
      document.removeEventListener('keydown', onKey);
      resolve(value);
    }

    function onKey(e) {
      if (e.key === 'Escape') dismiss(false);
      if (e.key === 'Enter') dismiss(true);
    }

    overlay.querySelector('.btn-cancel').onclick = () => dismiss(false);
    overlay.querySelector('.btn-danger').onclick = () => dismiss(true);
    overlay.addEventListener('click', e => { if (e.target === overlay) dismiss(false); });
    document.addEventListener('keydown', onKey);

    document.body.appendChild(overlay);
    overlay.querySelector('.btn-danger').focus();
  });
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
  if (e.key === 'Escape') closeAllDrawers();
}

function closeAllDrawers() {
  closeSettings();
  closeGit();
  closeCommands();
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

  // 快照"提交前的当前值"，用于 toast 区分"真的有变化"vs"展开后等于现值"
  // —— 没有这一步的话，输入 ~/foo（展开后等于现值）会跟"啥也没改但点了保存"
  // 一样显示 "Paths updated"，让用户误以为"保存成功但我的输入丢了"。
  const before = settingsCache ? {
    skills_dir: settingsCache.skills_dir || '',
    search_root: settingsCache.search_root || '',
    global_dirs: (settingsCache.global_dirs || []).slice().sort().join('|'),
  } : null;
  // 用户输入是否包含 ~（用于展开提示）
  const inputHasTilde = skills.startsWith('~') || search.startsWith('~') ||
    globals.some(g => g.startsWith('~'));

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

    // 计算"真的变了吗" —— 跟提交前的快照逐字段比较
    const after = {
      skills_dir: data.skills_dir || '',
      search_root: data.search_root || '',
      global_dirs: (data.global_dirs || []).slice().sort().join('|'),
    };
    const changed = !before ||
      before.skills_dir !== after.skills_dir ||
      before.search_root !== after.search_root ||
      before.global_dirs !== after.global_dirs;

    let toastMsg, toastKind;
    if (!changed && inputHasTilde) {
      // 输入了 ~ 但展开后 == 当前值：明确告知"没变化"，避免"输入被吞了"的错觉
      toastMsg = 'No changes · ~ expanded to current path';
      toastKind = 'success';
    } else if (!changed) {
      toastMsg = 'No changes · already up to date';
      toastKind = 'success';
    } else if (inputHasTilde) {
      toastMsg = 'Paths updated · ~ expanded to absolute path';
      toastKind = 'success';
    } else {
      toastMsg = 'Paths updated · scanner reloaded';
      toastKind = 'success';
    }
    showToast(toastMsg, toastKind);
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

/* ───────── Git drawer ───────── */
let gitState = null;        // 最近一次 /api/git/status 的响应
let gitBusy = false;        // pull / push 进行中
let activeDiffPath = null;  // 当前 diff 面板展示的文件

// 后台轮询：每 30s 刷一次 status，让 header 的 badge 保持最新
// 仅在页面可见时拉取，避免后台标签页里频繁打 git
let gitPollTimer = null;

document.addEventListener('DOMContentLoaded', () => {
  fetchGitStatus().catch(()=>{});  // 首屏静默拉一次，更新 header badge
  startGitPolling();
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) stopGitPolling();
    else { fetchGitStatus().catch(()=>{}); startGitPolling(); }
  });
});

function startGitPolling() {
  stopGitPolling();
  gitPollTimer = setInterval(() => { fetchGitStatus().catch(()=>{}); }, 30000);
}
function stopGitPolling() {
  if (gitPollTimer) { clearInterval(gitPollTimer); gitPollTimer = null; }
}

async function openGit() {
  document.getElementById('drawer-git').classList.add('open');
  document.getElementById('drawer-overlay').classList.add('open');
  document.body.style.overflow = 'hidden';
  document.addEventListener('keydown', escToClose);
  closeDiff();
  await fetchGitStatus(true);
}

function closeGit() {
  const dg = document.getElementById('drawer-git');
  if (!dg.classList.contains('open')) return;
  dg.classList.remove('open');
  // 仅当 settings 也关了时才隐藏 overlay
  const ds = document.getElementById('drawer');
  if (!ds.classList.contains('open')) {
    document.getElementById('drawer-overlay').classList.remove('open');
    document.body.style.overflow = '';
    document.removeEventListener('keydown', escToClose);
  }
}

async function refreshGit() {
  await fetchGitStatus(true);
}

async function fetchGitStatus(updateOpenView) {
  try {
    const res = await fetch('/api/git/status');
    if (!res.ok) throw new Error(await res.text());
    gitState = await res.json();
    updateGitBadge();
    if (updateOpenView || document.getElementById('drawer-git').classList.contains('open')) {
      renderGitDrawer();
    }
  } catch(e) {
    if (updateOpenView) showToast('Git status failed: ' + e.message, 'error');
  }
}

function updateGitBadge() {
  const btn = document.getElementById('btn-git');
  const badge = document.getElementById('git-badge');
  if (!gitState || !gitState.is_git_repo) {
    btn.classList.remove('has-changes');
    badge.classList.remove('show');
    return;
  }
  const n = (gitState.changes || []).length;
  const ahead = gitState.ahead || 0;
  const behind = gitState.behind || 0;
  if (n > 0) {
    btn.classList.add('has-changes');
  } else {
    btn.classList.remove('has-changes');
  }
  // badge 优先显示 behind（需要拉取），其次 ahead
  if (behind > 0) {
    badge.textContent = '↓' + behind;
    badge.classList.add('show');
    badge.style.background = '#b45309';
  } else if (ahead > 0) {
    badge.textContent = '↑' + ahead;
    badge.classList.add('show');
    badge.style.background = 'var(--success)';
  } else {
    badge.classList.remove('show');
  }
}

function renderGitDrawer() {
  const body = document.getElementById('git-drawer-body');
  const dirLabel = document.getElementById('git-dir-label');
  if (gitState && gitState.dir) dirLabel.textContent = gitState.dir;

  if (!gitState || !gitState.is_git_repo) {
    document.getElementById('git-summary').style.display = 'none';
    document.getElementById('git-changes-container').innerHTML =
      '<div class="git-empty">' +
        '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg>' +
        '<p>The skills directory is not a git repository. Initialize it manually with <code style="font-family:var(--mono)">git init</code> to enable sync.</p>' +
      '</div>';
    document.getElementById('btn-pull').disabled = true;
    document.getElementById('btn-push').disabled = true;
    return;
  }

  document.getElementById('git-summary').style.display = '';
  document.getElementById('git-branch').textContent = gitState.branch || '(detached)';

  const upEl = document.getElementById('git-upstream');
  if (gitState.upstream) {
    upEl.textContent = gitState.upstream + (gitState.remote ? '  ·  ' + gitState.remote : '');
    upEl.classList.remove('muted');
  } else {
    upEl.textContent = 'no upstream configured';
    upEl.classList.add('muted');
  }

  // sync pills
  const sp = document.getElementById('git-sync-pills');
  sp.innerHTML = '';
  const ahead = gitState.ahead || 0;
  const behind = gitState.behind || 0;
  if (ahead === 0 && behind === 0) {
    const pill = document.createElement('span');
    pill.className = 'sync-pill';
    pill.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"/></svg> up to date';
    sp.appendChild(pill);
  } else {
    if (ahead > 0) {
      const pill = document.createElement('span');
      pill.className = 'sync-pill ahead';
      pill.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="19" x2="12" y2="5"/><polyline points="5 12 12 5 19 12"/></svg> ' + ahead + ' ahead';
      sp.appendChild(pill);
    }
    if (behind > 0) {
      const pill = document.createElement('span');
      pill.className = 'sync-pill behind';
      pill.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"/><polyline points="19 12 12 19 5 12"/></svg> ' + behind + ' behind';
      sp.appendChild(pill);
    }
  }

  const lcRow = document.getElementById('git-lastcommit-row');
  const lcEl = document.getElementById('git-lastcommit');
  if (gitState.last_commit) {
    lcRow.style.display = '';
    const c = gitState.last_commit;
    lcEl.innerHTML = '<span style="color:var(--text-tertiary)">' + esc(c.short) + '</span>  ' +
      esc(c.subject) +
      '<div style="font-size:11px;color:var(--text-tertiary);margin-top:2px">' + esc(c.author) + ' · ' + esc(c.date) + '</div>';
  } else {
    lcRow.style.display = 'none';
  }

  // changes list
  const changes = gitState.changes || [];
  document.getElementById('git-changes-count').textContent = changes.length + ' file' + (changes.length !== 1 ? 's' : '');
  const cc = document.getElementById('git-changes-container');
  if (changes.length === 0) {
    cc.innerHTML =
      '<div class="git-empty">' +
        '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/><polyline points="22 4 12 14.01 9 11.01"/></svg>' +
        '<p>Working tree is clean. No local changes to commit.</p>' +
      '</div>';
  } else {
    let html = '<ul class="change-list">';
    changes.forEach((c, i) => {
      const key = statusKey(c);
      const cls = (activeDiffPath === c.path) ? ' active' : '';
      const orig = c.orig_path ? '<span class="change-orig">← ' + esc(c.orig_path) + '</span>' : '';
      html += '<li class="change-item' + cls + '" onclick="showDiff(' + i + ')" title="' + esc(c.status) + '">' +
        '<span class="change-status" data-s="' + key + '">' + key + '</span>' +
        '<span class="change-path" title="' + esc(c.path) + '">' + esc(c.path) + '</span>' +
        orig +
      '</li>';
    });
    html += '</ul>';
    cc.innerHTML = html;
  }

  document.getElementById('btn-pull').disabled = gitBusy;
  document.getElementById('btn-push').disabled = gitBusy;
}

function statusKey(c) {
  // 选择更有信息量的那个字符；Untracked 用 "?"
  if (c.x === '?' && c.y === '?') return '?';
  // 优先 worktree（未 stage 的改动）；其次 staged
  const y = (c.y || '').trim();
  const x = (c.x || '').trim();
  return (y || x || '·').charAt(0).toUpperCase();
}

async function showDiff(idx) {
  if (!gitState || !gitState.changes || !gitState.changes[idx]) return;
  const c = gitState.changes[idx];
  activeDiffPath = c.path;
  renderGitDrawer(); // 高亮当前项

  const panel = document.getElementById('diff-panel');
  const body = document.getElementById('diff-body');
  const fileEl = document.getElementById('diff-file');
  panel.style.display = '';
  fileEl.textContent = c.path;
  fileEl.title = c.path;
  body.innerHTML = '<div class="diff-empty">Loading diff…</div>';

  try {
    const res = await fetch('/api/git/diff?path=' + encodeURIComponent(c.path));
    if (!res.ok) throw new Error(await res.text());
    const data = await res.json();
    let combined = '';
    if (data.raw) combined = data.raw;
    else {
      if (data.staged) combined += '# ── staged ─────────────────────────────\n' + data.staged + '\n';
      if (data.worktree) combined += '# ── worktree ───────────────────────────\n' + data.worktree;
    }
    if (!combined.trim()) {
      body.innerHTML = '<div class="diff-empty">No textual diff available (binary file or no content change).</div>';
      return;
    }
    body.innerHTML = '<pre>' + renderDiffLines(combined) + '</pre>';
  } catch(e) {
    body.innerHTML = '<div class="diff-empty" style="color:var(--danger)">Failed: ' + esc(e.message) + '</div>';
  }
}

function renderDiffLines(raw) {
  // 把 diff 文本按行渲染，行首字符决定颜色；做 HTML 转义
  const lines = raw.split('\n');
  const out = [];
  for (const ln of lines) {
    let cls = 'ln';
    if (ln.startsWith('+++') || ln.startsWith('---') || ln.startsWith('diff --git') || ln.startsWith('index ') || ln.startsWith('new file') || ln.startsWith('deleted file') || ln.startsWith('similarity ') || ln.startsWith('rename ')) {
      cls += ' meta';
    } else if (ln.startsWith('@@')) {
      cls += ' hunk';
    } else if (ln.startsWith('+')) {
      cls += ' add';
    } else if (ln.startsWith('-')) {
      cls += ' del';
    } else if (ln.startsWith('#')) {
      cls += ' meta';
    }
    // empty line still rendered as a blank "ln" for spacing
    out.push('<span class="' + cls + '">' + esc(ln || ' ') + '</span>');
  }
  return out.join('');
}

function closeDiff() {
  activeDiffPath = null;
  const panel = document.getElementById('diff-panel');
  if (panel) panel.style.display = 'none';
  // 刷新左边列表的 active 高亮
  if (gitState) renderGitDrawer();
}

async function gitPull() {
  if (gitBusy) return;
  await runGitOp('/api/git/pull', null, 'btn-pull', 'Pulling…', 'Pulled');
}

async function gitPush() {
  if (gitBusy) return;
  const msg = document.getElementById('git-msg').value.trim() || 'update skills';
  await runGitOp('/api/git/push', {message: msg}, 'btn-push', 'Pushing…', 'Pushed');
}

async function runGitOp(url, body, btnId, busyLabel, okLabel) {
  gitBusy = true;
  const btn = document.getElementById(btnId);
  const label = btn.querySelector('span');
  const oldLabel = label.textContent;
  const icon = btn.querySelector('svg');
  if (icon) icon.style.display = 'none';
  let sp = btn.querySelector('.spinner');
  if (!sp) {
    sp = document.createElement('span');
    sp.className = 'spinner';
    btn.insertBefore(sp, label);
  }
  label.textContent = busyLabel;
  document.getElementById('btn-pull').disabled = true;
  document.getElementById('btn-push').disabled = true;

  try {
    const opts = {method: 'POST', headers: {'Content-Type': 'application/json'}};
    if (body) opts.body = JSON.stringify(body);
    const res = await fetch(url, opts);
    const data = await res.json();
    renderGitLog(data, okLabel);
    if (data.ok) {
      showToast(okLabel + ' successfully', 'success');
      // 推 / 拉之后刷新一切：scanner 视图也可能因为 skills 内容变化需要重扫
      await loadSkills();
    } else {
      showToast(okLabel.replace('ed','') + ' failed — check log', 'error');
    }
  } catch(e) {
    showToast('Failed: ' + e.message, 'error');
  } finally {
    gitBusy = false;
    if (sp) sp.remove();
    if (icon) icon.style.display = '';
    label.textContent = oldLabel;
    await fetchGitStatus(true);
  }
}

function renderGitLog(data, label) {
  const container = document.getElementById('git-output-container');
  const cls = data.ok ? 'git-log' : 'git-log error';
  const head = '<div style="font-size:10px;font-weight:600;text-transform:uppercase;letter-spacing:.08em;color:var(--text-tertiary);margin:8px 0 6px">' +
    label + ' output' +
    (data.cmd ? ' · <span style="font-family:var(--mono);text-transform:none;letter-spacing:0">' + esc(data.cmd) + '</span>' : '') +
    '</div>';
  let out = (data.stdout || '').trim();
  let err = (data.stderr || '').trim();
  let body = '';
  if (out) body += out;
  if (err) { if (body) body += '\n'; body += err; }
  if (!body) body = '(no output)';
  container.innerHTML = head + '<div class="' + cls + '">' + esc(body) + '</div>';
}

/* ───────── Commands drawer ───────── */

// Command catalog. Each item:
//   parts: array of tokens; { t: 'bin'|'sub'|'arg'|'opt'|'flag'|'text', v: '...' }
//   desc:  HTML allowed (esc'd content composed manually; we only inject safe markup we control)
//   tag:   optional small uppercase label rendered before the desc
const CMD_GROUPS = {
  launcher: [
    {
      parts: [{t:'bin', v:'skill-hub'}],
      desc: 'Start the background Web UI on port 9090 (or open the browser if it is already running).',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'flag', v:'--status'}],
      desc: 'Show whether the background server is running, its PID and the port.',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'flag', v:'--stop'}],
      desc: 'Stop the background server process.',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'flag', v:'--log'}],
      desc: 'Tail the server log at <code>/tmp/skill-hub.log</code>.',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'flag', v:'--rebuild'}],
      desc: 'Recompile the Go binary into <code>bin/skill-hub-bin</code>.',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'flag', v:'--help'}],
      desc: 'Print launcher help and exit.',
    },
  ],
  skills: [
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'sub', v:'list'}],
      desc: 'List every skill in <code>skills_dir</code>, sorted by last-modified time.',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'sub', v:'add'}, {t:'arg', v:'<skill>'}, {t:'opt', v:'[project-dir]'}],
      desc: 'Create a symlink <code>project-dir/&lt;skill&gt;</code> pointing back into <code>skills_dir</code>. Defaults to the current directory when <code>project-dir</code> is omitted.',
    },
  ],
  git: [
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'sub', v:'pull'}],
      desc: 'Run <code>git pull</code> inside <code>skills_dir</code>.',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'sub', v:'push'}, {t:'opt', v:'[message...]'}],
      desc: 'Stage everything, commit with the given message (or <code>"update skills"</code> by default) and push. No-op when the worktree is clean.',
    },
  ],
  config: [
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'sub', v:'config'}],
      tag: 'show',
      desc: 'Print the active <code>skills_dir</code> / <code>search_root</code> / <code>global_dirs</code> and the config file location.',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'sub', v:'config'}, {t:'sub', v:'init'}],
      desc: 'Clear <code>skills_dir</code> / <code>search_root</code> and re-resolve them (interactive in a TTY, falls back to safe defaults otherwise). <code>global_dirs</code> is preserved.',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'sub', v:'config'}, {t:'sub', v:'set'}, {t:'arg', v:'<key>'}, {t:'arg', v:'<value>'}],
      desc: 'Update one key. Allowed keys: <code>skills_dir</code>, <code>search_root</code>, <code>global_dirs</code> (comma- or semicolon-separated for the last one).',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'sub', v:'config'}, {t:'sub', v:'init'}, {t:'flag', v:'--all'}],
      desc: 'Reset every path (including <code>global_dirs</code>) and re-resolve. Without <code>--all</code>, only <code>skills_dir</code> and <code>search_root</code> are cleared.',
    },
  ],
  completion: [
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'sub', v:'completion'}, {t:'arg', v:'<bash|zsh>'}],
      desc: 'Print a completion script for the given shell to stdout. Pipe it into your shell config, e.g. <code>skill-hub completion zsh &gt;&gt; ~/.zshrc</code>.',
    },
  ],
  flags: [
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'flag', v:'-skills'}, {t:'arg', v:'<dir>'}],
      desc: 'Override <code>skills_dir</code> for this invocation only. Also reads <code>$SKILL_HUB_SKILLS</code>.',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'flag', v:'-search'}, {t:'arg', v:'<dir>'}],
      desc: 'Override <code>search_root</code>. Also reads <code>$SKILL_HUB_SEARCH</code>.',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'flag', v:'-global'}, {t:'arg', v:'<dir1,dir2>'}],
      desc: 'Comma-separated list of extra directories scanned for global symlinks. Also reads <code>$SKILL_HUB_GLOBAL</code>.',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'flag', v:'-config'}, {t:'arg', v:'<file>'}],
      desc: 'Use a different config file (default <code>~/.config/skill-hub/config.toml</code>).',
    },
    {
      parts: [{t:'bin', v:'skill-hub'}, {t:'flag', v:'-port'}, {t:'arg', v:'<n>'}],
      desc: 'HTTP port for the Web UI (default <code>9090</code>).',
    },
  ],
};

function renderCommandPart(p) {
  switch (p.t) {
    case 'bin':  return '<span class="cmd-bin">'  + esc(p.v) + '</span>';
    case 'sub':  return '<span class="cmd-sub">'  + esc(p.v) + '</span>';
    case 'arg':  return '<span class="cmd-arg">'  + esc(p.v) + '</span>';
    case 'opt':  return '<span class="cmd-opt">'  + esc(p.v) + '</span>';
    case 'flag': return '<span class="cmd-flag">' + esc(p.v) + '</span>';
    default:     return esc(p.v);
  }
}

function plainCommand(parts) {
  return parts.map(p => p.v).join(' ');
}

function renderCommandGroup(id, items) {
  const ul = document.getElementById(id);
  if (!ul) return;
  ul.innerHTML = items.map(item => {
    const line = item.parts.map(renderCommandPart).join(' ');
    const plain = plainCommand(item.parts);
    const tag = item.tag ? '<span class="tag">' + esc(item.tag) + '</span>' : '';
    return '<li class="cmd-item">' +
      '<div class="cmd-line"><span class="cmd-prompt">$</span>' + line + '</div>' +
      '<button type="button" class="cmd-copy" title="Copy" aria-label="Copy command" onclick="copyCommand(event, ' + JSON.stringify(plain) + ')">' +
        '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="13" height="13" rx="2" ry="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>' +
      '</button>' +
      '<div class="cmd-desc">' + tag + item.desc + '</div>' +
    '</li>';
  }).join('');
}

function renderAllCommands() {
  renderCommandGroup('cmd-list-launcher',  CMD_GROUPS.launcher);
  renderCommandGroup('cmd-list-skills',    CMD_GROUPS.skills);
  renderCommandGroup('cmd-list-git',       CMD_GROUPS.git);
  renderCommandGroup('cmd-list-config',    CMD_GROUPS.config);
  renderCommandGroup('cmd-list-completion',CMD_GROUPS.completion);
  renderCommandGroup('cmd-list-flags',     CMD_GROUPS.flags);
}

let commandsRendered = false;
function openCommands() {
  if (!commandsRendered) {
    renderAllCommands();
    commandsRendered = true;
  }
  document.getElementById('drawer-commands').classList.add('open');
  document.getElementById('drawer-overlay').classList.add('open');
  document.body.style.overflow = 'hidden';
  document.addEventListener('keydown', escToClose);
}

function closeCommands() {
  const dc = document.getElementById('drawer-commands');
  if (!dc || !dc.classList.contains('open')) return;
  dc.classList.remove('open');
  // 仅当其它 drawer 都关了才隐藏 overlay
  const ds = document.getElementById('drawer');
  const dg = document.getElementById('drawer-git');
  if (!ds.classList.contains('open') && !dg.classList.contains('open')) {
    document.getElementById('drawer-overlay').classList.remove('open');
    document.body.style.overflow = '';
    document.removeEventListener('keydown', escToClose);
  }
}

async function copyCommand(event, text) {
  event.stopPropagation();
  const btn = event.currentTarget;
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text);
    } else {
      // fallback: hidden textarea + execCommand
      const ta = document.createElement('textarea');
      ta.value = text;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      document.body.appendChild(ta);
      ta.select();
      document.execCommand('copy');
      document.body.removeChild(ta);
    }
    // visual feedback: swap icon to a checkmark briefly
    const oldHTML = btn.innerHTML;
    btn.classList.add('copied');
    btn.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"/></svg>';
    setTimeout(() => {
      btn.classList.remove('copied');
      btn.innerHTML = oldHTML;
    }, 1200);
    showToast('Copied: ' + text, 'success');
  } catch(e) {
    showToast('Copy failed: ' + e.message, 'error');
  }
}
</script>
</body>
</html>`
