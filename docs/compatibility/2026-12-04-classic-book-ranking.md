# Classic book ranking compatibility note

**Date:** 2026-12-04  
**Scope:** Core v1.0.3-compatible classic book ranking groups and row pagination.  
**Verification boundary:** deterministic local fixtures and GitHub CI only; no live upstream request or device playback is claimed.

## 1. Keep the ranking families separate

The repository already has a short-drama work ranking surface. This note concerns the older bookmall classic ranking surface. Their parameters and response models are not interchangeable.

The classic flow has two distinct steps:

1. Load the classic ranking tab (`tab_type=11`) and extract the available `rank_algo_list` entries under `rank_with_category_data`.
2. Load ranked book rows using the selected cell identifier and the bookmall cell-change endpoint.

A ranking algorithm identifier (`rank_algo`) is represented as `CatalogRankGroup.ID`. It must not be silently treated as the pagination `cell_id`. The consumer must use the cell identifier it actually receives from a ranking/discovery payload or another verified source.

## 2. Request contract represented by the adapter

### Ranking groups

- Method: GET
- Path: `/reading/bookapi/bookmall/tab/v1/`
- `tab_type=11`
- `offset=0`
- `client_req_type=3`
- `bottom_tab_type=0`
- `bottom_tab_type_list=7,0,1,2,3,4`

### Ranking rows

- Method: GET
- Path: `/reading/bookapi/bookmall/cell/change/v1/`
- `cell_id`: caller-supplied cell identifier, validated before request construction
- `show_type=169`
- `offset`: non-negative, bounded page offset
- `limit=20`
- `change_type=1`
- `tab_type=11`
- `client_req_type=3`
- `user_is_login=0`

Both steps use the active anonymous device profile, Core's signed-request path, operation budget, redirect policy and bounded response reader.

## 3. Response parsing

- Group names are read from `rank_with_category_data.rank_algo_list[]` (`rank_algo`, `rank_name`).
- Book rows are read from `data.cell_view.book_data[]` (`book_id`, `book_name`, `author`, `thumb_url`, `rank_score`, `recommend_info`).
- `rank_score` accepts either a JSON string or a JSON number.
- `recommend_info` accepts either an object or a JSON-encoded object string; its `rank` becomes the normalized rank.
- If `has_more=true` and an explicit `next_offset` is supplied, it must advance beyond the current offset.
- If a legacy response omits `next_offset` while returning rows and `has_more=true`, Core derives the next offset from the current offset plus the number of returned rows. Empty pages claiming more data are rejected.
- Recursive group traversal has depth/node caps and deterministic key ordering. Row lists and scalar fields have explicit bounds.

## 4. Core and mobile entry points

- `Client.GetCatalogRankGroups(ctx)`
- `Client.GetCatalogRankRows(ctx, CatalogRankRowsOptions{CellID, Offset})`
- Mobile `CatalogRankGroups() (string, error)`
- Mobile `CatalogRankRows(cellID string, offset int32) (string, error)`

The mobile façade returns a JSON operation envelope with `data` and the latest `profile_json`; custom Go structs are not exposed as gomobile ABI types.

## 5. Regression coverage

`catalog_rank_v103_test.go` and the `testdata/m2/v103-rank-*.json` fixtures cover:

- Classic group tab request parameters and nested `rank_algo_list` extraction.
- Cell-change request parameters and caller-provided cell identifier.
- Mixed string/number rank score values and string/object recommendation metadata.
- Explicit and implicit next-offset behaviour.
- Invalid service codes, malformed rows, invalid offsets, over-limit fields and non-2xx responses.
- One anonymous device registration/activation reused for the group request and multiple row pages.
- Full sign_v3 headers on both ranking request types.
- Mobile JSON façade output and profile continuity.

## 6. Known limitations

- The adapter does not infer a book ranking cell ID from a `rank_algo` identifier.
- Category/cell discovery must provide a verified `cell_id`; the consumer integration must not manufacture one.
- Local fixtures do not prove that current upstream service accepts the requests or that the UI has the same ranking order as a live app.
- Ranking does not imply M2 complete; remaining legacy catalog parity and independent review items stay open.
