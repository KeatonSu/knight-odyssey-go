# Pixel Knight Odyssey

A **100% original, legally compliant** 2D indie action-platformer built from scratch in **Go + Ebitengine v2** — featuring handcrafted procedural pixel art, synthesized 4-channel 8-bit chiptune music & SFX, smooth UI transitions, multi-slot saves, live settings, 4 distinct biomes, and an epic Boss Fight.

**Play Online (GitHub Pages WebAssembly):** https://keatonsu.github.io/knight-odyssey-go/

## Highlights

- **100% Original Assets & Audio (Zero Copyrighted Material)**:
  - Every sprite, biome tileset, 45° slope, and multi-layer parallax backdrop is built cleanly in Go (`internal/gfx`).
  - All 5 looping chiptune BGM tracks and 17 SFX are synthesized at runtime via real NES-style Pulse, Triangle, and LFSR Noise channels (`internal/audio`).
- **Modern Action-Platformer Feel**:
  - Crisp `480×270` 16:9 widescreen pixel art with sub-pixel kinematics (60 TPS)
  - **Double Jump**, **Air/Ground Dash** (with cyan/gold afterimages), **Wall Slide & Wall Jump**, **Coyote Time**, **Jump Buffering**, and **Variable Jump Height**
  - **45° Slopes**, **Moving Platforms** (with seamless carry velocity), **Bouncy Springs**, **One-Way Bridges**, **Stomp Combos** with hit-stop & screen shake
  - **Kickable Armored Beetle Shells** (bowl through enemies for bonus combos!) & **Flame Relic** arcane firebolts
- **4 Distinct Handcrafted Worlds + Boss Battle**:
  1. **World 1 — Emerald Meadow**: Slopes, springs, slimes, beetles, and hidden Star Relics
  2. **World 2 — Shadow Dungeon**: Wall-jump chimney shafts, moving stone lifts, spikes, and swooping bats
  3. **World 3 — Sky Citadel**: Aerial islands, chained spring vaults, and dash parkour
  4. **World 4 — Magma Keep**: Volcanic gauntlet culminating in the multi-phase **Obsidian Golem** Boss Battle
- **Complete Indie-Grade UI & Persistence**:
  - Silky cubic-eased curtain/fade scene transitions (`internal/ui/transition.go`) and animated sliding menu cursors
  - Interactive **World Select Map** with per-world Star Relics (`★ ★ ★`), best score, and best speedrun time
  - **3-Slot Save / Load System** (supports full progression + mid-stage position/checkpoint snapshots; JSON on desktop, `localStorage` in WebAssembly)
  - Live **Settings Menu**: BGM Volume, SFX Volume, Screen Shake, Speedrun Timer, FPS Counter, and Control Presets

## Controls

| Action | Arrows + Z/X | WASD + J/K |
|---|---|---|
| Move | `←` / `→` | `A` / `D` |
| Jump / Double Jump / Wall Jump | `Space`, `↑`, or `Z` | `Space`, `W`, or `K` |
| Dash (Ground & Mid-Air) | `Shift` or `C` | `Shift` or `L` |
| Cast Flame Bolt (with Flame Relic) | `X` | `J` |
| Pause / Menus | `Esc` or `P` | `Esc` or `P` |
| Quick Save / Quick Load | `F5` / `F9` | `F5` / `F9` |

## Local Run & Build

```bash
# Run desktop app (macOS / Linux / Windows)
go run ./cmd/knightodyssey

# Run unit tests
make test

# Build standalone native binary
make build

# Build WebAssembly bundle into dist/web/
make wasm
```

## License

MIT License — 100% original code, pixel art, and synthesized chiptune audio.
