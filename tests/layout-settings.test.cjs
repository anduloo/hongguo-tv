const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const { create, read, write, key } = require('../core/cmd/hongguotv/ui/layout-settings.js');

function storage(initial) {
  const values = Object.assign({}, initial);
  return {
    getItem(name) { return Object.prototype.hasOwnProperty.call(values, name) ? values[name] : null; },
    setItem(name, value) { values[name] = String(value); },
    values
  };
}

test('layout defaults to desktop and rejects invalid persisted values', () => {
  assert.equal(read(storage()), 'desktop');
  assert.equal(read(storage({ [key]: 'cinema' })), 'desktop');
});

test('layout selection persists and is restored by a new controller', () => {
  const store = storage();
  const states = [];
  const settings = create({ storage: store, render: state => states.push(state.mode) });
  assert.deepEqual(states, ['desktop']);
  assert.equal(settings.choose('tv'), true);
  assert.equal(settings.mode(), 'tv');
  assert.equal(read(store), 'tv');
  assert.equal(create({ storage: store }).mode(), 'tv');
});

test('storage failures do not report a successful layout change', () => {
  const broken = { getItem() { throw new Error('blocked'); }, setItem() { throw new Error('blocked'); } };
  assert.equal(read(broken), 'desktop');
  assert.equal(write(broken, 'tv'), false);
  const states = [];
  const settings = create({ storage: broken, render: state => states.push(state.mode) });
  assert.equal(settings.choose('tv'), false);
  assert.deepEqual(states, ['desktop']);
  assert.equal(write(storage(), 'auto'), false);
});

test('Android preference survives changing WebView origins', () => {
  let saved = 'desktop';
  const bridge = {
    readLayout: () => saved,
    writeLayout: value => { saved = value; }
  };
  const oldOrigin = storage(), newOrigin = storage();
  const settings = create({ bridge, storage: oldOrigin });
  assert.equal(settings.choose('tv'), true);
  assert.equal(create({ bridge, storage: newOrigin }).mode(), 'tv');
  assert.deepEqual(oldOrigin.values, {});
  assert.deepEqual(newOrigin.values, {});
  bridge.writeLayout = () => { throw new Error('save failed'); };
  assert.equal(settings.choose('desktop'), false);
  assert.equal(settings.mode(), 'tv');
});

test('TV layout is wired into UI markup, i18n and native preference bridge', () => {
  const html = fs.readFileSync(require.resolve('../core/cmd/hongguotv/ui/index.html'), 'utf8');
  assert.match(html, /<script src="\/layout-settings\.js"><\/script>/);
  assert.match(html, /class="layout-action[^"]*"[^>]*data-mode="tv"/);
  assert.match(html, /id="layout-state"/);
  const app = fs.readFileSync(require.resolve('../core/cmd/hongguotv/ui/app.js'), 'utf8');
  assert.match(app, /window\.HongguoLayoutSettings\.create/);
  assert.match(app, /document\.body\.setAttribute\('data-layout', data\.mode\)/);
  assert.match(app, /layoutSettings\.mode\(\) === 'tv'/);
  const css = fs.readFileSync(require.resolve('../core/cmd/hongguotv/ui/app.css'), 'utf8');
  assert.match(css, /body\[data-layout="tv"\] \.side-nav/);
  const zh = fs.readFileSync(require.resolve('../core/cmd/hongguotv/ui/locales/zh-CN.js'), 'utf8');
  assert.match(zh, /settings\.layoutTv/);
  const prefs = fs.readFileSync(require.resolve('../android/app/src/main/java/rocks/aston/hongguotv/PlaybackPreferences.java'), 'utf8');
  assert.match(prefs, /String readLayout\(\)/);
  assert.match(prefs, /void writeLayout\(String value\)/);
});
