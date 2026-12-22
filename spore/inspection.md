# inspection

## Intent

Shows a person exploring a project its spore as a graph — the packages,
their connections and flows — coloured by the latest verification
results.

**Non-goals.** It does not edit the spore, and it serves nobody but this
machine.

## Components

`visualizer` and `visualizer/server` serve a local web page that draws
the packages, their imports, exports and flows, coloured by the latest
verification results.

## Features

### inspect-project: Explore the spore visually

**Flow.** `sporecaster inspect [path]` loads `spore.yaml`, runs the same
checks as verify, and serves a page at `http://127.0.0.1:7171` showing the
package graph. Selecting a package shows its exports and verification
issues; selecting an area shows what its file declares; selecting a flow
highlights its packages in order.

**Acceptance criteria.**
- The page loads with every package drawn, coloured pass or fail from the
  current verification results.
- A failing verification does not prevent the page from being served.
- The page's summary counts every check, and lists the failing ones that
  belong to no package — `spore.md`, the module, undeclared packages — so
  it never reads "all checks passing" while verify fails.
- The page marks the packages `terminates_at` covers as verify decides it,
  draws a channel's edges only to the packages the spore names for it, and
  draws one node per goroutine, by the package that starts it.
- A split spore's packages are drawn inside a box per area, the root's
  own packages outside them, and no two areas' boxes overlap. Selecting
  an area lists the packages, commands and flows its file declares; a
  flow's highlight keeps its steps fully visible inside their boxes.
- The page is served on the loopback interface only: other machines on
  the network cannot reach it, and inspect refuses to start on any other
  address.
- Requests addressed to any host but this machine's loopback name or
  address are refused, so a web page cannot read the project through the
  browser by re-pointing its own name at 127.0.0.1.
- The command blocks until interrupted.

## Decisions

- **`inspect` listens on loopback only, and answers only requests
  addressed to it.** The page shows a project's whole structure. It
  listens on the address `127.0.0.1`, not the name `localhost`, so the
  address it prints is the one it bound. Rejected: listening on every
  interface, which published the structure to anyone on the network; and
  listening on loopback alone, which still let a DNS-rebound web page
  read it through the browser.
