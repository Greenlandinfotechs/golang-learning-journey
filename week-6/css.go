package main

// embeddedCSS is the full application stylesheet served at /static/style.css.
// Embedding as a Go string constant keeps the project self-contained.
const embeddedCSS = `
/* ─── Reset ──────────────────────────────────────────────────────── */
*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
body {
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
  background: #f0f2f5; color: #1a1a2e; min-height: 100vh;
}
a { color: #4361ee; text-decoration: none; }
a:hover { text-decoration: underline; }

/* ─── Layout ─────────────────────────────────────────────────────── */
.container { max-width: 880px; margin: 0 auto; padding: 2rem 1.5rem; }

/* ─── Header ─────────────────────────────────────────────────────── */
header {
  background: linear-gradient(135deg, #4361ee 0%, #3a0ca3 100%);
  color: white; padding: 1.4rem 0; margin-bottom: 2rem;
  box-shadow: 0 2px 8px rgba(0,0,0,.15);
}
header .container { display:flex; align-items:center; justify-content:space-between; }
header h1 { font-size: 1.5rem; font-weight: 700; }
.stats { display:flex; gap:1rem; font-size:.85rem; opacity:.9; }
.stats span { background:rgba(255,255,255,.15); padding:.3rem .8rem; border-radius:20px; }
.db-badge {
  background: rgba(255,255,255,.2); padding:.2rem .7rem;
  border-radius: 20px; font-size:.75rem; font-weight:600; letter-spacing:.5px;
}

/* ─── Cards ──────────────────────────────────────────────────────── */
.card {
  background:white; border-radius:12px; padding:1.4rem;
  box-shadow:0 1px 4px rgba(0,0,0,.08); margin-bottom:1.4rem;
}
.card h2 { font-size:.9rem; font-weight:600; margin-bottom:1rem; color:#555; text-transform:uppercase; letter-spacing:.5px; }

/* ─── Form ───────────────────────────────────────────────────────── */
.form-row { display:flex; gap:.75rem; flex-wrap:wrap; }
.form-row input, .form-row select {
  padding:.6rem .9rem; border:1.5px solid #dde2f0; border-radius:8px;
  font-size:.95rem; background:#f8f9fd; outline:none; transition:border-color .2s;
}
.form-row input:focus, .form-row select:focus { border-color:#4361ee; background:white; }
.input-title { flex:2; min-width:180px; }
.input-desc  { flex:3; min-width:200px; }
.form-row select { flex:1; min-width:120px; }

/* ─── Buttons ────────────────────────────────────────────────────── */
.btn {
  display:inline-flex; align-items:center; gap:.3rem;
  padding:.55rem 1.1rem; border:none; border-radius:8px;
  font-size:.88rem; font-weight:600; cursor:pointer;
  transition:opacity .15s, transform .1s; text-decoration:none;
}
.btn:hover { opacity:.88; transform:translateY(-1px); text-decoration:none; }
.btn-primary   { background:#4361ee; color:white; }
.btn-success   { background:#06d6a0; color:white; }
.btn-danger    { background:#ef476f; color:white; }
.btn-secondary { background:#e9ecf5; color:#444; }
.btn-export    { background:#f77f00; color:white; }
.btn-edit      { background:#7b5ea7; color:white; }
.btn-sm { padding:.35rem .75rem; font-size:.8rem; }

/* ─── Filter Tabs ────────────────────────────────────────────────── */
.filters { display:flex; gap:.5rem; margin-bottom:1.2rem; align-items:center; flex-wrap:wrap; }
.filter-tab {
  padding:.4rem .9rem; border-radius:20px; background:#e9ecf5; color:#555;
  font-size:.85rem; font-weight:500; border:none; cursor:pointer; text-decoration:none;
  transition:background .15s;
}
.filter-tab:hover { background:#d0d5f0; text-decoration:none; }
.filter-tab.active { background:#4361ee; color:white; }
.spacer { flex:1; }

/* ─── Task List ──────────────────────────────────────────────────── */
.task-list { display:flex; flex-direction:column; gap:.75rem; }
.task-item {
  background:white; border-radius:10px; padding:1rem 1.2rem;
  display:flex; align-items:flex-start; gap:1rem;
  box-shadow:0 1px 3px rgba(0,0,0,.06); border-left:4px solid #4361ee;
  transition:box-shadow .15s;
}
.task-item:hover { box-shadow:0 3px 10px rgba(0,0,0,.1); }
.task-item.done  { opacity:.65; border-left-color:#adb5bd; background:#f8f9fa; }
.task-item.priority-High   { border-left-color:#ef476f; background:linear-gradient(135deg,#fff0f3 0%,#fff5f7 100%); }
.task-item.priority-Medium { border-left-color:#f77f00; background:linear-gradient(135deg,#fff8ed 0%,#fffbf4 100%); }
.task-item.priority-Low    { border-left-color:#06d6a0; background:linear-gradient(135deg,#f0fdf8 0%,#f5fffc 100%); }
.task-item.priority-High:hover   { box-shadow:0 4px 14px rgba(239,71,111,.18); }
.task-item.priority-Medium:hover { box-shadow:0 4px 14px rgba(247,127,0,.18); }
.task-item.priority-Low:hover    { box-shadow:0 4px 14px rgba(6,214,160,.18); }

.task-body { flex:1; min-width:0; }
.task-title {
  font-weight:600; font-size:1rem; margin-bottom:.2rem;
  white-space:nowrap; overflow:hidden; text-overflow:ellipsis;
}
.task-item.done .task-title { text-decoration:line-through; color:#888; }
.task-desc { font-size:.85rem; color:#666; margin-bottom:.4rem; }
.task-meta { font-size:.78rem; color:#999; display:flex; gap:.8rem; flex-wrap:wrap; }

.badge {
  display:inline-block; padding:.15rem .55rem;
  border-radius:20px; font-size:.75rem; font-weight:600;
}
.badge-done    { background:#d4f5ec; color:#047857; }
.badge-pending { background:#e0e7ff; color:#3730a3; }
.badge-High    { background:#fee2e2; color:#991b1b; }
.badge-Medium  { background:#fef3c7; color:#92400e; }
.badge-Low     { background:#d1fae5; color:#065f46; }

.task-actions { display:flex; gap:.5rem; flex-shrink:0; align-items:center; }

/* ─── Empty State ────────────────────────────────────────────────── */
.empty-state { text-align:center; padding:3rem 1rem; color:#999; }
.empty-state .icon { font-size:3rem; margin-bottom:.75rem; }

/* ─── Detail Page ────────────────────────────────────────────────── */
.detail-card { background:white; border-radius:12px; padding:2rem; box-shadow:0 1px 4px rgba(0,0,0,.08); border-left:5px solid #4361ee; }
.detail-card.priority-High   { background:linear-gradient(135deg,#fff0f3 0%,#fff 60%); border-left-color:#ef476f; }
.detail-card.priority-Medium { background:linear-gradient(135deg,#fff8ed 0%,#fff 60%); border-left-color:#f77f00; }
.detail-card.priority-Low    { background:linear-gradient(135deg,#f0fdf8 0%,#fff 60%); border-left-color:#06d6a0; }
.detail-card h2 { font-size:1.5rem; margin-bottom:1rem; }
.detail-field { margin-bottom:.75rem; }
.detail-field label { font-size:.8rem; text-transform:uppercase; letter-spacing:.5px; color:#888; display:block; margin-bottom:.2rem; }
.back-link { display:inline-block; margin-bottom:1.5rem; }

/* ─── Error Banner ───────────────────────────────────────────────── */
.error-banner {
  background:#fee2e2; color:#991b1b;
  border:1px solid #fca5a5; border-radius:8px;
  padding:.75rem 1rem; margin-bottom:1rem; font-size:.9rem;
}

/* ─── Edit Form ──────────────────────────────────────────────────── */
.edit-field { margin-bottom:1.2rem; }
.edit-field label { display:block; font-size:.8rem; text-transform:uppercase; letter-spacing:.5px; color:#888; margin-bottom:.4rem; font-weight:600; }
.edit-input {
  width:100%; padding:.7rem 1rem; border:1.5px solid #dde2f0; border-radius:8px;
  font-size:.95rem; background:#f8f9fd; outline:none; transition:border-color .2s, box-shadow .2s;
  font-family:inherit;
}
.edit-input:focus { border-color:#4361ee; background:white; box-shadow:0 0 0 3px rgba(67,97,238,.1); }
.edit-textarea { min-height:100px; resize:vertical; }
.edit-select { cursor:pointer; }
.edit-actions { display:flex; gap:.75rem; margin-top:1.5rem; flex-wrap:wrap; }

/* ─── Footer ─────────────────────────────────────────────────────── */
footer { text-align:center; padding:2rem 0 1rem; color:#aaa; font-size:.82rem; }

/* ─── Responsive ─────────────────────────────────────────────────── */
@media (max-width:600px) {
  .form-row { flex-direction:column; }
  .task-item { flex-direction:column; }
  header .container { flex-direction:column; gap:.75rem; text-align:center; }
}
`
