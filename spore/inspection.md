# inspection

## Intent

A spore is text. A person who explores a project often understands it
faster as a drawing. The inspection page draws the spore as a graph. Each
package is a box, and each line between two boxes is a connection. The
page also shows the results of the latest checks, with a colour for each
package.

**Non-goals.** The page does not change the spore. Only the computer that
runs it can open it.

## Components

`visualizer` and `visualizer/server` make the page. They serve it on the
developer's own computer. The page draws the packages, their connections,
what each package offers, and the flows. A flow is the path that one
command takes through the packages. Each package has the colour of its
latest check results.

## Features

### inspect-project: Explore the spore visually

**Flow.** The developer types `sporecaster inspect [path]`. Sporecaster
reads `spore.yaml` and does the same checks as verify. Then it serves the
page at `http://127.0.0.1:7171`. The page shows the graph of packages.
The developer can select items on the page:

- a package, to see what it offers and the problems the checks found;
- an area, to see what its file declares;
- a flow, to see its packages in order.

**Acceptance criteria.**
- The page shows every package. Each package has a colour for "pass" or
  "fail", from the current check results.
- The page opens even when a check fails.
- The page shows a summary that counts every check. It also lists each
  failed check that does not belong to a package, for example a problem
  in `spore.md`. So the summary never says "all checks passing" while
  verify fails.
- Verify reports problems that a passing check leaves open, such as the
  placeholders of a seed. The summary lists them, and they do not make it
  fail.
- `terminates_at` in `spore.yaml` names the packages that may stop the
  program. The page marks the same packages that verify uses.
- The page draws the lines of a command channel only to the packages
  that the spore names for that channel.
- A goroutine is a task that runs at the same time as the rest of the
  program. The page draws one box for each goroutine, beside the package
  that starts it.
- In a spore with areas, the page draws one frame for each area, around
  that area's packages. The packages of the root files stay outside the
  frames. No two frames overlap.
- When the developer selects an area, the page lists the packages,
  commands and flows that its file declares.
- When the developer selects a flow, its packages stay fully visible
  inside their frames.
- The page is available only on the loopback interface, the network
  address that only this computer can reach. Other computers on the
  network cannot open it. If the page cannot use that address, inspect
  does not start.
- The page refuses a request for any host name other than this
  computer's loopback name or address. This stops an attack in which a
  web page changes its own name to point at 127.0.0.1 and reads the
  project through the browser.
- The command runs until the developer stops it.

## Decisions

- **`inspect` uses only the loopback address, and answers only requests
  sent to it.** The page shows the complete structure of a project. It
  uses the address `127.0.0.1` and not the name `localhost`. So the
  address that it prints is the address that it uses.
  Rejected:
  - All network interfaces. Then anyone on the network could see the
    structure of the project.
  - The loopback address without the check of the host name. Then a web
    page could still read the project through the browser, by a trick
    called DNS rebinding.
