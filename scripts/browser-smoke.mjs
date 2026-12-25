#!/usr/bin/env node
// Headless browser smoke test of every page, on a desktop and a phone screen.
//
//   mock mode (default)  the API is replaced by fixtures. Proves the interface only.
//   real mode            needs SMOKE_API_URL, SMOKE_EMAIL and SMOKE_PASSWORD of an
//                        isolated OWNER test account. Reads only; writes no records.
//
// Playwright is not a dependency of this project. Install it anywhere and point
// SMOKE_TOOLS_DIR to that folder:
//
//   npm install --prefix /tmp/gudangin-browser-tools playwright
//   npx --prefix /tmp/gudangin-browser-tools playwright install chromium
//   node scripts/browser-smoke.mjs
//
// SMOKE_BROWSER_PATH uses an installed Chromium instead of the downloaded one.
import { createRequire } from 'node:module';
import { pathToFileURL, fileURLToPath } from 'node:url';
import path from 'node:path';
import fs from 'node:fs/promises';
import assert from 'node:assert/strict';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const mode = process.env.SMOKE_MODE || 'mock';
const isMock = mode === 'mock';
assert(['mock', 'real'].includes(mode), 'SMOKE_MODE must be mock or real');
const api = process.env.SMOKE_API_URL;
if (!isMock) {
  assert(api && process.env.SMOKE_EMAIL && process.env.SMOKE_PASSWORD,
    'Real mode requires SMOKE_API_URL, SMOKE_EMAIL and SMOKE_PASSWORD (isolated test account only)');
}
const email = isMock ? 'mock@example.test' : process.env.SMOKE_EMAIL;
const password = isMock ? 'mock-valid-password' : process.env.SMOKE_PASSWORD;

const toolsDir = process.env.SMOKE_TOOLS_DIR || '/tmp/gudangin-browser-tools';
const { chromium } = createRequire(path.resolve(toolsDir, 'package.json'))('playwright');
const out = path.resolve(root, process.env.SMOKE_OUTPUT || `.verification/browser-smoke-${mode}`);
await fs.mkdir(out, { recursive: true });

const INVALID_LOGIN = 'invalid login is refused';
const viewports = [
  { name: 'desktop', width: 1440, height: 1000 },
  { name: 'mobile', width: 390, height: 844 },
];
const pages = [
  ['/', 'Dasbor'],
  ['/inbound', 'Barang Masuk'],
  ['/outbound', 'Barang Keluar'],
  ['/stock-adjustments', 'Penyesuaian Stok'],
  ['/stock-opnames', 'Stok Opname'],
  ['/stock', 'Laporan Stok'],
  ['/stock/products', 'Stok per Produk'],
  ['/stock/mutations', 'Mutasi Stok'],
  ['/products', 'Produk'],
  ['/suppliers', 'Pemasok'],
  ['/customers', 'Pelanggan'],
  ['/warehouses', 'Gudang'],
  ['/users', 'Pengguna'],
  ['/audit-logs', 'Log Audit'],
];
const forms = [
  ['/inbound/create', 'Buat Barang Masuk'],
  ['/outbound/create', 'Buat Barang Keluar'],
  ['/stock-adjustments/create', 'Buat Penyesuaian Stok'],
  ['/stock-opnames/create', 'Buat Stok Opname'],
];

const id = '11111111-1111-4111-8111-111111111111';
const now = '2026-10-07T08:00:00Z';
const user = { id, name: 'MOCK Owner', email, roleCode: 'OWNER', isActive: true, createdAt: now };
const inbound = {
  trxInPK: id, trxInNo: 'MOCK-IN-1', trxInDate: '2026-10-07', supplierName: 'MOCK Supplier', warehouseName: 'MOCK Warehouse',
  status: 'ACTIVE', createdAt: now, details: [{ trxInDPK: id, productSku: 'MOCK-001', productName: 'MOCK Product', totalPcs: 25 }],
};
const paged = (items) => ({ items, total: items.length, page: 1, limit: 10, totalPages: items.length ? 1 : 0 });
const masterData = {
  '/api/products': [{ productPK: id, productName: 'MOCK Product', sku: 'MOCK-001', pcsPerDus: 12, minStockPcs: 0 }],
  '/api/suppliers': [{ supplierPK: id, supplierName: 'MOCK Supplier' }],
  '/api/customers': [{ customerPK: id, customerName: 'MOCK Customer' }],
  '/api/warehouses': [{ warehousePK: id, warehouseName: 'MOCK Warehouse' }],
  '/api/stock': [{ stockId: id, productId: id, productName: 'MOCK Product', productSku: 'MOCK-001', warehouseId: id, warehouseName: 'MOCK Warehouse', qtyDus: 2, qtyPcs: 1, totalPcs: 25 }],
};
const fixtures = {
  ...masterData,
  '/api/auth/me': user,
  '/api/dashboard': {
    totals: { products: 1, warehouses: 1, suppliers: 1, customers: 1, stockPcs: 25, lowStock: 1, emptyStock: 0 },
    lowStock: [{ productId: id, productSku: 'MOCK-001', productName: 'MOCK Product', totalPcs: 25, minStockPcs: 30 }],
    movement: [{ date: '2026-10-06', inPcs: 0, outPcs: 0 }, { date: '2026-10-07', inPcs: 30, outPcs: 5 }],
    movementDays: 2, recentInbound: [inbound], recentOutbound: [],
  },
  '/api/inbound': paged([inbound]),
  '/api/outbound': paged([]),
  '/api/stock-adjustments': paged([]),
  '/api/stock-opnames': paged([]),
  '/api/stock/mutations': paged([]),
  '/api/users': paged([user]),
  '/api/audit-logs': paged([]),
};

const report = {
  startedAt: new Date().toISOString(),
  mode,
  scope: isMock
    ? 'REAL BROWSER, MOCKED API. Interface only; NOT evidence that the backend works.'
    : 'REAL BROWSER, REAL API. Login, navigation and reading only.',
  checks: [],
  events: [],
  screenshots: [],
  limitations: [
    'Overflow checks and screenshots are not a complete visual or accessibility audit.',
    'No record is created, changed or cancelled.',
    'Role limits, token expiry and detail pages are outside this test.',
  ],
};

const isLogin = (url) => url.pathname === '/login';

async function answerFromFixtures(route, record) {
  const request = route.request();
  const { pathname } = new URL(request.url());
  if (pathname === '/api/auth/login' && request.method() === 'POST') {
    return request.postDataJSON()?.password === password
      ? route.fulfill({ json: { success: true, data: { token: 'MOCK-NOT-A-REAL-JWT', user } } })
      : route.fulfill({ status: 401, json: { success: false, message: 'MOCK invalid credentials' } });
  }
  if (request.method() === 'GET' && Object.hasOwn(fixtures, pathname)) {
    const rows = masterData[pathname];
    const meta = rows && { total: rows.length, page: 1, limit: 10 };
    return route.fulfill({ json: { success: true, data: fixtures[pathname], meta } });
  }
  record({ type: 'missing-fixture', text: `${request.method()} ${pathname}` });
  return route.fulfill({ status: 501, json: { success: false, message: 'No fixture for this endpoint' } });
}

async function checkLayout(page) {
  const { width, scrollWidth, main } = await page.evaluate(() => ({
    width: innerWidth,
    scrollWidth: document.documentElement.scrollWidth,
    main: document.querySelector('main')?.getBoundingClientRect().toJSON(),
  }));
  assert(scrollWidth <= width + 1, `The page scrolls sideways: ${scrollWidth}px on a ${width}px screen`);
  assert(main?.width > 0 && main.left >= -1, 'The main content is outside the screen');
}

async function testViewport(browser, baseURL, viewport) {
  let phase = 'setup';
  const record = (event) => report.events.push({ viewport: viewport.name, phase, ...event });
  const context = await browser.newContext({ viewport: { width: viewport.width, height: viewport.height }, locale: 'id-ID' });
  const page = await context.newPage();
  page.setDefaultTimeout(8000);
  page.on('pageerror', (error) => record({ type: 'pageerror', text: error.message }));
  page.on('console', (message) => {
    if (['error', 'warning'].includes(message.type())) record({ type: `console-${message.type()}`, text: message.text() });
  });
  page.on('requestfailed', (request) => {
    // Leaving a page cancels the requests it still waits for.
    if (request.failure()?.errorText !== 'net::ERR_ABORTED') record({ type: 'requestfailed', text: `${request.url()} ${request.failure()?.errorText}` });
  });
  page.on('response', (response) => {
    if (response.status() >= 400) record({ type: 'http-error', text: `${response.status()} ${response.url()}` });
  });
  if (isMock) await context.route('**/api/**', (route) => answerFromFixtures(route, record));

  const button = (name) => page.getByRole('button', { name, exact: true });
  const heading = (name) => page.getByRole('heading', { name, exact: true }).first();
  const hasCookie = async (...names) => (await context.cookies()).some((cookie) => names.includes(cookie.name));
  const openMenu = () => (viewport.name === 'mobile' ? button('Buka navigasi').click() : undefined);

  async function check(name, run) {
    phase = name;
    const start = Date.now();
    const result = { name: `${viewport.name}: ${name}`, status: 'pass' };
    try {
      await run();
    } catch (error) {
      Object.assign(result, { status: 'fail', error: error.message });
    }
    report.checks.push({ ...result, ms: Date.now() - start });
  }
  async function finishPage(name) {
    await page.waitForLoadState('networkidle');
    const file = `${viewport.name}-${name.replaceAll('/', '-')}.png`;
    await page.screenshot({ path: path.join(out, file), fullPage: true });
    report.screenshots.push(file);
    await checkLayout(page);
  }
  async function submitLogin(secret) {
    await page.locator('input[name=email]').fill(email);
    await page.locator('input[name=password]').fill(secret);
    const response = page.waitForResponse((r) => r.url().includes('/auth/login') && r.request().method() === 'POST');
    await button('Masuk').click();
    return (await response).status();
  }

  for (const [route] of [...pages, ...forms, ['/account']]) {
    await check(`${route} needs a login`, async () => {
      await page.goto(baseURL + route);
      await page.waitForURL(isLogin);
      await button('Masuk').waitFor();
    });
  }
  await check('login form requires an email', async () => {
    await page.goto(`${baseURL}/login`);
    await button('Masuk').click();
    assert(await page.locator('input[name=email]').evaluate((input) => input.validity.valueMissing));
    await finishPage('login');
  });
  await check(INVALID_LOGIN, async () => {
    assert.equal(await submitLogin('intentionally-invalid-smoke-password'), 401);
    await page.getByText('Tidak bisa masuk').waitFor();
    assert(isLogin(new URL(page.url())), 'A refused login must stay on the login page');
    assert(!await hasCookie('wms_token'), 'A refused login must not save a token');
  });
  await check('login opens the page that was asked for', async () => {
    await page.goto(`${baseURL}/account`);
    assert.equal(await submitLogin(password), 200);
    await page.waitForURL(`${baseURL}/account`);
    await heading('Akun Saya').waitFor();
    assert(await hasCookie('wms_token'), 'Login must save the token');
  });
  for (const [route, title] of pages) {
    await check(`${route} opens from the menu`, async () => {
      // Recover when the previous page failed, so the others are still tested.
      if (!await page.locator('nav').count()) await page.goto(`${baseURL}/`);
      await openMenu();
      await page.locator(`nav a[href="${route}"]`).click();
      await page.waitForURL(baseURL + route);
      await heading(title).waitFor();
      assert.equal(await page.locator('.sidebar.open').count(), 0, 'The menu must close after navigation');
      await finishPage(route === '/' ? 'dashboard' : route.slice(1));
    });
  }
  for (const [route, title] of forms) {
    await check(`${route} adds and removes rows`, async () => {
      await page.goto(baseURL + route);
      await heading(title).waitFor();
      const removeButtons = page.getByRole('button', { name: /^Hapus barang \d+$/ });
      await button('Tambah Baris').click();
      assert.equal(await removeButtons.count(), 2);
      await removeButtons.last().click();
      assert.equal(await removeButtons.count(), 1);
      await finishPage(route.slice(1));
    });
  }
  await check('/account shows the profile', async () => {
    await page.goto(`${baseURL}/account`);
    await heading('Akun Saya').waitFor();
    await finishPage('account');
  });
  await check('an unknown address returns to the dashboard', async () => {
    await page.goto(`${baseURL}/smoke-unknown`);
    await page.waitForURL(`${baseURL}/`);
    await heading('Dasbor').waitFor();
    await page.waitForLoadState('networkidle');
  });
  await check('logout closes the application', async () => {
    await openMenu();
    await button('Keluar').click();
    await button('Masuk').waitFor();
    assert(isLogin(new URL(page.url())), 'Logout must stay on the login page');
    assert(!await hasCookie('wms_token', 'wms_user'), 'Logout must clear the session');
    await page.goto(`${baseURL}/products`);
    await page.waitForURL(isLogin);
  });
  await context.close();
}

function markdown({ summary, checks, limitations }) {
  const row = ({ name, status, error }) =>
    `| ${name} | ${status.toUpperCase()}${error ? `: ${error.replaceAll('|', '\\|').replaceAll('\n', ' ')}` : ''} |`;
  return [
    `# Browser smoke: ${mode}`, `**${report.scope}**`, `Passed ${summary.passed} of ${summary.total} checks.`,
    ['| Check | Result |', '|---|---|', ...checks.map(row)].join('\n'),
    '## Limitations', limitations.map((text) => `- ${text}`).join('\n'), 'Full details: report.json.',
  ].join('\n\n') + '\n';
}

let server;
let browser;
try {
  // Only for this process: the frontend config and .env stay as they are.
  process.env.VITE_API_URL = '/api';
  // Tailwind looks for its config in the working directory.
  process.chdir(path.join(root, 'frontend'));
  const { createServer } = await import(pathToFileURL(path.join(root, 'frontend/node_modules/vite/dist/node/index.js')));
  server = await createServer({
    root: path.join(root, 'frontend'),
    logLevel: 'error',
    server: {
      host: '127.0.0.1',
      port: Number(process.env.SMOKE_PORT || 15174),
      strictPort: true,
      proxy: { '/api': { target: api || 'http://127.0.0.1:1', changeOrigin: true } },
    },
  });
  await server.listen();
  const baseURL = `http://127.0.0.1:${server.httpServer.address().port}`;
  browser = await chromium.launch({ executablePath: process.env.SMOKE_BROWSER_PATH || undefined });
  report.browser = browser.version();
  await Promise.all(viewports.map((viewport) => testViewport(browser, baseURL, viewport)));
} catch (error) {
  report.checks.push({ name: 'setup', status: 'fail', error: error.stack });
} finally {
  await browser?.close();
  await server?.close();
}

// The refused login answers 401 on purpose.
const unexpected = report.events.filter(({ phase }) => phase !== INVALID_LOGIN);
report.checks.push({
  name: 'no console, network or page errors',
  status: unexpected.length ? 'fail' : 'pass',
  // report.json lists all of them.
  error: unexpected.slice(0, 10).map(({ viewport, phase, type, text }) => `[${viewport}: ${phase}] ${type} ${text}`).join('\n') || undefined,
});
const failures = report.checks.filter(({ status }) => status === 'fail');
report.finishedAt = new Date().toISOString();
report.summary = { total: report.checks.length, passed: report.checks.length - failures.length, failed: failures.length, screenshots: report.screenshots.length };
await fs.writeFile(path.join(out, 'report.json'), JSON.stringify(report, null, 2));
await fs.writeFile(path.join(out, 'report.md'), markdown(report));
console.log(JSON.stringify({ output: out, mode, ...report.summary, failures: failures.map(({ name, error }) => ({ name, error })) }, null, 2));
process.exitCode = failures.length ? 1 : 0;
