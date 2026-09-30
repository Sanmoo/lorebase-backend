# Tracking lists ordered by rating (#1)

`GET /tracking?status=COMPLETED&mediaType=SERIES&sortBy=rating` returns
ratings descending, unrated items last, and ties by `mediaId` ascending.
`status` and `mediaType` are required for this sort; unsupported sorts or
missing/invalid filters return `400 VALIDATION_ERROR`. Omitting `sortBy` retains
the existing order. Response fields remain `items`, `totalCount`, `page`,
`pageSize`, plus `nextCursor` for cursor pagination (issue #2). `page` is
**deprecated and ignored**: only `nextCursor` moves the window, so a client that
never sends `cursor` always gets the first page.

The `rating-index` is sparse: existing records MUST be backfilled before the
frontend enables ordered lists. Live writes maintain `GSI4PK/GSI4SK` atomically
with tracking data. GSI reads are eventually consistent; allow propagation time
when checking a recently changed rating.

## Rollout

1. Deploy the user-tracking infrastructure (GSI4, projection ALL) and writer code,
   plus the BFF pass-through. Use the repository's parallel deployment targets
   (`make deploy-qa-parallel` for QA). Do not enable frontend sorting yet.
2. Wait for `rating-index` to become ACTIVE. Verify the table/workspace and AWS
   identity before any data write. Obtain authorization for backfill and QA
   fixture changes; do QA/dev first, measure duration before production.
3. From `user-tracking/`, run the dry-run, then (after approval) the actual
   backfill, using the same explicit table and region:

   ```sh
   TABLE_NAME=<actual-table> AWS_REGION=us-east-1 DRY_RUN=1 \
     go run ./cmd/backfill_rating_index
   TABLE_NAME=<actual-table> AWS_REGION=us-east-1 DRY_RUN=0 \
     go run ./cmd/backfill_rating_index
   TABLE_NAME=<actual-table> AWS_REGION=us-east-1 DRY_RUN=1 \
     go run ./cmd/backfill_rating_index
   ```

   Set `DYNAMODB_ENDPOINT=http://localhost:8000` for local DynamoDB only.
   The final dry-run should report `changed=0`. The command scans all pages,
   skips non-tracking records and updates only the two index attributes. It
   stops with a nonzero exit on malformed records or concurrent modifications
   (including deletion), instead of silently indexing stale data. Resolve the
   reported error and rerun; completed updates are idempotent. Counters report
   prospective changes in dry-run mode. Required IAM actions: `Scan`, `UpdateItem`.
4. With authorized QA fixtures of the same status/type, use ratings 9, 5 and
   unrated; check ordered results through the BFF. Change 5 to 10 and check it
   moves first after index propagation. Also check a tie, invalid sort (400),
   missing filters (400), and the unchanged unsorted response. Repeat for the
   supported media types/statuses. Page the ordered list with a small `pageSize`:
   request `nextCursor` twice in a row and confirm the pages are disjoint, that the
   last page omits `nextCursor`, and that a token replayed on the other ordering
   returns `400`.
5. Attach sanitized before/after API responses, environment/table, dry-run and
   write counters, duration, and commit to GitHub issue #1 before enabling the
   frontend. Never include tokens or unrelated user data.

## Existing local tables

Root `make dynamo-create-tables` and `user-tracking`'s `make dynamo-create-table`
include `rating-index` for NEW tables only. Existing tables are not upgraded by
these targets. Add the GSI manually with `aws dynamodb update-table` and backfill,
or, only if the local data is disposable and reset is approved, use the root
`make dynamo-clean && make dynamo-create-tables` (resets all local tables).

## Delivery evidence

Deployment, production/dev/QA backfill execution and live QA fixture changes
are operational steps, not implied by passing unit tests. Record their actual
results on issue #1 when authorized and performed; do not close the issue
without that evidence.
