const { chromium } = require('playwright'),
  assert = require('node:assert/strict'),
  fs = require('node:fs');
const [url, token, item] = process.argv.slice(2);
(async () => {
  const browser = await chromium.launch({ headless: true });
  const p = await browser.newPage({ viewport: { width: 390, height: 844 } });
  p.setDefaultTimeout(7000);
  await p.context().addCookies([{ name: 'estoque_session', value: token, url }]);
  const errors = [];
  p.on('pageerror', (e) => {
    errors.push(e.message);
    console.error(e.message);
  });
  p.on('response', async (r) => {
    if (r.status() >= 400) console.error(r.status(), r.url(), (await r.text().catch(() => '')).slice(0, 200));
  });
  const field = (name, v) => p.fill('[name="' + name + '"]', v);
  const status = async (txt) => p.locator('.operation-feedback').filter({ hasText: txt }).waitFor();
  const layout = async () =>
    assert(
      await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1),
      'overflow ' + p.url(),
    );
  try {
    await p.goto(url + '/eventos/cadastro');
    await layout();
    await field('name', 'Festa VR');
    await field('venue', 'Salão');
    await field('service', new Date(Date.now() - 10800000).toISOString().slice(0, 16));
    await p.click('#evAdminEvent button:first-of-type');
    await status('Evento salvo');
    for (const [k, v] of Object.entries({
      units_per_package: '3',
      tare_g: '5',
      shelf_life_chilled_days: '3',
      shelf_life_frozen_days: '7',
      shelf_life_thawed_days: '2',
    }))
      await field(k, v);
    await p.fill('#evItemSearch', 'pizz');
    await p.click('#evItemLookup button');
    await p.click('#evAdminProduct button:not([type])');
    await status('Produto salvo');
    console.log('Cadastro OK');
    await p.goto(url + '/eventos');
    await p.selectOption('#evEvent', { label: 'Festa VR' });
    await p.click('[data-tab=produce]');
    await p.fill('#evSearch', 'mini');
    await p.click('#evLookup button');
    await p.selectOption('#evStorage', 'CONGELADO');
    await p.fill('#evCount', '2');
    await p.press('#evCount', 'Tab');
    await p.selectOption('#evMode', 'INDIVIDUAL');
    for (const w of await p.locator('[data-weight]').all()) await w.fill('205');
    assert.match(await p.innerText('#evTotal'), /6 unidades/);
    await layout();
    await p.click('#evProduce button[type=submit]');
    await status('Produção registrada');
    const [a, b] = (await p.innerText('#evProduceFeedback')).match(/PE-\d+/g);
    assert(b);
    await p.waitForSelector('#evProduce:not([data-busy])');
    await p.click('[data-tab=situation]');
    await p.locator('#evSituation').filter({ hasText: 'Vence em 7 dias' }).waitFor();
    assert.deepEqual((await p.locator('#evSituation tbody td').allTextContents()).slice(0, 5), [
      'Mini pizza',
      '2',
      '0',
      '0',
      '0',
    ]);
    await layout();
    await p.click('[data-tab=scan]');
    await p.evaluate(
      ([a, b]) => {
        const queue = [a, a, b];
        window.streamStarts = 0;
        const canvas = document.createElement('canvas');
        canvas.width = 160;
        canvas.height = 120;
        const ctx = canvas.getContext('2d');
        setInterval(() => ctx.fillRect(0, 0, 100, 100), 80);
        navigator.mediaDevices.getUserMedia = async () => {
          window.streamStarts++;
          return canvas.captureStream(10);
        };
        window.BarcodeDetector = class {
          async detect() {
            return queue.length ? [{ rawValue: queue.shift() }] : [];
          }
        };
      },
      [a, b],
    );
    await p.click('#evCamera');
    await p.waitForFunction(() => document.querySelectorAll('#evCodes .ev-line').length === 2);
    assert.equal(await p.evaluate(() => window.streamStarts), 1);
    await p.click('#scanCancel');
    await p.selectOption('#evEvent', '');
    assert.equal(await p.locator('#evCodes .ev-line').count(), 0);
    await p.selectOption('#evEvent', { label: 'Festa VR' });
    console.log('Câmera simulada OK');
    async function scan(action, codes, ok = true, seal = false) {
      await p.selectOption('#evAction', action);
      if (seal) await p.check('#evSeal');
      if (action === 'discard') await p.selectOption('#evReason', 'avaria');
      for (const c of codes) {
        await p.fill('#evCode', c);
        await p.click('#evAddCode');
        await p.locator('#evCodes').filter({ hasText: c }).waitFor();
      }
      const wait = p.waitForResponse(
        (r) => r.url().endsWith('/' + action) && r.request().method() === 'POST',
      );
      await p.click('#evScan button[type=submit]');
      const res = await wait;
      assert.equal(res.status(), 200);
      const rows = await res.json();
      assert.equal(rows.length, codes.length);
      assert(
        rows.every((x) => x.ok === ok),
        JSON.stringify(rows),
      );
      console.log(action, rows.length, ok);
      await p.waitForSelector('#evScan:not([data-busy])');
      if (ok) assert.equal(await p.locator('#evCodes .ev-line').count(), 0);
    }
    await scan('take-to-event', [a], false);
    await scan('thaw', [a, b]);
    await scan('thaw', [a], false);
    await scan('reprint', [a, b]);
    await scan('take-to-event', [a, b]);
    await scan('return', [a], false);
    await scan('return', [a], true, true);
    await scan('serve', [b]);
    await scan('discard', [a]);
    await p.click('[data-tab=situation]');
    await p.waitForFunction(
      () => document.querySelector('#evSituation tbody td:last-child')?.textContent === '—',
    );
    assert.deepEqual(await p.locator('#evSituation tbody td').allTextContents(), [
      'Mini pizza',
      '0',
      '0',
      '1',
      '1',
      '—',
    ]);
    await layout();
    await p.setViewportSize({ width: 1440, height: 900 });
    await layout();
    await p.goto(url + '/eventos/cadastro');
    await p.click('#evAdminEvents button');
    await p.waitForSelector('#evExport');
    await layout();
    const dl = p.waitForEvent('download');
    await p.click('#evExport');
    const csv = fs.readFileSync(await (await dl).path(), 'utf8');
    for (const label of ['SERVIDA', 'DESCARTADA', 'RETORNADA']) {
      assert(csv.includes(label), csv);
      assert((await p.innerText('#evSummary')).includes(label));
    }
    assert(csv.includes('avaria'));
    assert(csv.includes('"PRODUZIDA";"";"2";"6";"400"'));
    console.log(csv);
    await p.selectOption('[name=status]', 'ENCERRADO');
    await p.click('#evAdminEvent button:first-of-type');
    await status('Evento salvo');
    await p.locator('#evAdminEvents').filter({ hasText: 'ENCERRADO' }).waitFor();
    await p.goto(url + '/eventos');
    await p.waitForSelector('#evEvent option', { state: 'attached' });
    assert.equal(await p.locator('#evEvent option').count(), 1);
    console.log('Encerramento OK');
    assert.deepEqual(errors, []);
  } catch (e) {
    console.error(p.url(), (await p.locator('body').innerText()).slice(-600));
    throw e;
  } finally {
    await browser.close();
  }
})().catch((e) => {
  console.error(e);
  process.exitCode = 1;
});
