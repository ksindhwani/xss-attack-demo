package main

const dashboardHTML = `<!doctype html>
<html>
<head>
<meta charset="utf-8">
<title>Attacker Server &mdash; Loot Dashboard</title>
<style>
  body { font-family: -apple-system, Segoe UI, sans-serif; background: #0c1324; color: #f6f4ec; margin: 0; padding: 40px; }
  h1 { margin-top: 0; }
  .sub { color: #9fb0c3; margin-bottom: 32px; }
  table { width: 100%; border-collapse: collapse; }
  th, td { text-align: left; padding: 10px 14px; border-bottom: 1px solid #28385c; font-size: 14px; vertical-align: top; }
  th { color: #8cb4ff; text-transform: uppercase; font-size: 12px; letter-spacing: 0.05em; }
  code { background: #1f2c48; color: #cfe0ff; padding: 2px 6px; border-radius: 6px; }
  .empty { color: #9fb0c3; padding: 40px 0; text-align: center; }
  .badge { background: #1f2c48; color: #8cb4ff; padding: 4px 10px; border-radius: 100px; font-size: 12px; }
</style>
</head>
<body>
  <h1>&#128737; Attacker Server</h1>
  <p class="sub">Not part of the hotel review site. This is where stolen data lands. Auto-refreshes every 3s.</p>
  <div id="root"><p class="empty">No loot captured yet.</p></div>

<script>
async function refresh() {
  try {
    const res = await fetch('/loot');
    const items = await res.json();
    render(items);
  } catch (e) {
    console.error(e);
  }
}

function render(items) {
  const root = document.getElementById('root');
  if (!items || items.length === 0) {
    root.innerHTML = '<p class="empty">No loot captured yet.</p>';
    return;
  }
  const rows = items.slice().reverse().map(item => {
    const data = Object.entries(item.data || {}).map(
      ([k, v]) => '<div><code>' + escapeHtml(k) + '</code> = ' + escapeHtml(String(v)) + '</div>'
    ).join('');
    return '<tr>' +
      '<td>' + new Date(item.timestamp).toLocaleTimeString() + '</td>' +
      '<td><span class="badge">' + escapeHtml(item.attack || 'unknown') + '</span></td>' +
      '<td>' + data + '</td>' +
      '<td>' + escapeHtml(item.remoteIp || '') + '</td>' +
      '</tr>';
  }).join('');
  root.innerHTML = '<table><thead><tr><th>Time</th><th>Attack</th><th>Captured data</th><th>From</th></tr></thead><tbody>' + rows + '</tbody></table>';
}

// This dashboard IS allowed to escape -- it's showing the audience the raw
// captured payloads as text, not executing them.
function escapeHtml(s) {
  const div = document.createElement('div');
  div.textContent = s;
  return div.innerHTML;
}

refresh();
setInterval(refresh, 3000);
</script>
</body>
</html>
`
