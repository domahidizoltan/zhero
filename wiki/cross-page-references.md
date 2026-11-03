# Cross-Page References

The reference system lets page fields link to other pages. It is the most subtle mechanism in Zhero
and spans Go + JS. Test `tests/09-references.spec.ts` exercises the full flow end-to-end.

## 1. Four-stage token lifecycle (keep all four in sync)

| Stage | Where | Token format |
|-------|-------|--------------|
| **Authoring** (user types `#` in admin) | `template/admin/page/page.js` `setReference()` | `#ZHERO#<schema>/<id>#{linkText:..,altText:..}#` |
| **Persisting** (`dto.extractReferences`) | `controller/adminpage/dto.go` | `#refN` stored in field; long refs → `Page.References[N]` |
| **Loading** (edit form / public render) | `dto.enhanceFromModel` → `replaceShortRefs`; `dynamicpage.transformShortRef` | `#refN` → long token via `Page.References` slice |
| **Resolving** (public page) | `dynamicpage.transformReferences` | long token → `<a href>` via `pageSvc.ListEnabledRoutesByRef` |

Regexes: `RefPattern`, `ShortRefPattern` in `controller/controller.go` **and** `refPattern` in `template/admin/page/page.js`. Change one → change both.

## 2. Two entry points for authoring

| Field type | Trigger | Modal behavior |
|------------|---------|----------------|
| `ReferenceSearch` (author, publisher, etc.) — has `data-field-type` | Type `#` in input | Modal opens directly with reference list (type pre-selected) |
| `TextArea` / `TextInput` (text, description, etc.) | Type `#` in textarea | Modal opens **first** with type selector (`#select-ref-type`); click "Select" → loads reference list |

The test covers both: author field = `ReferenceSearch` (Person), text field = `TextArea` (BlogPosting).

## 3. Admin edit → reference modal flow (HTMX)

1. User types `#` in field → `keyup` event in `page.js` calls `htmx.ajax(GET, /admin/page/reference:search?type=...)`
2. `adminpage/controller.go SearchReference` renders `search-reference.hbs` into `#modal-container`
3. User selects target page, fills `linkText`/`altText`, clicks Create/Update
4. `page.js setReference()` builds long token, inserts into field at cursor, closes modal

## 4. Public rendering flow

```
LoadPage → transformShortRef (expands #refN) → transformReferences
```

`transformReferences`:
- Extracts all long tokens from `data` fields
- Calls `pageSvc.ListEnabledRoutesByRef(refs)` → gets latest route + enabled state
- For each token: builds `<a href="route" alt="altText">linkText</a>` (or plain text if disabled/not found)
- Injects `data["references"]` map (longToken → resolved HTML)
- Renderer substitutes `references[longToken]` into field values

## 5. Preview

- Preview button (`page.js submitPreview()`) POSTs form to `/preview/<class>[/<id>]` on **hardcoded port 8080**
- Test workaround: navigate directly to `http://localhost:18080/preview/BlogPosting/<id>` (test server port)
- Preview uses `previewCtrl.InFlightPage` → reuses `dynamicpage.Render` with `disableAllLinks=true` (refs show as text, not links)

## 6. Reference edit (double-click)

- `page.js` attaches `dblclick` to `[ref-hook=true]` inputs
- Re-reads field value, finds token at cursor, parses `type/id/linkText/altText`
- Opens modal with `?type=...&id=...&linkText=...&altText=...` → pre-fills form
- User clicks Update → token replaced in field with new meta

## 7. Key files for debugging

| Area | File |
|------|------|
| Token regexes (Go/JS) | `controller/controller.go`, `template/admin/page/page.js` |
| Extract on save | `controller/adminpage/dto.go extractReferences()` |
| Expand on load | `controller/adminpage/dto.go enhanceFromModel()` + `dynamicpage/controller.go transformShortRef()` |
| Resolve to links | `controller/dynamicpage/controller.go transformReferences()` |
| Modal UI | `template/admin/page/search-reference.hbs`, `template/admin/page/page.js` |
| End-to-end test | `tests/09-references.spec.ts` |

## 8. Common pitfalls

- **Port mismatch in preview** — `page.js` hardcodes `:8080`; tests must use correct port.
- **Missing `data-field-type`** — without it, textarea `#` opens type selector instead of direct list.
- **Token format drift** — Go and JS regexes **must** match; any change breaks round-tripping.
- **Disabled target pages** — `transformReferences` renders plain text if target `enabled=false`.
- **No route** — if target has no route, link uses `/<schema>/<id>`; if disabled, shows linkText as text.