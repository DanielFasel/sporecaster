// ── bootstrap ─────────────────────────────────────────────────────────────────

async function render() {
  const [spore, verifyResults] = await Promise.all([
    fetch('/api/spore').then(r => r.json()),
    fetch('/api/verify').then(r => r.json()).catch(() => []),
  ]);

  document.title = spore.app;
  document.getElementById('app-name').textContent = spore.app;
  const langBadge = document.getElementById('app-lang');
  langBadge.textContent = spore.language;
  langBadge.className = 'badge lang-badge';
  document.getElementById('app-desc').textContent = spore.description?.trim() || '';

  populateFlows(spore);
  showAppDetail(spore, verifyResults);

  const { nodes, edges } = buildElements(spore);
  const positions = computePositions(spore);

  const cy = cytoscape({
    container: document.getElementById('cy'),
    elements: [...nodes, ...edges],
    style: buildStyle(),
    layout: {
      name: 'preset',
      positions: node => positions[node.id()] ?? { x: 0, y: 0 },
      animate: false,
      fit: true,
      padding: 60,
    },
    wheelSensitivity: 0.2,
  });

  // HTML labels — file list inside each package node
  cy.nodeHtmlLabel([{
    query: 'node[nodeType="package"]',
    halign: 'center', valign: 'center',
    halignBox: 'center', valignBox: 'center',
    tpl(data) {
      const files = data.files || [];
      const shown = files.slice(0, MAX_FILES);
      const kindClass = data.kind ? `kind-${data.kind}` : '';
      const step = data.flowStep
        ? `<span class="pkg-step-num">${data.flowStep}</span>` : '';
      const statusClass = data.status || '';
      const h = pkgNodeHeight(files);
      const inds = [];
      if (data.startsGoroutines) inds.push(`<span class="pkg-ind pkg-ind-gr">⬡</span>`);
      if (data.usesChannels)     inds.push(`<span class="pkg-ind pkg-ind-ch">◈</span>`);
      const exportCount = (data.exports || []).length;
      if (exportCount > 0) inds.push(`<span class="pkg-ind pkg-ind-exp">↑${exportCount}</span>`);
      const indHtml = inds.length ? `<div class="pkg-indicators">${inds.join('')}</div>` : '';
      let html = `<div class="pkg-label ${statusClass}" style="width:${PKG_W}px;height:${h}px">
        <div class="pkg-header">
          <div class="pkg-name ${kindClass}">${step}${escHtml(data.label)}</div>
          ${indHtml}
        </div>`;
      if (shown.length) {
        html += `<div class="pkg-files">`;
        for (const f of shown) html += `<div class="pkg-file">${escHtml(f.name)}</div>`;
        if (files.length > MAX_FILES)
          html += `<div class="pkg-file-more">+${files.length - MAX_FILES} more</div>`;
        html += `</div>`;
      }
      html += `</div>`;
      return html;
    },
  }]);

  // Apply verification status to nodes
  applyVerifyStatus(cy, spore, verifyResults);

  // Mark the packages that may end the process
  for (const id of terminatesAtIds(spore)) cy.getElementById(id).addClass('terminates-at');

  // Functional imports visible by default; shared imports hidden
  cy.edges('[edgeType="imports"][shared = 0]').style('display', 'element');
  cy.edges('[edgeType="imports"][shared = 1]').style('display', 'none');

  document.getElementById('toggle-shared-imports').addEventListener('change', e => {
    cy.edges('[edgeType="imports"][shared = 0]').style('display', e.target.checked ? 'none' : 'element');
    cy.edges('[edgeType="imports"][shared = 1]').style('display', e.target.checked ? 'element' : 'none');
  });

  // ── events ───────────────────────────────────────────────────────────────

  const tooltip = document.getElementById('tooltip');
  const cyContainer = cy.container();

  cy.on('mouseover', 'node', e => {
    const d = e.target.data();
    if (d.nodeType === 'app' || !d.description) return;
    const rp = e.renderedPosition;
    const rect = cyContainer.getBoundingClientRect();
    tooltip.textContent = firstTwoSentences(d.description);
    tooltip.style.left = (rect.left + rp.x + 14) + 'px';
    tooltip.style.top  = (rect.top  + rp.y - 36) + 'px';
    tooltip.style.display = 'block';
  });
  cy.on('mouseout', 'node', () => { tooltip.style.display = 'none'; });
  cy.on('pan zoom', () => { tooltip.style.display = 'none'; });

  cy.on('tap', 'node', e => {
    const d = e.target.data();
    tooltip.style.display = 'none';
    showNodeDetail(d, verifyResults, spore);
  });
  cy.on('tap', e => {
    if (e.target === cy) {
      clearFlowHighlight(cy);
      document.getElementById('flow-select').value = '';
      showAppDetail(spore, verifyResults);
    }
  });

  // Flow selector
  document.getElementById('flow-select').addEventListener('change', e => {
    const name = e.target.value;
    if (!name) { clearFlowHighlight(cy); showAppDetail(spore, verifyResults); return; }
    const flow = (spore.flows || []).find(f => f.name === name);
    if (flow) { applyFlowHighlight(cy, flow, spore); showFlowDetail(flow); }
  });
}

// ── helpers ───────────────────────────────────────────────────────────────────

const PKG_W = 180;
const MAX_FILES = 5;

function pkgNodeHeight(files) {
  const n = Math.min((files || []).length, MAX_FILES);
  if (!n) return 50;
  const hasMore = (files || []).length > MAX_FILES;
  return 52 + n * 18 + (hasMore ? 18 : 0);
}


// entriesOf are the packages a program starts in.
function entriesOf(spore) {
  return (spore.packages || []).filter(p => p.kind === 'entry');
}

// goNameOf is a package's Go package name, by the Go checker's rule: main for
// an entry package, otherwise the last element of its name.
function goNameOf(pkg) {
  return pkg.kind === 'entry' ? 'main' : pkg.name.slice(pkg.name.lastIndexOf('/') + 1);
}

// terminatesAtIds are the package nodes error_handling.terminates_at covers,
// decided as the Go checker decides it: a package by its name or its Go
// name, where the Go name main belongs to entry packages only.
function terminatesAtIds(spore) {
  const t = spore.error_handling?.terminates_at;
  if (!t) return [];
  return (spore.packages || [])
    .filter(p => p.name === t || (goNameOf(p) === t && (p.kind === 'entry') === (goNameOf(p) === 'main')))
    .map(p => 'pkg-' + p.name);
}

// channelTargets are the packages an external channel reaches, as the spore
// declares them: a cli channel's handled_by or, without one, the only entry
// package. Nothing is guessed.
function channelTargets(spore, ch) {
  if (ch.handled_by) return [ch.handled_by];
  const entries = entriesOf(spore);
  const cli = (ch.type || '').toLowerCase() === 'cli';
  return cli && entries.length === 1 ? [entries[0].name] : [];
}

// goroutineId keys a goroutine node by the package that starts it and the
// function it runs: two packages may each start a function of one name.
function goroutineId(gr) {
  return 'gr-' + (gr.started_by || '') + '/' + gr.name;
}

// The blocks the packages are drawn in, left to right: each area in the
// order its first package is declared, with "" — the root's own packages,
// the entry among them — in the middle, above and below what it ties
// together.
function areasOf(spore) {
  const areas = [];
  for (const pkg of spore.packages || []) {
    const a = pkg.area || '';
    if (!areas.includes(a)) areas.push(a);
  }
  if (!areas.includes('')) return areas;
  const named = areas.filter(a => a);
  const half = Math.floor(named.length / 2);
  return [...named.slice(0, half), '', ...named.slice(half)];
}

function escHtml(s) {
  return String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

// ── layout positions ──────────────────────────────────────────────────────────

function computePositions(spore) {
  const COL_W = 215;
  const ROW_H = 195;
  const nameToId = n => 'pkg-' + n;
  const GR_SLOT = 0.9;  // columns a goroutine takes beside its starter
  const AREA_GAP = 0.5; // columns between two areas' boxes
  const knownNames = new Set((spore.packages || []).map(p => p.name));
  const areaOf = {};
  for (const pkg of spore.packages || []) areaOf[pkg.name] = pkg.area || '';

  const importsOf = {};
  for (const pkg of spore.packages || []) importsOf[pkg.name] = pkg.imports || [];

  // Shortest-path BFS from the entries — or, for a library, from the
  // packages nothing imports — gives minimum depth (closest-to-caller rank)
  const imported = new Set(Object.values(importsOf).flat());
  let roots = entriesOf(spore).map(p => p.name);
  if (!roots.length) roots = [...knownNames].filter(n => !imported.has(n));
  const rank = {};
  for (const r of roots) rank[r] = 0;
  const bfsQ = [...roots];
  while (bfsQ.length) {
    const name = bfsQ.shift();
    for (const imp of (importsOf[name] || [])) {
      if (knownNames.has(imp) && rank[imp] === undefined) {
        rank[imp] = rank[name] + 1;
        bfsQ.push(imp);
      }
    }
  }
  for (const pkg of spore.packages || []) {
    if (rank[pkg.name] === undefined) rank[pkg.name] = 1;
  }

  // Parent constraint: sub-packages must sit below their declared parent
  // (e.g. verify/golang below verify, visualizer/server below visualizer)
  const parentOf = {};
  for (const pkg of spore.packages || []) {
    if (pkg.parent && knownNames.has(pkg.parent)) parentOf[pkg.name] = pkg.parent;
  }
  for (let pass = 0; pass < (spore.packages || []).length; pass++) {
    let changed = false;
    for (const pkg of spore.packages || []) {
      if (!parentOf[pkg.name]) continue;
      const minRank = (rank[parentOf[pkg.name]] ?? 0) + 1;
      if ((rank[pkg.name] ?? 0) < minRank) { rank[pkg.name] = minRank; changed = true; }
    }
    if (!changed) break;
  }

  // Shared packages (pure type vocabulary, no behavior) always sink below everything else
  const maxBehavioralRank = Math.max(0, ...Object.entries(rank)
    .filter(([name]) => !(spore.packages || []).find(p => p.name === name && p.kind === 'shared'))
    .map(([, r]) => r));
  for (const pkg of spore.packages || []) {
    if (pkg.kind === 'shared') rank[pkg.name] = maxBehavioralRank + 1;
  }

  // Each area is a column block of its own, so the boxes drawn around the
  // areas never overlap; the root's packages sit in the middle. Inside a block,
  // a package sits on its rank's row, with room to its right for the
  // goroutines it starts.
  const grCount = {};
  for (const gr of spore.goroutines || []) grCount[gr.started_by] = (grCount[gr.started_by] ?? 0) + 1;
  const slot = name => 1 + (grCount[name] ?? 0) * GR_SLOT;
  const blocks = areasOf(spore);
  const blockRows = blocks.map(area => {
    const rows = {};
    for (const [name, r] of Object.entries(rank)) {
      if ((areaOf[name] || '') === area) (rows[r] = rows[r] || []).push(name);
    }
    return rows;
  });
  const blockWidth = blockRows.map(rows => Math.max(1, ...Object.values(rows)
    .map(names => names.reduce((w, n) => w + slot(n), 0))));
  const gap = blocks.some(a => a) ? AREA_GAP : 0;
  const total = blockWidth.reduce((a, b) => a + b, 0) + gap * (blocks.length - 1);
  const positions = {};
  let left = -total / 2;
  blockRows.forEach((rows, b) => {
    for (const [r, names] of Object.entries(rows)) {
      const rowWidth = names.reduce((w, n) => w + slot(n), 0);
      let cursor = left + (blockWidth[b] - rowWidth) / 2;
      for (const name of names) {
        positions[nameToId(name)] = { x: (cursor + 0.5) * COL_W, y: Number(r) * ROW_H };
        cursor += slot(name);
      }
    }
    left += blockWidth[b] + gap;
  });

  // External channels: one row above the entries, outside the compound box
  (spore.external_channels || []).forEach((ch, i, arr) => {
    positions['ech-' + ch.name] = {
      x: (i - (arr.length - 1) / 2) * COL_W,
      y: -ROW_H,
    };
  });

  const maxRank = Math.max(0, ...Object.values(rank));

  // Goroutines: offset to the right of their starter
  const grOffsets = {};
  for (const gr of spore.goroutines || []) {
    const sid = nameToId(gr.started_by);
    const sp = positions[sid] ?? { x: COL_W, y: maxRank * ROW_H };
    const n = (grOffsets[sid] = (grOffsets[sid] ?? 0) + 1);
    positions[goroutineId(gr)] = { x: sp.x + n * COL_W * GR_SLOT, y: sp.y + ROW_H * 0.45 };
  }

  // Internal channels: midpoint between first sender and first receiver
  for (const ch of spore.internal_channels || []) {
    const sp = ch.senders?.[0] ? positions[nameToId(ch.senders[0])] : null;
    const rp = ch.receivers?.[0] ? positions[nameToId(ch.receivers[0])] : null;
    if (sp && rp) {
      positions['ich-' + ch.name] = { x: (sp.x + rp.x) / 2 - COL_W * 0.5, y: (sp.y + rp.y) / 2 };
    } else if (sp) {
      positions['ich-' + ch.name] = { x: sp.x - COL_W * 0.75, y: sp.y + ROW_H * 0.4 };
    } else {
      positions['ich-' + ch.name] = { x: 0, y: (maxRank + 1) * ROW_H };
    }
  }

  return positions;
}

// ── element builder ───────────────────────────────────────────────────────────

function buildElements(spore) {
  const nodes = [];
  const edges = [];
  const knownIds = new Set();

  function addNode(data) {
    nodes.push({ data });
    knownIds.add(data.id);
  }

  function addEdge(source, target, edgeType, label, shared) {
    if (!knownIds.has(source) || !knownIds.has(target)) return;
    const id = `e-${source}-${target}-${edgeType}`;
    if (knownIds.has(id)) return;
    edges.push({ data: { id, source, target, edgeType, label: label || '', shared: shared ? 1 : 0 } });
    knownIds.add(id);
  }

  function resolveId(name) {
    if (!name) return null;
    if ((spore.packages || []).some(p => p.name === name)) return 'pkg-' + name;
    if ((spore.internal_channels || []).some(c => c.name === name)) return 'ich-' + name;
    return null;
  }

  addNode({ id: 'app', label: spore.app, nodeType: 'app' });

  const goroutineStarters = new Set((spore.goroutines || []).map(g => g.started_by));
  const channelParticipants = new Set([
    ...(spore.internal_channels || []).flatMap(c => [...(c.senders || []), ...(c.receivers || [])]),
  ]);

  // An area is a box inside the app's, around the packages its file declares
  const areaParent = {};
  for (const area of areasOf(spore)) {
    if (!area) continue;
    addNode({ id: 'area-' + area, label: area, parent: 'app', nodeType: 'area', area });
  }
  for (const pkg of spore.packages || []) areaParent[pkg.name] = pkg.area ? 'area-' + pkg.area : 'app';

  for (const pkg of spore.packages || []) {
    addNode({
      id: 'pkg-' + pkg.name, label: pkg.name, kind: pkg.kind || 'internal',
      parent: areaParent[pkg.name], nodeType: 'package', area: pkg.area || '',
      description: pkg.description || '', goPath: pkg.go_path || '',
      files: pkg.files || [], imports: pkg.imports || [], exports: pkg.exports || [],
      startsGoroutines: goroutineStarters.has(pkg.name),
      usesChannels: channelParticipants.has(pkg.name),
    });
  }

  for (const gr of spore.goroutines || []) {
    addNode({
      id: goroutineId(gr), label: gr.name, parent: areaParent[gr.started_by] || 'app', nodeType: 'goroutine',
      description: '', startedBy: gr.started_by || '', stoppedBy: gr.stopped_by || '',
    });
  }

  for (const ch of spore.internal_channels || []) {
    addNode({
      id: 'ich-' + ch.name, label: ch.name, parent: 'app', nodeType: 'internal-channel',
      description: '', chType: ch.type || '', ownedBy: ch.owned_by || '',
      senders: ch.senders || [], receivers: ch.receivers || [], closedBy: ch.closed_by || '',
    });
  }

  for (const ch of spore.external_channels || []) {
    const targets = channelTargets(spore, ch);
    const cli = (ch.type || '').toLowerCase() === 'cli';
    addNode({
      id: 'ech-' + ch.name, label: ch.name, nodeType: 'external-channel',
      description: ch.description || '', chType: ch.type || '',
      commands: ch.commands || [],
      handledBy: cli ? targets.join(', ') : '',
    });
    for (const t of targets) addEdge('ech-' + ch.name, 'pkg-' + t, 'external');
  }

  const sharedPkgs = new Set((spore.packages || []).filter(p => p.kind === 'shared').map(p => p.name));

  for (const pkg of spore.packages || []) {
    for (const imp of pkg.imports || []) {
      if (knownIds.has('pkg-' + imp)) addEdge('pkg-' + pkg.name, 'pkg-' + imp, 'imports', '', sharedPkgs.has(imp));
    }
  }

  for (const gr of spore.goroutines || []) {
    const grId = goroutineId(gr);
    const starter = resolveId(gr.started_by);
    if (starter) addEdge(starter, grId, 'starts', 'starts');
    const stopper = resolveId(gr.stopped_by);
    if (stopper) addEdge(stopper, grId, 'stops', 'stops');
  }

  for (const ch of spore.internal_channels || []) {
    const chId = 'ich-' + ch.name;
    for (const s of ch.senders || []) {
      const src = resolveId(s);
      if (src) addEdge(src, chId, 'sends', 'sends');
    }
    for (const r of ch.receivers || []) {
      const tgt = resolveId(r);
      if (tgt) addEdge(chId, tgt, 'receives', 'receives');
    }
  }


  return { nodes, edges };
}

// ── verification status ───────────────────────────────────────────────────────

function buildVerifyIndex(spore, results) {
  // Map from node ID → {ok: bool, issues: string[]}
  const pkgNameToId = {};
  for (const pkg of spore.packages || []) pkgNameToId[pkg.name] = 'pkg-' + pkg.name;

  const index = {};
  for (const r of results || []) {
    if (!r.package_name) continue;
    const id = pkgNameToId[r.package_name];
    if (!id) continue;
    if (!index[id]) index[id] = { ok: true, issues: [] };
    if (!r.ok) {
      index[id].ok = false;
      index[id].issues.push(...(r.issues || []));
    }
  }
  return index;
}

function applyVerifyStatus(cy, spore, results) {
  const index = buildVerifyIndex(spore, results);
  cy.nodes('[nodeType="package"]').forEach(node => {
    const id = node.id();
    if (index[id] === undefined) return;
    node.data('status', index[id].ok ? 'pass' : 'fail');
  });
}

// ── flow highlight ────────────────────────────────────────────────────────────

function applyFlowHighlight(cy, flow, spore) {
  clearFlowHighlight(cy);
  // A box's opacity is its children's too: dimming the app or an area
  // would dim the flow's own steps, so the boxes stay as they are
  cy.elements().not('node[nodeType="app"], node[nodeType="area"]').addClass('flow-dim');

  const stepIds = (flow.steps || []).map(s => 'pkg-' + s.package);

  stepIds.forEach((id, i) => {
    const node = cy.getElementById(id);
    node.removeClass('flow-dim').addClass('flow-active');
    node.data('flowStep', i + 1);
    if (i > 0) {
      const prev = stepIds[i - 1];
      cy.edges(`[source="${prev}"][target="${id}"],[source="${id}"][target="${prev}"]`)
        .removeClass('flow-dim').addClass('flow-edge');
    }
  });
}

function clearFlowHighlight(cy) {
  cy.nodes('.flow-active').removeData('flowStep');
  cy.elements().removeClass('flow-dim flow-active flow-edge');
}

function populateFlows(spore) {
  const select = document.getElementById('flow-select');
  const flows = spore.flows || [];
  select.style.display = flows.length ? 'inline-block' : 'none';
  flows.forEach(f => {
    const opt = document.createElement('option');
    opt.value = f.name;
    opt.textContent = f.name;
    select.appendChild(opt);
  });
}

// ── cytoscape style ───────────────────────────────────────────────────────────

function buildStyle() {
  return [
    {
      selector: 'node[nodeType="app"]',
      style: {
        'background-color': '#f8fafc', 'background-opacity': 0.5,
        'border-color': '#cbd5e1', 'border-width': 1, 'border-style': 'dashed',
        'label': 'data(label)', 'text-valign': 'top', 'text-halign': 'center',
        'text-margin-y': -10, 'font-size': 12, 'font-weight': 'bold',
        'font-family': 'SF Mono, Fira Code, Cascadia Code, monospace',
        'color': '#94a3b8', 'padding': '32px',
      },
    },
    {
      selector: 'node[nodeType="area"]',
      style: {
        'background-color': '#eef2ff', 'background-opacity': 0.35,
        'border-color': '#a5b4fc', 'border-width': 1, 'border-style': 'dashed',
        'shape': 'round-rectangle',
        'label': 'data(label)', 'text-valign': 'top', 'text-halign': 'center',
        'text-margin-y': -6, 'font-size': 11,
        'font-family': 'SF Mono, Fira Code, Cascadia Code, monospace',
        'color': '#6366f1', 'padding': '20px',
      },
    },
    {
      selector: 'node[nodeType="package"]',
      style: {
        'shape': 'round-rectangle', 'background-color': '#ffffff',
        'border-width': 1.5, 'border-color': '#94a3b8',
        'label': '',
        'width': PKG_W, 'height': node => pkgNodeHeight(node.data('files')),
        'shadow-blur': 6, 'shadow-color': '#64748b',
        'shadow-offset-x': 0, 'shadow-offset-y': 2, 'shadow-opacity': 0.3,
      },
    },
    {
      selector: 'node[nodeType="goroutine"]',
      style: {
        'shape': 'hexagon', 'background-color': '#ffffff', 'border-color': '#94a3b8', 'border-width': 1.5,
        'label': 'data(label)', 'text-valign': 'center', 'font-size': 11,
        'font-family': 'SF Mono, Fira Code, Cascadia Code, monospace',
        'color': '#334155', 'width': 125, 'height': 54,
        'shadow-blur': 4, 'shadow-color': '#94a3b8', 'shadow-offset-x': 0, 'shadow-offset-y': 2, 'shadow-opacity': 0.2,
      },
    },
    {
      selector: 'node[nodeType="internal-channel"]',
      style: {
        'shape': 'diamond', 'background-color': '#ffffff', 'border-color': '#94a3b8',
        'border-width': 1.5,
        'label': 'data(label)', 'text-valign': 'center', 'font-size': 11,
        'font-family': 'SF Mono, Fira Code, Cascadia Code, monospace',
        'color': '#334155', 'width': 135, 'height': 64,
      },
    },
    {
      selector: 'node[nodeType="external-channel"]',
      style: {
        'shape': 'diamond', 'background-color': '#ffffff', 'border-color': '#94a3b8',
        'border-width': 1.5,
        'label': 'data(label)', 'text-valign': 'center', 'font-size': 11,
        'font-family': 'SF Mono, Fira Code, Cascadia Code, monospace',
        'color': '#334155', 'width': 135, 'height': 64,
      },
    },
    // ── error termination marker ──────────────────────────────────────────────
    { selector: 'node.terminates-at', style: { 'border-style': 'double', 'border-width': 4 } },
    // ── edges ─────────────────────────────────────────────────────────────────
    {
      selector: 'edge',
      style: {
        'width': 1.5, 'line-color': '#cbd5e1', 'target-arrow-color': '#cbd5e1',
        'target-arrow-shape': 'triangle', 'curve-style': 'bezier',
        'font-size': 10, 'color': '#94a3b8',
        'text-background-opacity': 1, 'text-background-color': '#ffffff',
        'text-background-padding': '2px', 'text-rotation': 'autorotate',
      },
    },
    { selector: 'edge[edgeType="imports"]', style: { 'line-color': '#94a3b8', 'line-style': 'solid', 'width': 2.5, 'opacity': 0.5, 'target-arrow-shape': 'none' } },
    { selector: 'edge[edgeType="subpackage"]', style: { 'line-color': '#94a3b8', 'line-style': 'solid', 'width': 2.5, 'opacity': 0.5, 'target-arrow-shape': 'none' } },
    { selector: 'edge[edgeType="starts"]',  style: { 'line-color': '#059669', 'target-arrow-color': '#059669', 'width': 2, 'label': 'starts',   'color': '#059669' } },
    { selector: 'edge[edgeType="stops"]',   style: { 'line-color': '#dc2626', 'target-arrow-color': '#dc2626', 'line-style': 'dashed', 'label': 'stops', 'color': '#dc2626' } },
    { selector: 'edge[edgeType="sends"]',   style: { 'line-color': '#9333ea', 'target-arrow-color': '#9333ea', 'width': 2, 'label': 'sends',    'color': '#9333ea' } },
    { selector: 'edge[edgeType="receives"]',style: { 'line-color': '#9333ea', 'target-arrow-color': '#9333ea', 'line-style': 'dashed', 'width': 2, 'label': 'receives', 'color': '#9333ea' } },
    { selector: 'edge[edgeType="external"]',style: { 'line-color': '#ea580c', 'target-arrow-color': '#ea580c', 'line-style': 'dashed', 'opacity': 0.6 } },
    // ── flow highlight ────────────────────────────────────────────────────────
    { selector: 'node.flow-dim, edge.flow-dim',  style: { 'opacity': 0.15 } },
    { selector: 'node.flow-active', style: { 'border-color': '#f59e0b', 'border-width': 3, 'background-color': '#fffbeb' } },
    { selector: 'edge.flow-edge',   style: { 'line-color': '#f59e0b', 'target-arrow-color': '#f59e0b', 'width': 3, 'opacity': 1 } },
    // ── selection ─────────────────────────────────────────────────────────────
    { selector: 'node:selected', style: { 'border-color': '#4f7ef8', 'border-width': 3 } },
    { selector: 'edge:selected', style: { 'width': 3, 'opacity': 1 } },
  ];
}

// ── detail panel ──────────────────────────────────────────────────────────────

function showAppDetail(spore, verifyResults) {
  const esc = s => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;');
  const badge = (cls, txt) => `<span class="badge ${cls}">${esc(txt)}</span>`;
  const index = buildVerifyIndex(spore, verifyResults);

  let html = `<h3 class="detail-name">${esc(spore.app)}</h3>`;
  html += badge('lang-badge', spore.language);

  // overall verification summary: every check counts, not only the ones a
  // package node shows — spore.md, the module, undeclared packages
  if (verifyResults && verifyResults.length) {
    const failingPkgs = Object.values(index).filter(v => !v.ok).length;
    const pkgNames = new Set((spore.packages || []).map(p => p.name));
    const sporeWide = verifyResults.filter(r => !r.ok && !pkgNames.has(r.package_name));
    if (!failingPkgs && !sporeWide.length) {
      html += `<div class="verify-banner pass">✓ all checks passing</div>`;
    } else {
      const parts = [];
      if (failingPkgs) parts.push(`${failingPkgs} package(s) failing`);
      if (sporeWide.length) parts.push(`${sporeWide.length} spore-wide check(s) failing`);
      html += `<div class="verify-banner fail">✗ ${parts.join(', ')}</div>`;
    }
    if (sporeWide.length) {
      html += `<div class="detail-section"><div class="detail-label">failing spore-wide checks</div><ul class="detail-list">`;
      for (const r of sporeWide) {
        html += `<li><span class="mono">${esc(r.label)}</span>`;
        for (const issue of r.issues || []) html += `<div class="detail-file-role">${esc(issue)}</div>`;
        html += '</li>';
      }
      html += '</ul></div>';
    }
    // What a passing check leaves open, such as a seed's questions.
    const open = verifyResults.flatMap(r => r.notes || []);
    if (open.length) {
      html += `<div class="detail-section"><div class="detail-label">left open (${open.length})</div><ul class="detail-list">`;
      for (const note of open) html += `<li><div class="detail-file-role">${esc(note)}</div></li>`;
      html += '</ul></div>';
    }
  }

  if (spore.description) html += `<p class="detail-desc">${esc(spore.description.trim())}</p>`;

  const eh = spore.error_handling;
  if (eh && (eh.terminates_at || eh.strategy)) {
    html += `<div class="detail-section"><div class="detail-label">error handling</div>`;
    if (eh.terminates_at) html += `<div class="detail-file-role">exits at: <span class="mono">${esc(eh.terminates_at)}</span> <span class="badge kind-entry">⊗</span></div>`;
    if (eh.strategy) html += `<p class="detail-desc">${esc(eh.strategy.trim())}</p>`;
    html += '</div>';
  }

  if (spore.flows && spore.flows.length) {
    html += `<div class="detail-section"><div class="detail-label">flows</div><ul class="detail-list">`;
    for (const f of spore.flows) {
      html += `<li><span class="mono">${esc(f.name)}</span>`;
      if (f.area) html += ` ${badge('area-badge', f.area)}`;
      if (f.trigger) html += `<div class="detail-file-role">${esc(f.trigger)}</div>`;
      html += '</li>';
    }
    html += '</ul></div>';
  }

  document.getElementById('detail-content').innerHTML = html;
}

// What an area's file declares: its packages, the commands and flows it
// adds, and where its intent is written.
function areaDetail(spore, area, esc) {
  let html = `<div class="detail-section"><span class="detail-label">written in</span> <span class="mono">spore/${esc(area)}.md</span>, <span class="mono">spore/${esc(area)}.yaml</span></div>`;
  const list = (label, items) => {
    if (!items.length) return;
    html += `<div class="detail-section"><div class="detail-label">${label}</div><ul class="detail-list">`;
    for (const [name, note] of items) {
      html += `<li><span class="mono">${esc(name)}</span>`;
      if (note) html += `<div class="detail-file-role">${esc(firstTwoSentences(note))}</div>`;
      html += '</li>';
    }
    html += '</ul></div>';
  };
  list('packages', (spore.packages || []).filter(p => p.area === area).map(p => [p.name, p.description]));
  list('commands', (spore.external_channels || []).flatMap(ch => (ch.commands || [])
    .filter(c => c.area === area).map(c => [c.usage || c.name, c.description])));
  list('flows', (spore.flows || []).filter(f => f.area === area).map(f => [f.name, f.trigger]));
  return html;
}

function showFlowDetail(flow) {
  const esc = s => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;');
  let html = `<h3 class="detail-name">${esc(flow.name)}</h3>`;
  if (flow.trigger) {
    html += `<div class="detail-section"><div class="detail-label">trigger</div>`;
    html += `<div class="mono detail-sig">${esc(flow.trigger)}</div></div>`;
  }
  if (flow.steps && flow.steps.length) {
    html += `<div class="detail-section"><div class="detail-label">steps</div><ol class="flow-steps">`;
    for (const [i, step] of flow.steps.entries()) {
      html += `<li class="flow-step-item">
        <span class="flow-step-num">${i + 1}</span>
        <div class="flow-step-body">
          <div class="flow-step-pkg">${esc(step.package)}</div>
          <div class="flow-step-action">${esc(step.action)}</div>
        </div>
      </li>`;
    }
    html += `</ol></div>`;
  }
  if (flow.outcome) {
    html += `<div class="detail-section"><div class="detail-label">outcome</div>`;
    html += `<p class="detail-desc">${esc(flow.outcome.trim())}</p></div>`;
  }
  document.getElementById('detail-content').innerHTML = html;
}

function showNodeDetail(d, verifyResults, spore) {
  const esc = s => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;');
  const badge = (cls, txt) => `<span class="badge ${cls}">${esc(txt)}</span>`;
  const index = buildVerifyIndex(spore, verifyResults);

  let html = `<h3 class="detail-name">${esc(d.label)}</h3>`;

  if (d.nodeType === 'package') {
    if (d.kind) html += badge('kind-' + d.kind, d.kind);
    if (d.area) html += ' ' + badge('area-badge', 'area ' + d.area);
    if (d.goPath) html += ` <span class="detail-path">${esc(d.goPath)}</span>`;

    const status = index[d.id];
    if (status !== undefined) {
      html += status.ok
        ? `<div class="verify-banner pass">✓ all checks passing</div>`
        : `<div class="verify-banner fail">✗ ${status.issues.length} issue(s)</div>`;
      if (!status.ok && status.issues.length) {
        html += '<ul class="detail-issues">';
        for (const iss of status.issues) html += `<li>${esc(iss)}</li>`;
        html += '</ul>';
      }
    }

    if (d.description) html += `<p class="detail-desc">${esc(d.description.trim())}</p>`;

    if (d.files && d.files.length) {
      html += `<div class="detail-section"><div class="detail-label">files</div><ul class="detail-list">`;
      for (const f of d.files) {
        html += `<li><span class="mono">${esc(f.name)}</span>`;
        if (f.role) html += `<div class="detail-file-role">${esc(f.role)}</div>`;
        html += '</li>';
      }
      html += '</ul></div>';
    }

    if (d.imports && d.imports.length) {
      html += `<div class="detail-section"><div class="detail-label">imports</div><div class="detail-badges">`;
      html += d.imports.map(i => badge('import-badge', i)).join(' ');
      html += '</div></div>';
    }

    const importedBy = (spore.packages || [])
      .filter(p => (p.imports || []).includes(d.label)).map(p => p.name);
    if (importedBy.length) {
      html += `<div class="detail-section"><div class="detail-label">used by</div><div class="detail-badges">`;
      html += importedBy.map(n => badge('import-badge', n)).join(' ');
      html += '</div></div>';
    }

    if (d.exports && d.exports.length) {
      html += `<div class="detail-section"><div class="detail-label">exports</div><ul class="detail-list">`;
      for (const exp of d.exports) {
        html += `<li>${badge('export-kind-' + exp.kind, exp.kind)} <span class="mono">${esc(exp.name)}</span>`;
        if (exp.signature) html += `<div class="detail-sig">${esc(exp.signature)}</div>`;
        if (exp.description) html += `<div class="detail-file-role">${esc(exp.description)}</div>`;
        html += '</li>';
      }
      html += '</ul></div>';
    }

  } else if (d.nodeType === 'area') {
    html += areaDetail(spore, d.area, esc);

  } else if (d.nodeType === 'goroutine') {
    if (d.startedBy) html += `<div class="detail-section"><span class="detail-label">started by</span> <span class="mono">${esc(d.startedBy)}</span></div>`;
    if (d.stoppedBy) html += `<div class="detail-section"><span class="detail-label">stopped by</span> <span class="mono">${esc(d.stoppedBy)}</span></div>`;

  } else if (d.nodeType === 'internal-channel') {
    if (d.chType)    html += `<div class="detail-section"><span class="detail-label">type</span> <span class="mono">${esc(d.chType)}</span></div>`;
    if (d.ownedBy)   html += `<div class="detail-section"><span class="detail-label">owned by</span> <span class="mono">${esc(d.ownedBy)}</span></div>`;
    if (d.senders?.length)   html += `<div class="detail-section"><span class="detail-label">senders</span> ${d.senders.map(s => `<span class="mono">${esc(s)}</span>`).join(', ')}</div>`;
    if (d.receivers?.length) html += `<div class="detail-section"><span class="detail-label">receivers</span> ${d.receivers.map(r => `<span class="mono">${esc(r)}</span>`).join(', ')}</div>`;
    if (d.closedBy)  html += `<div class="detail-section"><span class="detail-label">closed by</span> <span class="mono">${esc(d.closedBy)}</span></div>`;

  } else if (d.nodeType === 'external-channel') {
    if (d.chType) html += ` ${badge('type-badge', d.chType)}`;
    if (d.description) html += `<p class="detail-desc">${esc(d.description.trim())}</p>`;
    if (d.handledBy) html += `<div class="detail-section"><span class="detail-label">handled by</span> <span class="mono">${esc(d.handledBy)}</span></div>`;
    if (d.commands?.length) {
      html += `<div class="detail-section"><div class="detail-label">commands</div><ul class="detail-list">`;
      for (const cmd of d.commands) {
        html += `<li><span class="mono">${esc(cmd.usage || cmd.name)}</span>`;
        if (cmd.description) html += `<div class="detail-file-role">${esc(cmd.description.trim())}</div>`;
        html += '</li>';
      }
      html += '</ul></div>';
    }
  }

  document.getElementById('detail-content').innerHTML = html;
}

// ── helpers ───────────────────────────────────────────────────────────────────

function firstTwoSentences(text, maxLen = 240) {
  const s = (text || '').trim().replace(/\s+/g, ' ');
  let end = -1;
  let count = 0;
  for (let i = 0; i < s.length && i < maxLen; i++) {
    if (/[.!?]/.test(s[i])) {
      end = i;
      if (++count === 2) break;
    }
  }
  if (end > 0) return s.slice(0, end + 1);
  return s.length > maxLen ? s.slice(0, maxLen).trimEnd() + '…' : s;
}

render().catch(err => {
  document.getElementById('cy').textContent = 'Error loading spore: ' + err.message;
});
