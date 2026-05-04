# Kanoa

Kanoa is a Go-powered GitHub Action and local CLI that applies the Kano model to household purchase decisions. It turns structured JSON about a shared purchase — participants, features, paired present/absent reactions, candidate options, and feature evidence — into a feature satisfaction map.

Instead of flattening every checkbox into a weighted spreadsheet, Kanoa separates:

- **must-be** basics that eliminate options before scoring;
- **performance** features where more/better genuinely helps;
- **attractive** delighters that are tie-breakers, not requirements;
- **indifferent** features nobody values;
- **reverse-quality** burdens such as subscriptions, privacy invasion, excessive modes, noise, or maintenance;
- **mixed/questionable** answers that need a better household conversation.

Kanoa is an educational decision aid only. It is not financial advice, legal advice, safety certification, regulated-product guidance, medical-device evaluation, child-restraint authority, affiliate marketing, scraping, or an automated marketplace recommendation engine.

## GitHub Action usage

Create a JSON case in your repository, for example `.kanoa/dishwasher.json`, then add a workflow:

```yaml
name: Kanoa purchase map
on: [push, pull_request]
jobs:
  kanoa:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: mojomast/kanoaussy@main
        with:
          input: .kanoa
          output: KANOA-REPORT.md
          format: markdown
      - uses: actions/upload-artifact@v4
        with:
          name: kanoa-report
          path: KANOA-REPORT.md
```

## Local CLI

```bash
go install github.com/mojomast/kanoaussy@latest
kanoa --sample --output sample.json
kanoa --input sample.json --output KANOA-REPORT.md
kanoa --input sample.json --output report.json --format json
```

## Input format

Kanoa reads JSON files. A directory input merges all `*.json` cases into a portfolio report.

```json
{
  "title": "Choose a shared countertop dishwasher",
  "category": "appliance",
  "budget_min": 250,
  "budget_max": 520,
  "safety_notes": "Follow manufacturer installation, electrical, plumbing, and rental rules.",
  "participants": [
    {"id":"primary", "name":"Primary cook", "segment":"primary user", "importance":5, "safety_role":true}
  ],
  "features": [
    {"id":"fits", "label":"Fits under cabinet and faucet", "constraint":true},
    {"id":"smart", "label":"App-controlled smart cycle", "privacy_burden":true, "maintenance_burden":true}
  ],
  "responses": [
    {"feature_id":"fits", "participant_id":"primary", "functional":"expect", "dysfunctional":"dislike", "confidence":5},
    {"feature_id":"smart", "participant_id":"primary", "functional":"dislike", "dysfunctional":"neutral", "confidence":4}
  ],
  "options": [{"id":"basic", "name":"Basic compact", "price":310}],
  "evidence": [{"option_id":"basic", "feature_id":"fits", "present":true, "presence_level":1, "performance_value":1}]
}
```

Allowed reactions are `like`, `expect`, `neutral`, `tolerate`, and `dislike`.

## How the report is useful

The report first identifies hard must-be filters, then scores performance and delight only for options that clear those filters. It warns when a feature may be reverse-quality burden for an important household segment and preserves split reactions instead of averaging disagreement away.

## Development

```bash
export PATH="$HOME/.local/go-toolchain/go/bin:$HOME/go/bin:$PATH"
go test ./...
go build -o kanoa .
./kanoa --sample --output /tmp/kanoa-sample.json
./kanoa --input /tmp/kanoa-sample.json --output /tmp/KANOA-REPORT.md
```

## Repository layout

- `main.go` — thin CLI wrapper for local use and composite action execution.
- `pkg/kanoa/models.go` — data model and reaction normalization.
- `pkg/kanoa/engine.go` — Kano classification, aggregation, option scoring, and safety boundary logic.
- `pkg/kanoa/io.go` — JSON file/directory loading and sample generation.
- `pkg/kanoa/render.go` — Markdown and JSON report rendering.
- `action.yml` — composite GitHub Action that sets up Go, builds, and runs Kanoa.
