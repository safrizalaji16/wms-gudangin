# Gudangin WMS frontend

React 19 and Vite, in plain JavaScript. See the [main README](../README.md) for the full setup.

```bash
npm ci
npm run dev          # http://localhost:5173, passes /api on to http://localhost:3000
npm run test:run     # all tests once; npm test keeps watching
npm run lint
npm run build
```

Settings are in [.env.example](.env.example). Neither variable is needed when the backend runs on port 3000.

## Structure

| Folder | Content |
|---|---|
| `src/pages` | Pages. `pageConfigs.js` describes the master data pages, `transactionPageConfigs.js` the four transaction pages |
| `src/components` | Shared components |
| `src/hooks` | `useResource` loads one resource, `usePagedList` loads a list and keeps its page, sorting and filters in the URL |
| `src/services` | One function per API call |
| `src/libs` | HTTP client, session cookies and dialogs |
| `src/utils` | Formatting, labels, roles and error messages |
| `src/test` | Tests. `fakeApi.js` answers API calls |

To add a column, form field or filter to a master data or transaction page, change its config, not the page.
