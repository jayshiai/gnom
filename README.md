# gnom

A standalone code intelligence engine that analyzes Git repositories and produces a structured, portable output directory containing a complete graph of your codebase's structure with optional LLM-generated semantic enrichments.

## Quick Start

```bash
# Analyze a local repository
gnom analyze ./my-repo

# Analyze a remote repository (clones automatically)
gnom analyze https://github.com/user/repo

# Query the generated output
gnom query ./gnom/my-repo --top-interest 10
```

Output is written to `./gnom/<reponame>/` by default.

## Installation

```bash
git clone https://github.com/jayshiai/gnom.git
cd gnom
go build -o gnom ./cmd/gnom
```

## Commands

### `analyze`

Analyzes a repository and generates gnom output.

```bash
gnom analyze <repo-path-or-url> [flags]
```

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `-o, --output` | `./gnom/<reponame>` | Output directory |
| `-l, --languages` | auto-detect | Languages to include (comma-separated) |
| `--skip` | none | Additional glob patterns to skip |
| `-w, --workers` | CPU count | Parallel parsing workers |
| `--incremental` | false | Skip unchanged files |
| `--enrich` | false | Enable LLM enrichment |
| `--provider` | anthropic | LLM provider: `anthropic` or `openai` |
| `--api-key` | env var | API key (or set `GNOM_API_KEY`) |
| `--model` | provider default | Model identifier |
| `--min-score` | 6 | Minimum heuristic score to enrich |
| `--concurrency` | 1 | Parallel enrichment calls |
| `--token-budget` | 4000 | Max tokens per context window |
| `-v, --verbose` | false | Debug logging |

### `query`

Query an existing gnom output directory.

```bash
gnom query <gnom-dir> [flags]
```

**Flags:**

| Flag | Description |
|------|-------------|
| `--node` | Show full record by name or ID |
| `--top-interest N` | List top N nodes by interest score |
| `--role` | Filter by architectural role (requires enrichment) |
| `--language` | Filter by language |
| `--min-score` | Filter by minimum heuristic score |
| `--format` | Output format: `table` (default) or `json` |

## Output Structure

```
gnom/
└── <repo-name>/
    ├── manifest.json      # Metadata and node index
    ├── graph.json         # Nodes, edges, and relationships
    └── enrichments/       # LLM-generated metadata (optional)
        └── <node-id>.json
```

**manifest.json** - Repository metadata, analysis stats, and a name→ID index for quick lookups.

**graph.json** - Complete code graph with:
- **Nodes**: Functions, methods, classes with signatures, source, complexity, LOC, call sites
- **Edges**: Call relationships with resolution status
- **Meta**: Language distribution, edge resolution stats

## Configuration

Create `gnom_config.json` and place it next to the binary or specify with `-c`:

```json
{
  "repo_path": "./my-repo",
  "output_dir": "./gnom-output",
  "languages": ["go", "typescript"],
  "skip_patterns": [
    "**/*.pb.go",
    "**/generated/**",
    "**/vendor/**"
  ],
  "max_workers": 0,
  "incremental": false
}
```

Environment variables are expanded in config values: `"${MY_API_KEY}"`.

## LLM Enrichment

Enable semantic analysis with `--enrich`:

```bash
gnom analyze ./my-repo --enrich --api-key $ANTHROPIC_API_KEY
```

This generates metadata for high-value nodes including:
- **inputs/outputs**: Parameter meanings, constraints, and failure modes
- **why_exists**: The problem this code solves
- **misuse_risks**: Common ways the code is misunderstood
- **concepts**: Domain knowledge required to understand it

### Configuring Enrichment

```json
{
  "enrichment": {
    "enabled": true,
    "provider": "anthropic",
    "api_key": "${ANTHROPIC_API_KEY}",
    "model": "claude-3-sonnet-20240229",
    "min_score": 6,
    "concurrency": 4,
    "token_budget": 4000,
    "output_validation": {
      "required_fields": ["why_exists", "inputs", "outputs"]
    }
  }
}
```

Nodes with `heuristic_score >= min_score` are enriched. The scorer prioritizes:
- Functions with 15-50 LOC
- High fan-in (called by many)
- Moderate complexity (5-12)
- Recursive functions

## Hooks

Extend gnom with external commands at pipeline stages.

### `post_parse`

Filter or transform nodes after parsing:

```json
{
  "hooks": {
    "post_parse": {
      "type": "external",
      "command": "node",
      "args": ["./hooks/filter-nodes.js"],
      "timeout_s": 60
    }
  }
}
```

Receives JSON on stdin with `{ "nodes": [...] }`, must output same format.

### `custom_score`

Override the heuristic scorer:

```json
{
  "hooks": {
    "custom_score": {
      "type": "external",
      "command": "python",
      "args": ["./hooks/custom-score.py"],
      "timeout_s": 30
    }
  }
}
```

Receives `{ "node": {...}, "graph": {...} }`, must output `{ "score": <int> }`.

## Supported Languages

- Go
- TypeScript
- JavaScript
- Python
- Rust

## Query Examples

```bash
# Top 10 most interesting functions
gnom query ./gnom/my-repo --top-interest 10

# Find a specific function
gnom query ./gnom/my-repo --node "handleRequest"

# All Go functions with score >= 7
gnom query ./gnom/my-repo --language go --min-score 7

# Controllers (requires enrichment)
gnom query ./gnom/my-repo --role controller --format json
```

## Caveats

1. **Edge Resolution**: Cross-file calls may be unresolved if the target function wasn't parsed. Ambiguous calls list all candidates.

2. **API Costs**: LLM enrichment makes one API call per qualifying node. Use `--min-score` to limit.

3. **Large Repositories**: Use `--skip` patterns and `--incremental` to manage memory and time.

4. **Gitignore**: Respects `.gitignore` automatically. Additional patterns via `--skip` or config.

5. **Incremental Mode**: Tracks file hashes in manifest. Only re-parses changed files.

## Environment Variables

| Variable | Description |
|----------|-------------|
| `GNOM_API_KEY` | Default API key for enrichment |
| `GNOM_MODEL` | Default model for enrichment |

## License

MIT
