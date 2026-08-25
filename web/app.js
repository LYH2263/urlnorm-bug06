async function loadHealth() {
  const h = await fetch("/api/health").then(r => r.json());
  document.getElementById("health").textContent =
    "node=" + h.NodeID + " ok=" + h.OK;
}

function row(label, a, b) {
  const same = String(a) === String(b);
  const tr = document.createElement("tr");
  tr.className = same ? "match" : "diff";
  tr.innerHTML =
    "<td>" + label + "</td>" +
    "<td>" + (a ?? "") + "</td>" +
    "<td>" + (b ?? "") + "</td>" +
    "<td>" + (same ? "✓" : "✗") + "</td>";
  return tr;
}

function fillTable(left, right, same) {
  const tbody = document.querySelector("#cmpTable tbody");
  tbody.innerHTML = "";
  tbody.appendChild(row("canonical", left.Canonical, right.Canonical));
  tbody.appendChild(row("scheme", left.Scheme, right.Scheme));
  tbody.appendChild(row("host", left.Host, right.Host));
  tbody.appendChild(row("path", left.Path, right.Path));
  tbody.appendChild(row("query", left.Query, right.Query));
  tbody.appendChild(row("fragment", left.Fragment, right.Fragment));
  document.getElementById("meta").textContent =
    JSON.stringify({ same_resource: same }, null, 2);
}

async function compare() {
  const left = document.getElementById("urlA").value.trim();
  const right = document.getElementById("urlB").value.trim();
  if (!left || !right) return;
  const res = await fetch("/api/compare", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ left, right })
  }).then(r => r.json());
  fillTable(res.left, res.right, res.same_resource);
}

async function normalizeOne() {
  const raw = document.getElementById("urlA").value.trim();
  if (!raw) return;
  const out = await fetch("/api/normalize", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ raw })
  }).then(r => r.json());
  fillTable(out, { Canonical: "", Scheme: "", Host: "", Path: "", Query: "", Fragment: "" }, false);
}

document.getElementById("compare").onclick = compare;
document.getElementById("normalizeA").onclick = normalizeOne;
loadHealth();
