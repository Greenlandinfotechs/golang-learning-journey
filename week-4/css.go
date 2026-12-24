package main

const embeddedCSS = `
* {
  box-sizing: border-box;
}

body {
  margin: 0;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  background: #f4f6fb;
  color: #1f2937;
}

html, body {
  min-height: 100%;
}

header {
  background: linear-gradient(135deg, #4f46e5 0%, #0f172a 100%);
  color: white;
  padding: 1.25rem 1.5rem;
}

header h1 {
  margin: 0;
  font-size: 1.75rem;
}

header .subtitle {
  margin-top: 0.35rem;
  opacity: 0.85;
  font-size: 0.95rem;
}

.container {
  width: min(100%, 980px);
  margin: 0 auto;
  padding: 1.5rem;
}

main {
  display: grid;
  gap: 1.25rem;
}

.card {
  background: white;
  border-radius: 1rem;
  padding: 1.25rem;
  box-shadow: 0 8px 30px rgba(15, 23, 42, 0.08);
  margin-bottom: 1.5rem;
}

.task-form {
  padding: 1.5rem;
}

.form-row {
  display: grid;
  gap: 0.9rem;
}

.form-row input[type="text"],
.form-row textarea,
.form-row select {
  width: 100%;
  padding: 0.85rem 1rem;
  border: 1px solid #cbd5e1;
  border-radius: 0.9rem;
  font-size: 0.95rem;
  background: #f8fafc;
}

.form-row input[type="text"]:focus,
.form-row textarea:focus,
.form-row select:focus {
  outline: none;
  border-color: #6366f1;
  background: white;
}

textarea {
  min-height: 100px;
  resize: vertical;
}

.status-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 0.85rem;
  align-items: center;
  justify-content: space-between;
}

.status-bar strong {
  display: block;
  margin-bottom: 0.5rem;
}

.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 0.65rem;
  margin-bottom: 1rem;
}

.filter-tab {
  display: inline-flex;
  align-items: center;
  padding: 0.65rem 1rem;
  border-radius: 999px;
  background: #e2e8f0;
  color: #334155;
  text-decoration: none;
  font-size: 0.95rem;
}

.filter-tab.active {
  background: #4338ca;
  color: white;
}

.task-list {
  display: grid;
  gap: 1rem;
}

.task-item {
  display: flex;
  flex-direction: column;
  gap: 0.9rem;
  padding: 1.1rem 1.2rem;
  background: white;
  border-radius: 1rem;
  border-left: 4px solid transparent;
  box-shadow: 0 3px 15px rgba(15, 23, 42, 0.08);
}

.task-item.pending {
  border-color: #4f46e5;
}

.task-item.done {
  opacity: 0.75;
  border-color: #10b981;
}

.task-item.priority-high { border-color: #ef4444; }
.task-item.priority-medium { border-color: #f59e0b; }
.task-item.priority-low { border-color: #22c55e; }

.task-title {
  font-size: 1.05rem;
  font-weight: 700;
  margin: 0;
}

.task-title a {
  color: #0f172a;
  text-decoration: none;
}

.task-desc {
  color: #475569;
  line-height: 1.5;
}

.task-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 0.65rem;
  color: #64748b;
  font-size: 0.85rem;
}

.badge {
  display: inline-flex;
  align-items: center;
  padding: 0.35rem 0.75rem;
  border-radius: 999px;
  font-size: 0.75rem;
  font-weight: 700;
}

.badge-done { background: #dcfce7; color: #166534; }
.badge-pending { background: #e0e7ff; color: #3730a3; }
.badge-high { background: #fee2e2; color: #9f1239; }
.badge-medium { background: #fef3c7; color: #92400e; }
.badge-low { background: #dcfce7; color: #14532d; }

.task-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.65rem;
}

.flash {
  border-radius: 1rem;
  padding: 1rem 1.2rem;
  margin-bottom: 1rem;
  font-weight: 600;
}

.flash-success {
  background: #d1fae5;
  color: #065f46;
}

.flash-error {
  background: #fee2e2;
  color: #991b1b;
}

.btn {
  border: none;
  border-radius: 0.8rem;
  padding: 0.75rem 1rem;
  font-weight: 700;
  cursor: pointer;
  transition: transform 0.15s ease, opacity 0.15s ease;
}

.btn:hover {
  opacity: 0.95;
  transform: translateY(-1px);
}

.btn-primary { background: #4f46e5; color: white; }
.btn-success { background: #14b8a6; color: white; }
.btn-danger { background: #ef4444; color: white; }

.inline-form { margin: 0; }

.empty-state {
  text-align: center;
  padding: 2rem 1rem;
  background: white;
  border-radius: 1rem;
  color: #64748b;
}

.task-detail {
  background: white;
  border-radius: 1rem;
  padding: 1.75rem;
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.08);
}

.task-detail h2 {
  margin-top: 0;
}

.task-detail p,
.task-detail section p {
  line-height: 1.7;
}

a { color: #4338ca; }

footer {
  margin-top: 2rem;
  text-align: center;
  color: #94a3b8;
  font-size: 0.9rem;
}

@media (min-width: 640px) {
  .task-item { flex-direction: row; align-items: center; justify-content: space-between; }
  .task-body { width: 100%; }
}
`
