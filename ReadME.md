<div align="center">

<img src="docs/icon.svg" width="88" height="88" alt="boid">

# boid

**Three rules, one flock.**

`boid` is a real-time **flocking simulation** written in **Go** with **Ebiten**. A hundred boids follow alignment, cohesion and separation with a **spatial grid** for neighbour lookup, draw as **heading-coloured darts with fading trails**, and run on the desktop or in the browser through **WebAssembly**.

[![Go](https://img.shields.io/badge/Go-1.25%2B-4cb3f0?style=flat-square&logo=go&logoColor=white&labelColor=0d3a55)](go.mod)
[![Ebiten](https://img.shields.io/badge/Ebiten-v2.9.9-4cb3f0?style=flat-square&labelColor=0d3a55)](go.mod)
[![Platform](https://img.shields.io/badge/runs%20on-desktop%20%26%20browser-4cb3f0?style=flat-square&logo=webassembly&logoColor=white&labelColor=0d3a55)](#running-the-simulation)
[![Demo](https://img.shields.io/badge/demo-live-4cb3f0?style=flat-square&logo=githubpages&logoColor=white&labelColor=0d3a55)](https://github.swayam.li/boid/)

[**Live Demo**](https://github.swayam.li/boid/) &nbsp;&middot;&nbsp; [How It Works](#how-it-works) &nbsp;&middot;&nbsp; [Running](#running-the-simulation) &nbsp;&middot;&nbsp; [Configuration](#configuration) &nbsp;&middot;&nbsp; [Architecture](#architecture)

</div>

<br>

## Table of Contents

| | |
| :--- | :--- |
| **Overview** | [Demo](#demo) &middot; [How It Works](#how-it-works) &middot; [Behaviours](#behaviours) &middot; [Features](#features) |
| **Setup** | [Prerequisites](#prerequisites) &middot; [Running the Simulation](#running-the-simulation) &middot; [Option A: Desktop](#option-a-desktop) &middot; [Option B: Browser (WebAssembly)](#option-b-browser-webassembly) |
| **Use** | [Controls](#controls) &middot; [Configuration](#configuration) |
| **Reference** | [Architecture](#architecture) &middot; [Roadmap](#roadmap) &middot; [Verification & Testing](#verification--testing) &middot; [License](#license) |

<br>

## Demo

<p align="center">
  <img src="./pictures/boid.gif" alt="Boids simulation demo" width="900">
</p>

> [!NOTE]
> The gif was recorded before the dart-and-trail graphics. The [live demo](https://github.swayam.li/boid/) shows the current look.

<br>

## How It Works

Every frame (Ebiten's default 60 ticks per second):

| | Step | What happens |
| :---: | :--- | :--- |
| 1 | **Bucket** | Boids are sorted into a grid of 100 px cells, so each one only checks the 3×3 cells around it. |
| 2 | **Find neighbours** | A boid's neighbours are the others within 100 px. |
| 3 | **Steer** | Alignment, cohesion, separation and centralization forces are summed into a new velocity, capped at 20 px per tick. |
| 4 | **Move** | Every boid moves at once, after all new velocities are known, so no boid reacts to a neighbour that already moved this frame. |
| 5 | **Draw** | Each boid draws as a dart pointing along its velocity, coloured by heading, with a trail of its last 10 positions. |

Each boid follows simple local rules; the flock's shape comes from how they interact.

<br>

## Behaviours

| Behaviour | Radius | Weight | What it does |
| :--- | :--- | :--- | :--- |
| **Alignment** | 100 px | `0.1` | Steers toward the average heading of nearby boids. |
| **Cohesion** | 100 px | `0.05` | Steers toward the centre of nearby boids. |
| **Separation** | 50 px | `0.3` | Pushes away from close boids, harder the closer they are. |
| **Centralization** | beyond 200 px | `0.3` | Pulls a boid back once it strays more than 200 px from the target (the screen centre, or the cursor while the mouse is held). |

<br>

## Features

| Feature | What it means |
| :--- | :--- |
| **Spatial grid** | Neighbour lookup checks nearby cells instead of every boid. |
| **Order-independent update** | All velocities are computed from the same snapshot before anyone moves. |
| **Heading colours** | Hue follows flight direction, so boids flying together share a colour. |
| **Fading trails** | Each boid trails its last 10 positions. |
| **Mouse lead** | Hold the left mouse button and the flock follows the cursor. |
| **Custom vector maths** | A small 2D vector package (`vector/`) with add, subtract, scale, normalise and limit. |
| **WebAssembly build** | The same code runs in the browser, served from `docs/` on GitHub Pages. |

<br>

## Prerequisites

| Requirement | When |
| :--- | :--- |
| **Go 1.25+** | Always. |
| **make** | Optional, for `make wasm`. |

> [!TIP]
> On Linux, Ebiten needs a C compiler and the X11 and OpenGL development headers. See Ebiten's install guide for your distribution.

<br>

## Running the Simulation

### Option A: Desktop

**1. Clone**

```bash
git clone https://github.com/swayam5342/boid.git
cd boid
```

**2. Run**

```bash
go run .
```

A 1280×720 window opens with 100 boids.

### Option B: Browser (WebAssembly)

**1. Build the wasm binary**

```bash
make wasm
```

This writes `docs/main.wasm`. `docs/index.html` and `docs/wasm_exec.js` load it.

**2. Serve `docs/` over HTTP**

```bash
cd docs
python -m http.server 8080
```

Then open `http://localhost:8080`.

> [!NOTE]
> Browsers won't load WebAssembly from a `file://` page, so open it through a local server, not by double-clicking `index.html`.

<br>

## Controls

| Input | Effect |
| :--- | :--- |
| **Hold left mouse** | The flock heads for the cursor. |
| **Release** | The flock returns to the screen centre. |

The FPS counter and a control hint show in the top-left corner.

<br>

## Configuration

All tuning lives in constants; change them and re-run.

| Constant | File | Default | Purpose |
| :--- | :--- | :--- | :--- |
| `boidCount` | [`boid/game.go`](boid/game.go) | `100` | Number of boids. |
| `ScreenWidth`, `ScreenHeight` | [`boid/game.go`](boid/game.go) | `1280`, `720` | Window and simulation size in px. |
| `moveSpeed` | [`boid/boid.go`](boid/boid.go) | `20` | Top speed, px per tick. |
| `perceptionRadius` | [`boid/boid.go`](boid/boid.go) | `100` | Neighbour radius and grid cell size, px. Separation uses half of it. |
| `steerForce` | [`boid/boid.go`](boid/boid.go) | `1` | Cap on any single steering correction. |
| `alignmentForce` | [`boid/boid.go`](boid/boid.go) | `0.1` | Alignment weight. |
| `cohesionForce` | [`boid/boid.go`](boid/boid.go) | `0.05` | Cohesion weight. |
| `separationForce` | [`boid/boid.go`](boid/boid.go) | `0.3` | Separation weight. |
| `centralizationForce` | [`boid/boid.go`](boid/boid.go) | `0.3` | Pull toward the target. |
| `centralizationForceRadius` | [`boid/boid.go`](boid/boid.go) | `200` | Distance from the target before the pull starts, px. |
| `trailLen` | [`boid/boid.go`](boid/boid.go) | `10` | Trail length in positions. |

<br>

## Architecture

| Path | Responsibility |
| :--- | :--- |
| [`main.go`](main.go) | Opens the window and starts the game loop. |
| [`boid/game.go`](boid/game.go) | `Game`: spawning, the spatial grid, the two-phase update, mouse input and drawing the frame. |
| [`boid/boid.go`](boid/boid.go) | `Boid`: the four steering rules, movement, trail and dart drawing. |
| [`vector/vec.go`](vector/vec.go) | `Vec2` maths used by the simulation. |
| [`docs/`](docs/) | The GitHub Pages site: `index.html`, `wasm_exec.js` and the built `main.wasm`. |

<details>
<summary><b>Design notes</b></summary>

- **Two-phase update.** Moving each boid as soon as it was computed let later boids see neighbours that had already moved, so the result depended on slice order. Velocities are now computed for all boids first, then applied.
- **Grid cell = perception radius.** With 100 px cells, every boid within 100 px is guaranteed to be in the 3×3 block around a boid's own cell.
- **Overlapping boids are skipped in separation.** Two boids at exactly the same point have no direction to push apart, and dividing by a zero distance would turn the position into NaN.
- **Firefox and small GPU limits.** Ebiten crashes if any image is larger than the browser's WebGL max texture size (2048 in Firefox with `privacy.resistFingerprinting`). The dart is drawn once into a small sprite instead of as an anti-aliased path each frame, and `docs/index.html` lowers `devicePixelRatio` so the canvas fits.
- **Steering is capped, not normalised.** A small correction stays small instead of always being pushed to full strength, which reduces jitter.

</details>

<br>

## Roadmap

| Idea | Notes |
| :--- | :--- |
| **Parallel updates** | Phase one only reads shared state, so it could run across goroutines. |
| **Quadtree** | An alternative to the fixed grid for uneven densities. |
| **Predator and prey** | Boids that flee or chase. |
| **Obstacles** | Path avoidance around static shapes. |
| **GPU rendering** | Draw boids in a shader for much larger counts. |
| **ECS architecture** | Separate data from behaviour. |

<br>

## Verification & Testing

```bash
go vet ./...
go test ./...
```

| Test | Checks |
| :--- | :--- |
| `TestOverlappingBoidsStayFinite` | Two boids at the same spot don't produce a NaN velocity. |
| `TestGridNeighborsMatchBruteForce` | The grid finds exactly the neighbours a full scan finds. |
| `TestUpdateIsOrderIndependent` | Reversing the boid order gives the same positions. |

<br>

## License

MIT License.
