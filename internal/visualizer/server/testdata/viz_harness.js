// Runs the decisions viz.js makes on the scenarios given on stdin, and prints
// what each returns, for viz_test.go. The page itself is not started: the
// call to render() at the end of viz.js is cut off, and the DOM is a stub.
const fs = require('fs');
const vm = require('vm');

const src = fs.readFileSync(process.argv[2], 'utf8').replace(/render\(\)\.catch[\s\S]*$/, '');
let html = '';
const element = { set innerHTML(v) { html = v; }, get innerHTML() { return html; } };
const ctx = { console, fetch: () => {}, document: { getElementById: () => element } };
vm.createContext(ctx);
vm.runInContext(src + '\nthis.api = { buildElements, computePositions, terminatesAtIds, showAppDetail };', ctx);

const scenarios = JSON.parse(fs.readFileSync(0, 'utf8'));
const out = {};
for (const [name, sc] of Object.entries(scenarios)) {
  const { nodes, edges } = ctx.api.buildElements(sc.spore);
  const positions = ctx.api.computePositions(sc.spore);
  html = '';
  ctx.api.showAppDetail(sc.spore, sc.results || []);
  out[name] = {
    nodeIds: nodes.map(n => n.data.id),
    unplaced: nodes.filter(n => !['app', 'area'].includes(n.data.nodeType) && !positions[n.data.id]).map(n => n.data.id),
    parents: Object.fromEntries(nodes.filter(n => n.data.parent).map(n => [n.data.id, n.data.parent])),
    xs: Object.fromEntries(Object.entries(positions).map(([id, p]) => [id, p.x])),
    externalEdges: edges.filter(e => e.data.edgeType === 'external').map(e => e.data.source + '->' + e.data.target),
    handledBy: Object.fromEntries(nodes.filter(n => n.data.nodeType === 'external-channel').map(n => [n.data.id, n.data.handledBy])),
    terminatesAt: ctx.api.terminatesAtIds(sc.spore),
    banner: (html.match(/verify-banner[^>]*>([^<]*)</) || [])[1] || '',
    listsSporeWide: html.includes('failing spore-wide checks'),
    listsOpen: html.includes('left open ('),
  };
}
process.stdout.write(JSON.stringify(out));
