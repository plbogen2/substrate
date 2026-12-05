# Substrate Project Guardrails

## Simulation & A* Playtest Verification
- Whenever modifying `sim/` engine logic, balance, or difficulty, run:
  - `go vet ./...`
  - `go test -count=1 -cover ./internal/engine ./internal/procgen ./internal/sandbox ./internal/playtest`
  - `go build -o ..\godot\bin\substrate-sim.exe ./cmd/substrate-sim`
- "Verify" / playtest checks must include the A* solver (`./internal/playtest`: both `TestAStarPlaytestSuite` for Acts 1–3 and `TestAStarFullGameSuite` for Acts 1–6). Difficulty tuning must preserve 100% A* solvability across all acts.

## Godot 4 / GDScript
- Never use `:=` on untyped `Dictionary.get()` results or chained `.get_node_or_null()` calls off `Variant`; always cast explicitly (`as Control`, `as Label`, etc.).
- After editing any `.gd` file, run Godot `--headless --script res://scripts/<file> --check-only` on each modified script and `--headless --quit` before finishing.
- AddressBook harvesting in `godot/scripts/main.gd` must match both `10.x.x.x:port` and `[a-z0-9-]+.corp.local` portals from event logs and discovered `intranetNodes`.
