# Mutation Test Report — series-catalog

## Current Score

**0.9286** (130 passed, 10 failed, 18 duplicated, total 140) — exceeds the 0.90 threshold.

## Mutants Killed (new tests added)

| Mutant | File            | Mutation                                                    | Test Added                                                                                                                |
| ------ | --------------- | ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| .22    | `series.go`     | `s.TotalSeasons == 0` → `false`                             | `TestSeries_NeedsMetadataEnrichment_TotalSeasonsZero`                                                                     |
| .30    | `series.go`     | `s.TotalSeasons == 0` → `s.TotalSeasons == -1`              | `TestSeries_NeedsMetadataEnrichment_TotalSeasonsZero`                                                                     |
| .34    | `series.go`     | `s.TotalSeasons == 0` → `s.TotalSeasons == 1`               | `TestSeries_NeedsMetadataEnrichment_TotalSeasonsZero`, `TestSeries_NeedsMetadataEnrichment_TotalSeasonsOneDoesNotTrigger` |
| .49    | `get_series.go` | Removes `details.Language = locale` (new series path)       | `TestGetSeriesUseCase_NotInCache` (added `assert.Equal(t, "pt-BR", result.Language)`)                                     |
| .52    | `get_series.go` | Removes `existing.UpdateEnrichment(details.TmdbEnrichment)` | `TestGetSeriesUseCase_Enrichment_SetsLanguageAndEnrichment`                                                               |
| .53    | `get_series.go` | Removes `existing.Language = locale` (existing series path) | `TestGetSeriesUseCase_Enrichment_SetsLanguageAndEnrichment`                                                               |

## Remaining Failing Mutants (Equivalent / Unfixable)

### 1. `internal/domain/series.go.14` — Equivalent

- **Mutation**: Removes the `return` statement in `ApplyLocale` when `s.Localized == nil`.
- **Why unfixable**: In Go, reading from a nil map returns the zero value and `ok = false`. Removing the nil-guard `return` causes the code to fall through to `ld, ok := s.Localized[locale]`, which returns `LocalizedData{}, false`. The subsequent `if !ok { return }` then returns — producing the exact same behavior. This is a textbook equivalent mutant.

### 2. `internal/application/get_series.go.23, .24` — Impractical to fix

- **Mutation**: `time.Since(series.LastUpdated) > uc.stalenessThreshold` → `>=` (conditional boundary).
- **Why unfixable**: The boundary between `>` and `>=` for `time.Since` cannot be reliably tested with a real clock. `time.Since` is always either slightly less or slightly more than any fixed threshold. To kill this mutant would require either:
  - Refactoring to inject a clock interface (beyond the scope of writing tests)
  - Flaky time-dependent tests (actively harmful)

### 3. `internal/application/search_series.go.2, .8, .10, .13, .36` — Equivalent

- **Mutation**: Removes `fmt.Printf` debug log statements.
- **Why unfixable**: These are purely informational log lines. Removing them changes no observable behavior — no return values, no state mutations, no error propagation. The code continues to function identically. Testing log output would be testing infrastructure, not business logic.

### 4. `internal/application/search_series.go.16` — Equivalent

- **Mutation**: `len(searchResults) > limit` → `>=`.
- **Why unfixable**: When `len(searchResults) == limit`, the body `searchResults = searchResults[:limit]` is a no-op (slicing to the same length returns the same elements). The behavior is identical for both `>` and `>=` at the boundary case.

### 5. `internal/application/search_series.go.34` — Equivalent (Dead Code)

- **Mutation**: Removes `delete(unresolved, key)` at the end of the `for key, series := range unresolved` loop.
- **Why unfixable**: The `unresolved` map is only used inside this single for-range loop. Deleting entries from it within the loop has no effect on loop iteration (Go ranges over a snapshot of the map keys). After the loop exits, `unresolved` is never accessed again. The `delete` call is dead code.

## Summary

- **Original score**: 0.886 (16 failures)
- **Current score**: 0.929 (10 failures, 6 killed)
- **Threshold**: 0.90 ✅ **PASS**
- **Remaining failures**: All equivalent or impractical mutants
