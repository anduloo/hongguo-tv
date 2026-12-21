(function (root) {
  'use strict';

  var KEY = 'hongguo-tv-layout';
  var DESKTOP = 'desktop';
  var TV = 'tv';

  function valid(value) { return value === DESKTOP || value === TV; }

  function read(storage) {
    try {
      var value = storage && storage.getItem(KEY);
      return valid(value) ? value : DESKTOP;
    } catch (ignored) {
      return DESKTOP;
    }
  }

  function write(storage, value) {
    if (!valid(value)) return false;
    try {
      if (!storage || typeof storage.setItem !== 'function' || typeof storage.getItem !== 'function') return false;
      storage.setItem(KEY, value);
      return storage.getItem(KEY) === value;
    } catch (ignored) {
      return false;
    }
  }

  function create(options) {
    options = options || {};
    var storage = options.storage;
    var bridge = options.bridge;
    if (bridge && typeof bridge.readLayout === 'function' && typeof bridge.writeLayout === 'function') {
      storage = {
        getItem: function () { return bridge.readLayout(); },
        setItem: function (key, value) { bridge.writeLayout(value); }
      };
    }
    var mode = read(storage);
    function render() {
      if (typeof options.render === 'function') options.render({ mode: mode });
    }
    render();
    return {
      mode: function () { return mode; },
      choose: function (value) {
        if (!valid(value) || !write(storage, value)) return false;
        mode = value;
        render();
        return true;
      }
    };
  }

  var api = { create: create, read: read, write: write, key: KEY };
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  else root.HongguoLayoutSettings = api;
}(this));
