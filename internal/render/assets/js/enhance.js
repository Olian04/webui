// Progressive enhancement. Every control in the page is a real link or form and
// the app works with this file switched off; the script changes how much of the
// page a followed link replaces, and adds a few conveniences that need script.
//
// The rule that decides what a click does: a link to a DIFFERENT path is a
// navigation and is left alone (the browser handles it). A link to the SAME path with different arguments,
// inside a panel, belongs to that panel, so only that panel is replaced.
(function () {
  'use strict';

  var VIEW_HEADER = 'X-Webui-View';
  var inflight = new Map();

  function $(selector, root) {
    return (root || document).querySelector(selector);
  }
  function $$(selector, root) {
    return Array.prototype.slice.call((root || document).querySelectorAll(selector));
  }
  function viewSelector(id) {
    return '[data-view="' + CSS.escape(id) + '"]';
  }

  // What this script changes without a navigation is said once, in words, in a status region that the page has and that is empty until then, so that a reader
  // whom a panel that was replaced tells nothing is told that it was, and what it holds now.
  function announce(text) {
    var region = $('[data-announce]');
    if (!region) return;
    region.textContent = '';
    setTimeout(function () {
      region.textContent = text;
    }, 60);
  }

  // A panel in words: its title, and how much of it is shown when it says (a table's range).
  function describeView(view, what) {
    var title = $('.panel-title', view);
    var info = $('.pager-info', view);
    return (title ? title.textContent.trim() : view.hasAttribute('data-toolbar') ? 'Toolbar' : 'Panel') + ' ' + what + (info ? ': ' + info.textContent.trim() : '');
  }

  // The focus of a panel that was replaced while it was in it goes to the new panel's title, which is where a reader starts reading it, and not to the page.
  function refocus(next) {
    var title = $('.panel-title', next);
    if (!title) return;
    title.tabIndex = -1;
    title.focus({ preventScroll: true });
  }

  /* ------------------------------ status bar ------------------------------ */

  // The honesty bar: say what is in flight, and what the screen now shows.
  function status(method, url, note) {
    var m = $('[data-method]');
    var u = $('[data-url]');
    var n = $('[data-netmsg]');
    var log = $('[data-netlog]');
    if (m) m.textContent = method;
    if (u) u.textContent = url;
    if (n) n.textContent = note || '';
    if (log) log.classList.toggle('on', !!note);
  }

  // How the page came to be. The server says when it built the HTML and how long it took; the
  // browser says how long it took to get and show it, and says "stale page" when what it was given is old.
  // When the HTML was built is not shown with script: it is what the badge is worked out from, and a reader
  // has nothing to do with it unless it is wrong, which the badge says. Without script it is shown, since
  // nothing else can say it.
  // A page is built for each request and sent with no-store, so one that arrives long after it
  // was built was not built for this request: a cache or a proxy between here and the server
  // answered, or this computer's clock is not the server's. The clock is why this only says so.
  var STALE_MS = 15000;

  function ago(ms) {
    var s = Math.round(ms / 1000);
    if (s < 2) return 'just now';
    if (s < 60) return s + ' s ago';
    var m = Math.floor(s / 60);
    if (m < 60) return m + ' min ago';
    return Math.floor(m / 60) + ' h ago';
  }
  function builtAt() {
    var el = $('[data-built]');
    var at = el ? new Date(el.getAttribute('datetime')) : null;
    return at && !isNaN(at.getTime()) ? at : null;
  }
  function stale(reason) {
    var badge = $('[data-stale]');
    if (!badge) return;
    badge.textContent = reason ? 'stale page' : '';
    badge.title = reason || '';
    badge.hidden = !reason;
  }
  // Whether what is on screen was built for the request that brought it.
  function checkFresh(source) {
    var at = builtAt();
    if (!at) return;
    var age = Date.now() - at.getTime();
    if (age > STALE_MS) {
      stale(
        'This ' + source + ' was built ' + ago(age) + ', before it was asked for. A cache or a proxy between the server and here may have answered, or this computer\'s clock differs from the server\'s.',
      );
    } else {
      stale('');
    }
  }
  function millis(ms) {
    return (ms < 10 ? ms.toFixed(1) : Math.round(ms)) + ' ms';
  }
  // The page took ms from the request to being loaded, which the server's render time is part of: the delivery is the
  // rest (the network, the assets and the browser), so the two add up.
  function loaded(ms) {
    var el = $('[data-loaded]');
    var build = $('[data-build]');
    if (!el) return;
    var render = build ? parseFloat(build.textContent) : 0;
    if (isNaN(render)) render = 0;
    var delivery = Math.max(ms - render, 0);
    el.textContent = millis(delivery);
    el.hidden = false;
    var group = $('[data-timing]');
    if (group) {
      group.title =
        'The server took ' + millis(render) + ' to build this page. Delivery took ' + millis(delivery) +
        ': the network, the assets and the browser, until the page was loaded. ' + millis(render + delivery) + ' in all.';
    }
  }
  // A panel that was fetched again says how it came to be in elements that follow it, each saying which element of the bar it replaces
  // (data-replaces, a selector): they are put in their places, and the bar says the latest.
  function noteResponse(fragment, took) {
    fragment.querySelectorAll('[data-oob] > [data-replaces]').forEach(function (el) {
      var old = $(el.getAttribute('data-replaces'));
      el.removeAttribute('data-replaces');
      if (old) old.replaceWith(el);
    });
    if ($('[data-built]')) checkFresh('panel');
    loaded(took);
  }
  // A page that is sent as it is built ends with a mark, which hides the spinner and the "loading" in the bar
  // (see .arriving). A page that ends without it was cut short: the connection broke, or the server stopped. The
  // browser says it is done, so what the page says must not still be waiting.
  function endArrival() {
    var spinner = $('.arriving');
    if (!spinner || $('.arrived')) return;
    spinner.remove();
    var loading = $('.status-loading');
    if (!loading) return;
    var badge = document.createElement('span');
    badge.className = 'sb-badge tone-warn';
    badge.title = 'The page ended before all of it arrived. Refresh to try again.';
    badge.textContent = 'incomplete';
    loading.className = 'status-meta';
    loading.textContent = '';
    loading.appendChild(badge);
  }
  function startStatus() {
    var nav = performance.getEntriesByType ? performance.getEntriesByType('navigation')[0] : null;
    if (nav && nav.transferSize === 0 && nav.decodedBodySize > 0 && nav.type !== 'reload') {
      stale('The browser showed this page from its own cache, so it may not be what the server would send now.');
    } else {
      checkFresh('page');
    }
    function done() {
      var n = performance.getEntriesByType ? performance.getEntriesByType('navigation')[0] : null;
      if (n && n.loadEventEnd > 0) loaded(n.loadEventEnd - n.startTime);
    }
    if (document.readyState === 'complete') setTimeout(done, 0);
    else addEventListener('load', function () { setTimeout(done, 0); });
    // A page restored from the back-forward cache is the one that was left, not a new request.
    addEventListener('pageshow', function (e) {
      if (!e.persisted) return;
      stale('This page was restored as it was left, so it may not be what the server would send now.');
    });
  }

  /* -------------------------------- toasts -------------------------------- */

  // Toasts the server rendered (a saved form, a rejected one) are put in again once the page has loaded, since a live region is announced for what is added
  // to it and not for what it held when the page was drawn. One that says that something went well goes by itself, after long enough to read it; one that
  // says that something went wrong, or to be aware of, stays until it is dismissed, since a message about a failure is the one that must not be missed. The time
  // left is kept while one is hovered or has focus, so a message being read does not vanish under the pointer. The button works without script (see
  // .toast-close-nojs).
  var TOAST_MS = 8000;

  function leaveToast(el) {
    el.classList.add('out');
    setTimeout(function () {
      el.remove();
    }, 220);
  }

  function watchToast(el) {
    if (el.classList.contains('tone-bad') || el.classList.contains('tone-warn')) return;
    var left = TOAST_MS;
    var since = 0;
    var timer = 0;
    function run() {
      since = Date.now();
      timer = setTimeout(function () {
        leaveToast(el);
      }, left);
    }
    function hold() {
      if (!timer) return;
      clearTimeout(timer);
      timer = 0;
      left -= Date.now() - since;
    }
    el.addEventListener('mouseenter', hold);
    el.addEventListener('focusin', hold);
    el.addEventListener('mouseleave', function () {
      if (!timer && !el.matches(':focus-within')) run();
    });
    el.addEventListener('focusout', function () {
      if (!timer && !el.matches(':hover')) run();
    });
    run();
  }

  function dismissToasts() {
    var region = $('[data-toasts]');
    if (!region) return;
    $$('.toast', region).forEach(function (toast) {
      var again = toast.cloneNode(true);
      toast.remove();
      setTimeout(function () {
        region.appendChild(again);
        watchToast(again);
      }, 150);
    });
  }

  document.addEventListener('click', function (e) {
    var button = e.target.closest('[data-toast-dismiss]');
    if (!button) return;
    var toast = button.closest('.toast');
    var focused = toast.contains(document.activeElement);
    leaveToast(toast);
    if (focused) {
      var main = $('main');
      if (main) main.focus(); // the button the focus was on is gone: it goes to where the page's content starts, not to nothing
    }
  });

  /* ------------------------------ panel refresh --------------------------- */

  // While one panel reloads it says so with aria-busy, which the stylesheet draws as its rows pulsing and out of reach, and nothing else moves: the rows are
  // the ones that were there, and a request that fails leaves them as they were. This says "this panel is reloading"; a whole-page fade would say "the page moved".

  // The same URL, asking for one panel. Returns the panel element, or throws
  // when the answer is anything but that panel: the caller falls back to a
  // plain navigation, which is what the link was all along.
  async function fetchView(id, href, signal, marker) {
    marker = marker || 'data-view'; // a panel, or the set of tabs, which is named by its own attribute
    var started = performance.now();
    var res = await fetch(href, {
      headers: { [VIEW_HEADER]: id, Accept: 'text/html' },
      credentials: 'same-origin',
      signal: signal,
    });
    var type = res.headers.get('Content-Type') || '';
    if (!res.ok || res.redirected || type.indexOf('text/html') !== 0) throw new Error('unexpected response');
    var tpl = document.createElement('template');
    tpl.innerHTML = await res.text(); // our own markup, from our own origin
    var next = tpl.content.firstElementChild;
    if (!next || next.getAttribute(marker) !== id) throw new Error('not that panel');
    noteResponse(tpl.content, performance.now() - started);
    return next;
  }

  async function refreshView(id, href, push) {
    var el = $(viewSelector(id));
    if (!el) return false;

    var previous = inflight.get(id);
    if (previous) previous.abort();
    var ctl = new AbortController();
    inflight.set(id, ctl);

    el.setAttribute('aria-busy', 'true');
    status('GET', href, 'panel ' + id);
    try {
      var hadFocus = el.contains(document.activeElement);
      var next = await fetchView(id, href, ctl.signal);
      var hold = feedHold(el, false);
      el.replaceWith(next);
      if (hold) hold(next);
      if (hadFocus) refocus(next);
      announce(describeView(next, 'updated'));
      if (push) moveTo(href);
      settle(href, next);
    } catch (err) {
      if (err && err.name === 'AbortError') return true; // a newer request took over
      location.href = href;
    } finally {
      if (inflight.get(id) === ctl) inflight.delete(id);
    }
    return true;
  }

  /* ------------------------ a panel that is not final ---------------------- */

  // A panel whose Load said that it is not final (a job that it shows is still going) has data-refresh-after, the seconds to wait, and says so in its head.
  // It is asked for again after that, the same GET with the header that asks for one panel, and replaced by the answer, which says so again or does not: the
  // server ends the loop by not saying it, and script has no end of its own. A poll is not a navigation: the address does not move, nothing is pushed, and
  // the panels around it have nothing new to say. It waits while the tab is hidden, and while focus is in the panel, which a reader or someone typing would
  // lose; and a request that fails ends it, with the panel as it was, which still says to reload.
  var armed = new WeakSet();

  function armRefresh(scope) {
    $$('[data-view][data-refresh-after]', scope).concat(scope.matches && scope.matches('[data-view][data-refresh-after]') ? [scope] : []).forEach(function (el) {
      if (armed.has(el)) return;
      armed.add(el);
      var secs = parseInt(el.getAttribute('data-refresh-after'), 10);
      if (secs > 0) setTimeout(function () { pollView(el, secs); }, secs * 1000);
    });
  }

  // A feed is a box that scrolls (data-feed on it, which says which end is the live one: "top" when the newest is on top, "bottom" when it is last), and it is replaced whole, by a poll or by
  // "Load earlier", which asks for the panel again at an address that shows more. The reader's place must survive that, and it is kept by what they were looking at and not by a number: at
  // the live end, the replacement is at the live end, so a log is followed; anywhere else, the first item that is in view (data-key) is put back at the offset it was at, so what arrives
  // above it, or below it, does not move it. With animate, an item that was not there before fades in, and nothing else moves.
  function feedHold(el, animate) {
    var list = $('[data-feed]', el);
    if (!list) return null;
    var live = list.getAttribute('data-feed');
    var edge = live === 'top' ? list.scrollTop : list.scrollHeight - list.scrollTop - list.clientHeight;
    var atLive = edge <= 24;
    var box = list.getBoundingClientRect();
    var keys = $$('li[data-key]', list);
    var known = keys.map(function (i) { return i.getAttribute('data-key'); });
    var anchor = null, offset = 0;
    if (!atLive) {
      for (var i = 0; i < keys.length; i++) {
        var at = keys[i].getBoundingClientRect();
        if (at.bottom > box.top) { anchor = known[i]; offset = at.top - box.top; break; }
      }
    }
    var was = list.scrollTop;
    return function (next) {
      var now = $('[data-feed]', next);
      if (!now) return;
      now.setAttribute('data-placed', '');
      if (animate) {
        $$('li[data-key]', now).forEach(function (i) {
          if (known.indexOf(i.getAttribute('data-key')) < 0) i.classList.add('feed-new');
        });
      }
      if (atLive) {
        now.scrollTop = live === 'top' ? 0 : now.scrollHeight;
        return;
      }
      var hit = anchor === null ? null : $$('li[data-key]', now).filter(function (i) { return i.getAttribute('data-key') === anchor; })[0];
      if (hit) now.scrollTop += hit.getBoundingClientRect().top - now.getBoundingClientRect().top - offset;
      else now.scrollTop = was;
    };
  }

  // A feed that has just come onto the page starts at its live end: the bottom, for one whose newest item is last. One that was put there by feedHold is already placed.
  function placeFeeds(scope) {
    $$('[data-feed="bottom"]:not([data-placed])', scope).concat(scope.matches && scope.matches('[data-feed="bottom"]:not([data-placed])') ? [scope] : []).forEach(function (list) {
      list.setAttribute('data-placed', '');
      list.scrollTop = list.scrollHeight;
    });
  }

  // Whether focus is on the panel's own Pause or Resume.
  function onPauseButton(el) {
    var a = document.activeElement;
    return !!(a && a.matches && a.matches('[data-refresh-pause]') && el.contains(a));
  }

  async function pollView(el, secs) {
    if (!el.isConnected) return; // replaced since: the one that replaced it has its own say
    if (el.hasAttribute('data-paused')) return; // the reader stopped it, and starts it again with the same button
    var id = el.getAttribute('data-view');
    if (document.hidden) {
      document.addEventListener('visibilitychange', function again() {
        if (document.hidden) return;
        document.removeEventListener('visibilitychange', again);
        pollView(el, secs);
      });
      return;
    }
    // Focus on the button that pauses and resumes it does not hold the poll: it is the control of the poll, and a Resume that was held by its own focus would never start it.
    if ((el.contains(document.activeElement) && !onPauseButton(el)) || inflight.has(id)) {
      setTimeout(function () { pollView(el, secs); }, secs * 1000);
      return;
    }
    var ctl = new AbortController();
    inflight.set(id, ctl);
    try {
      var next = await fetchView(id, location.pathname + location.search, ctl.signal);
      if (el.isConnected) {
        var follow = feedHold(el, true);
        var onPause = onPauseButton(el);
        var kept = {};
        $$('[data-keep]', el).forEach(function (d) { kept[d.getAttribute('data-keep')] = d.open; });
        el.replaceWith(next);
        // What a reader opened is open still, and what they closed is closed: a disclosure is named by what it is about, and the replacement has it as the server draws it.
        $$('[data-keep]', next).forEach(function (d) { var k = d.getAttribute('data-keep'); if (k in kept) d.open = kept[k]; });
        if (follow) follow(next);
        if (onPause) { // the reader's place was the button, which is the panel's again: back to it, or to the panel when it is not final any more and has none
          var again = $('[data-refresh-pause]', next);
          if (again) again.focus({ preventScroll: true });
          else refocus(next);
        }
        // A poll that finds the same thing going on says nothing, which a reader would not want said every few seconds; the one that finds it done says so.
        if (!next.hasAttribute('data-refresh-after')) announce(describeView(next, 'is up to date'));
      }
    } catch (err) {
      // The panel stays as it was, and says to reload.
    } finally {
      if (inflight.get(id) === ctl) inflight.delete(id);
    }
  }

  // A panel that is asked for again on its own, which is information that changes while it is read, can be stopped by the person who reads it, and started
  // again: it is not asked for while it is paused, and is asked for at once when it is not.
  document.addEventListener('click', function (e) {
    var button = e.target.closest('[data-refresh-pause]');
    var view = button && button.closest('[data-view]');
    if (!view) return;
    var state = $('[data-refresh-state]', view);
    var title = $('.panel-title', view);
    var name = title ? title.textContent.trim() : 'Panel';
    if (view.hasAttribute('data-paused')) {
      view.removeAttribute('data-paused');
      button.setAttribute('aria-pressed', 'false');
      button.textContent = 'Pause';
      if (state) state.textContent = 'Updating…';
      announce(name + ' is updating again');
      pollView(view, parseInt(view.getAttribute('data-refresh-after'), 10) || 2);
    } else {
      view.setAttribute('data-paused', '');
      button.setAttribute('aria-pressed', 'true');
      button.textContent = 'Resume';
      if (state) state.textContent = 'Paused';
      announce(name + ' updates are paused');
    }
  });

  armRefresh(document);
  placeFeeds(document);
  new MutationObserver(function (changes) {
    changes.forEach(function (c) {
      c.addedNodes.forEach(function (n) {
        if (n.nodeType === 1) { armRefresh(n); placeFeeds(n); }
      });
    });
  }).observe(document.body, { childList: true, subtree: true });

  // After one panel, or a strip of tabs, moved to a new address, the others hold addresses of the old one: the sort and pager links of the panels around it, the
  // links of the other strips of tabs, and the action of a form, which is where it posts to and so where it comes back to. This script does not know how an address is
  // made, so it does not put the new one in: it asks the server for those panels at the new address, which writes them. A panel that is read, and has links that replace
  // it, is replaced; a form keeps what the visitor typed in it and takes the action of the server's copy; the strip of another set of tabs is replaced and its panel is not.
  // `moved` is the element that was just fetched, which is as new as the address.
  function syncPanels(href, moved) {
    var apart = function (el) {
      return !moved || (el !== moved && !moved.contains(el) && !el.contains(moved));
    };
    $$('[data-view]')
      .filter(apart)
      .forEach(function (el) {
        var id = el.getAttribute('data-view');
        var replaces = $('a[data-in-place]', el);
        var forms = $$('form[method="post"]', el);
        if (!replaces && !forms.length) return;
        fetchView(id, href)
          .then(function (next) {
            if (replaces) {
              var current = $(viewSelector(id));
              if (current && !current.contains(document.activeElement)) current.replaceWith(next); // not from under someone who is typing in it
              return;
            }
            var fresh = $$('form[method="post"]', next);
            if (fresh.length !== forms.length) return;
            forms.forEach(function (f, i) {
              f.setAttribute('action', fresh[i].getAttribute('action') || '');
            });
          })
          .catch(function () {});
      });
    $$('[data-tabs]')
      .filter(function (set) {
        return !moved || (set !== moved && !moved.contains(set)); // the strip of a set that holds the moved panel is still stale
      })
      .forEach(function (set) {
        var id = set.getAttribute('data-tabs');
        fetchView(id, href, undefined, 'data-tabs')
          .then(function (next) {
            var strip = $('.tabs', set);
            var fresh = $('.tabs', next);
            if (strip && fresh) strip.replaceWith(fresh);
          })
          .catch(function () {});
      });
  }

  // The same address, and the Refresh button leads there too.
  function settle(href, moved) {
    status('GET', href);
    var refresh = $('[data-refresh]');
    if (refresh) refresh.setAttribute('href', href);
    syncPanels(href, moved);
  }

  // Something that script did on the server, a file that was sent, may have changed what the other panels show: they are asked for again, from the
  // server, as they are by a link that replaces one. A panel that is a form is left alone, since it holds what the visitor has typed; a table is not,
  // though it has a form for its filters, which are in the address and so are asked for again with it.
  document.addEventListener('webui:changed', function (e) {
    var from = e.detail && e.detail.view;
    $$('[data-view]').forEach(function (view) {
      var id = view.getAttribute('data-view');
      if (id === from || ($('form', view) && !$('table', view))) return;
      fetchView(id, location.pathname + location.search)
        .then(function (next) {
          var current = $(viewSelector(id));
          if (current && !current.contains(document.activeElement)) current.replaceWith(next);
        })
        .catch(function () {});
    });
  });

  document.addEventListener('click', function (e) {
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;

    // A link replaces its panel in place when the server says so (data-in-place); any other is a navigation, which is what a link is. The address must still be this page's,
    // since the panel is asked for at the same path, and anything else is left to the browser.
    var a = e.target.closest('a[href][data-in-place]');
    if (!a || a.target || a.hasAttribute('download')) return;
    var view = a.closest('[data-view]');
    if (!view) return;
    var dest = new URL(a.href, location.href);
    if (dest.origin !== location.origin || dest.pathname !== location.pathname) return;

    e.preventDefault();
    refreshView(view.getAttribute('data-view'), dest.pathname + dest.search, true);
  });

  /* ------------------------------- validation ------------------------------ */

  // The browser checks a form's constraints before it sends it, and says what it found in words of its own: "Please
  // match the format requested." The page knows what it means, and says it in the words the server uses beneath the
  // field, through the Constraint Validation API. The server writes what to say for each way a value can fail, as an
  // attribute for each, data-msg- and the name of the ValidityState property that reports it in kebab case
  // (data-msg-value-missing); when a control reports itself invalid, the first of them that is true goes to
  // setCustomValidity, and it is taken back when the value changes, since a custom message keeps a control invalid until it
  // is. Without script the browser says its own words, and the pattern's message, which is the control's title.
  // A pattern attribute is one expression, and a field that has more than one condition on its text (the text rules, which
  // are patterns to the browser, and the pattern) has them all in it, so the browser only says that the value does not
  // match. data-part-N has each condition as an expression, and data-part-N-msg the words for it, in the order the server
  // tests them, and the first that the value does not match is the one said. An expression that this browser cannot read
  // leaves the words for the pattern as a whole.
  function failedPart(el, value) {
    for (var i = 0; el.hasAttribute('data-part-' + i); i++) {
      var expr = el.getAttribute('data-part-' + i);
      var re = null;
      // The v flag is what the HTML specification compiles a pattern with, and u what a browser without it does.
      try {
        re = new RegExp('^(?:' + expr + ')$', 'v');
      } catch (err) {
        try {
          re = new RegExp('^(?:' + expr + ')$', 'u');
        } catch (err2) {
          return '';
        }
      }
      if (!re.test(value)) return el.getAttribute('data-part-' + i + '-msg') || '';
    }
    return '';
  }

  // The server's order: missing, then unreadable, then the length, the pattern, and the bounds.
  var VALIDITY_ORDER = ['valueMissing', 'typeMismatch', 'badInput', 'stepMismatch', 'tooShort', 'tooLong', 'patternMismatch', 'rangeUnderflow', 'rangeOverflow'];

  function messageOf(el, reason) {
    return el.getAttribute('data-msg-' + reason.replace(/[A-Z]/g, function (c) { return '-' + c.toLowerCase(); }));
  }

  function hasMessages(el) {
    return !!el.attributes && Array.prototype.some.call(el.attributes, function (a) { return a.name.indexOf('data-msg-') === 0; });
  }

  document.addEventListener(
    'invalid',
    function (e) {
      var el = e.target;
      if (!hasMessages(el)) return;
      for (var i = 0; i < VALIDITY_ORDER.length; i++) {
        var reason = VALIDITY_ORDER[i];
        var message = el.validity[reason] && messageOf(el, reason);
        if (message) {
          el.setCustomValidity((reason === 'patternMismatch' && failedPart(el, el.value)) || message);
          return;
        }
      }
    },
    true,
  );

  function takeBackValidity(e) {
    var el = e.target;
    if (hasMessages(el) && el.validity && el.validity.customError) el.setCustomValidity('');
  }
  document.addEventListener('input', takeBackValidity, true);
  document.addEventListener('change', takeBackValidity, true);

  /* ---------------------------------- tabs --------------------------------- */

  // A tab is a link to the same page with another tab selected, and followed with script it asks for the Tabs alone:
  // its strip and the tab that is selected, so only what the new tab shows is read, and the rest of the page, which
  // has nothing new to say, is left as it is. The Tabs is replaced, the address moves, and the links of the page that
  // carry the selection (a sort, a pager, the other strips) are put right in place, where a panel that moved would have
  // had the panels around it asked for again. Anything that is not an answer with the Tabs in it, or that needs what the
  // page was not sent with, is a plain navigation, which is what the link was all along: a tab with an editor or a diff,
  // whose language service and files are told to the page as it is made, and a text with code in it, when the page has
  // no editor to colour it with.
  var EDITORS = '[data-code-editor], [data-code-diff]';
  var CODE_BLOCKS = '.md pre > code[class*="language-"]';

  // Brings the active tab of a strip that scrolls into view: in the middle of it when the strip is new, and, when it
  // replaces one that was scrolled, where that was, moved only as far as the active tab needs.
  function showActiveTab(set, scrolled) {
    var strip = $('.tabs', set);
    var active = strip && $('.tab.active', strip);
    if (!active || strip.scrollWidth <= strip.clientWidth) return;
    var left = active.offsetLeft;
    var right = left + active.offsetWidth;
    if (scrolled === undefined) {
      strip.scrollLeft = left - (strip.clientWidth - active.offsetWidth) / 2;
      return;
    }
    strip.scrollLeft = scrolled;
    if (left < strip.scrollLeft) strip.scrollLeft = left - 8;
    else if (right > strip.scrollLeft + strip.clientWidth) strip.scrollLeft = right - strip.clientWidth + 8;
  }

  async function selectTab(set, link) {
    var id = set.getAttribute('data-tabs');
    var dest = new URL(link.href, location.href);
    var href = dest.pathname + dest.search;

    var previous = inflight.get(id);
    if (previous) previous.abort();
    var ctl = new AbortController();
    inflight.set(id, ctl);

    set.setAttribute('aria-busy', 'true');
    status('GET', href, 'tab ' + id);
    var focused = document.activeElement === link;
    var scrolled = $('.tabs', set) ? $('.tabs', set).scrollLeft : 0;
    try {
      var started = performance.now();
      var res = await fetch(href, {
        headers: { [VIEW_HEADER]: id, Accept: 'text/html' },
        credentials: 'same-origin',
        signal: ctl.signal,
      });
      var type = res.headers.get('Content-Type') || '';
      if (!res.ok || res.redirected || type.indexOf('text/html') !== 0) throw new Error('unexpected response');
      var tpl = document.createElement('template');
      tpl.innerHTML = await res.text(); // our own markup, from our own origin
      var next = tpl.content.firstElementChild;
      if (!next || next.getAttribute('data-tabs') !== id) throw new Error('not that tabs');
      if (next.querySelector(EDITORS)) throw new Error('needs the editor the page was made with');
      if (next.querySelector(CODE_BLOCKS) && !document.getElementById('webui-code')) throw new Error('needs the editor to colour code');
      noteResponse(tpl.content, performance.now() - started);
      set.replaceWith(next);
      showActiveTab(next, scrolled);
      moveTo(href);
      settle(href, next);
      var active = $('.tab.active', next);
      if (focused && active) active.focus();
    } catch (err) {
      if (err && err.name === 'AbortError') return; // a newer request took over
      location.href = href;
    } finally {
      if (inflight.get(id) === ctl) inflight.delete(id);
      set.removeAttribute('aria-busy');
    }
  }

  document.addEventListener('click', function (e) {
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    var a = e.target.closest('.tabs a[href]');
    var set = a && a.closest('[data-tabs]');
    if (!set || a.target || a.hasAttribute('download')) return;
    var dest = new URL(a.href, location.href);
    if (dest.origin !== location.origin || dest.pathname !== location.pathname) return;
    e.preventDefault();
    selectTab(set, a);
  });

  // The address is the truth. Going back or forward to a panel state reloads
  // the page, which is correct and needs no history bookkeeping. A change of the fragment alone (the skip link, a link to
  // a heading) is not another state of the page, and fires the same event, so it is left to the browser.
  var shownAt = location.pathname + location.search;
  function moveTo(href) {
    history.pushState(null, '', href);
    shownAt = href;
  }
  window.addEventListener('popstate', function () {
    if (location.pathname + location.search !== shownAt) location.reload();
  });

  /* ------------------------------ column filters --------------------------- */

  // A filter is a <details>, which opens and submits on its own. Script only
  // keeps one open at a time, closes it on a click elsewhere or on Escape, and
  // applies a filter to its panel alone, like any other link inside it.
  // The app's menu is a <details> too, and shares all of it: one popover open
  // at a time, closed by a click elsewhere or Escape.
  var POPOVERS = 'details.filter, details.menu';
  function closeFilters(except) {
    $$('details.filter[open], details.menu[open]').forEach(function (d) {
      if (d !== except) d.removeAttribute('open');
    });
  }

  // A filter's form opens beneath its header, inside a table body that scrolls, which
  // would clip it. While it is open, script pins it to the window at that spot, and
  // lets it go when the body scrolls. Without script it stays where it is.
  function pin(d) {
    var pop = $('.filter-pop', d);
    var btn = $('summary', d);
    if (!pop || !btn) return;
    var at = btn.getBoundingClientRect();
    pop.classList.add('pinned');
    pop.style.top = at.bottom + 6 + 'px';
    // Never taller than the room below, so its foot (Apply) stays reachable.
    pop.style.maxHeight = Math.max(160, window.innerHeight - at.bottom - 14) + 'px';
    pop.style.overflowY = 'auto';
    var width = pop.offsetWidth;
    var left = d.closest('th.num') || pop.classList.contains('query-pop') ? at.right - width : at.left;
    pop.style.left = Math.max(8, Math.min(left, window.innerWidth - width - 8)) + 'px';
  }

  function unpin(d) {
    var pop = $('.filter-pop', d);
    if (!pop) return;
    pop.classList.remove('pinned');
    pop.style.top = pop.style.left = pop.style.maxHeight = pop.style.overflowY = '';
  }

  document.addEventListener(
    'toggle',
    function (e) {
      if (!e.target.matches || !e.target.matches(POPOVERS)) return;
      if (e.target.open) {
        closeFilters(e.target);
        if (e.target.matches('details.filter')) pin(e.target);
        var first = $('input:not([type="hidden"])', e.target);
        if (first) first.focus();
      } else if (e.target.matches('details.filter')) {
        unpin(e.target);
      }
    },
    true,
  );

  // The pinned form follows its header, which moves when a pane that holds it scrolls
  // or the window is resized. It stays open: a scroll somewhere else, such as the
  // sidebar, does not touch it, and a resize may be the keyboard of a phone opening.
  function repin() {
    $$('details.filter[open]').forEach(pin);
  }

  document.addEventListener(
    'scroll',
    function (e) {
      var open = $('details.filter[open]');
      if (open && e.target.contains && e.target.contains(open)) repin();
    },
    true,
  );

  window.addEventListener('resize', repin);

  document.addEventListener('click', function (e) {
    if (!e.target.closest(POPOVERS)) closeFilters(null);
  });

  document.addEventListener('keydown', function (e) {
    if (e.key !== 'Escape') return;
    var open = $('details.filter[open], details.menu[open]');
    if (!open) return;
    closeFilters(null);
    var btn = $('summary', open);
    if (btn) btn.focus();
  });

  document.addEventListener('submit', function (e) {
    var form = e.target;
    if (!form.matches || !form.matches('[data-filter-form]')) return;
    var view = form.closest('[data-view]');
    if (!view) return;
    var params = new URLSearchParams();
    new FormData(form).forEach(function (value, name) {
      if (typeof value === 'string' && value.trim() !== '') params.append(name, value);
    });
    var dest = new URL(form.getAttribute('action'), location.href);
    var href = dest.pathname + (params.toString() ? '?' + params : '');
    e.preventDefault();
    refreshView(view.getAttribute('data-view'), href, true);
  });

  /* ------------------------------ description tips ------------------------------ */

  // The popover of a description (an information icon) opens beside its icon, to the right and below, which is out of view for an icon near
  // the right edge or the bottom. When it opens, script measures it and moves it back in: left until its right edge is inside, or above the icon
  // when there is no room below. "Inside" is the window, less the status bar, and the visible part of every box that scrolls or clips and
  // holds it, a scrollbar not being part of it: what is outside one of them is cut off, however much room the window has. Without script it
  // opens where the stylesheet puts it.
  var TIP_MARGIN = 8;
  var STATUS_BAR = 26; // fixed along the bottom of the window

  function clipBounds(el) {
    var b = { left: 0, top: 0, right: window.innerWidth, bottom: window.innerHeight - STATUS_BAR };
    for (var n = el.parentElement; n && n !== document.documentElement; n = n.parentElement) {
      var style = getComputedStyle(n);
      if (style.overflowX === 'visible' && style.overflowY === 'visible') continue;
      var r = n.getBoundingClientRect();
      b.left = Math.max(b.left, r.left + n.clientLeft);
      b.top = Math.max(b.top, r.top + n.clientTop);
      b.right = Math.min(b.right, r.left + n.clientLeft + n.clientWidth);
      b.bottom = Math.min(b.bottom, r.top + n.clientTop + n.clientHeight);
    }
    return b;
  }

  function placeTip(tip) {
    var body = $('.tip-body', tip);
    if (!body) return;
    body.style.left = body.style.top = body.style.bottom = '';
    var r = body.getBoundingClientRect();
    if (!r.width) return; // not shown
    var inside = clipBounds(tip);
    var shift = 0;
    if (r.right > inside.right - TIP_MARGIN) shift = inside.right - TIP_MARGIN - r.right;
    if (r.left + shift < inside.left + TIP_MARGIN) shift = inside.left + TIP_MARGIN - r.left;
    if (shift) body.style.left = body.offsetLeft + shift + 'px';
    if (r.bottom > inside.bottom - TIP_MARGIN && tip.getBoundingClientRect().top - r.height - 6 > inside.top + TIP_MARGIN) {
      body.style.top = 'auto';
      body.style.bottom = 'calc(100% + 6px)';
    }
  }

  // A reason that a gated control gives (the tooltip of a control that is not allowed) is centred over it, which is out of view for one at either
  // edge: it is anchored to the side that is near the edge instead. It is above the control, which is out of view for one at the top of
  // what holds it (the first row of a table, whose header is above it, or a toolbar): it is below it instead, when there is no room above.
  // How tall it is, it being drawn by the stylesheet, is estimated from its text.
  function placeGate(gate) {
    var inside = clipBounds(gate);
    var at = gate.getBoundingClientRect();
    var half = Math.min(140, (inside.right - inside.left) / 2 - TIP_MARGIN);
    var middle = at.left + at.width / 2;
    if (middle - half < inside.left + TIP_MARGIN) gate.setAttribute('data-edge', 'left');
    else if (middle + half > inside.right - TIP_MARGIN) gate.setAttribute('data-edge', 'right');
    else gate.removeAttribute('data-edge');

    var table = gate.closest('table');
    var top = table && table.tHead ? Math.max(inside.top, table.tHead.getBoundingClientRect().bottom) : inside.top; // a header stays over what scrolls under it
    var lines = Math.ceil(((gate.getAttribute('data-guard') || '').length * 6.5) / 262);
    var height = 12 + 16 * Math.max(1, lines);
    if (at.top - 6 - height < top + TIP_MARGIN && at.bottom + 6 + height < inside.bottom - TIP_MARGIN) gate.setAttribute('data-below', '');
    else gate.removeAttribute('data-below');
  }

  function onTipOpen(e) {
    var el = e.target.closest && e.target.closest('.tip, .gate');
    if (!el) {
      // On a phone a description is opened by its label, which is the element before it.
      var lbl = e.target.closest && e.target.closest('.toolbar-lbl, label.lbl, .panel-title');
      var next = lbl && lbl.nextElementSibling;
      el = next && next.classList.contains('tip') ? next : null;
    }
    if (!el) return;
    if (el.classList.contains('gate')) placeGate(el);
    else requestAnimationFrame(function () { placeTip(el); }); // after the style that shows it has been applied
  }
  document.addEventListener('mouseover', onTipOpen);
  document.addEventListener('focusin', onTipOpen);

  /* ------------------------------- confirm -------------------------------- */

  // A button that asks before it acts opens a <dialog> with an invoker command, which a current browser does without script.
  // For one that does not know the commands, a click does the same, and a click on the backdrop closes the dialog, as the
  // attribute closedby="any" says.
  if (!('commandForElement' in HTMLButtonElement.prototype)) {
    document.addEventListener('click', function (e) {
      var btn = e.target.closest && e.target.closest('button[command][commandfor]');
      if (btn && !btn.disabled) {
        var dialog = document.getElementById(btn.getAttribute('commandfor'));
        if (dialog && dialog.tagName === 'DIALOG') {
          if (btn.getAttribute('command') === 'show-modal' && !dialog.open) dialog.showModal();
          else if (btn.getAttribute('command') === 'close') dialog.close();
        }
        return;
      }
      if (e.target.tagName === 'DIALOG' && (e.target.classList.contains('confirm') || e.target.classList.contains('preview-dialog'))) e.target.close();
    });
  }

  /* ------------------------------- selection ------------------------------ */

  function syncSelection(scope) {
    $$('.actionbar', scope).forEach(function (bar) {
      var form = bar.closest('form');
      var boxes = $$('input[name="_sel"]', form);
      var n = boxes.filter(function (b) {
        return b.checked;
      }).length;
      var count = $('[data-selcount]', bar);
      if (count) count.textContent = n + ' selected';
      $$('button[name="_act"], button[data-confirm-open]', bar).forEach(function (b) {
        if (b.closest('.gate')) return; // a button that its Guard disabled is not made enabled by a selection
        b.disabled = n === 0; // a bulk action over nothing is not an action
      });
    });
  }

  // The theme is an icon button in the top bar: the choice is a browser preference, kept in localStorage and put back by prefs.js before first paint.
  function isLight() {
    var explicit = document.documentElement.getAttribute('data-theme');
    return explicit ? explicit === 'light' : window.matchMedia('(prefers-color-scheme: light)').matches;
  }
  function syncThemeToggle() {
    var btn = $('[data-pref-toggle="theme"]');
    if (btn) btn.setAttribute('aria-checked', isLight() ? 'true' : 'false');
  }
  // The copy button of a code block puts the block's text on the clipboard, as it was written (the server put it in the button: what is on the page, once the
  // editor has coloured it, has lost its tabs and its line ends), and says so: the icon becomes a check for a moment, and the status, which a reader who
  // does not see it is told by, says "Copied". It uses the clipboard where the page may (a secure context), and the old way of selecting a text and copying
  // it where it may not, as a page on a plain address in a network is.
  function copyText(text) {
    if (navigator.clipboard && window.isSecureContext) return navigator.clipboard.writeText(text).catch(function () { return copyBySelection(text); });
    return copyBySelection(text);
  }
  function copyBySelection(text) {
    return new Promise(function (resolve, reject) {
      var area = document.createElement('textarea');
      area.value = text;
      area.setAttribute('readonly', '');
      area.style.cssText = 'position:fixed;top:0;left:0;opacity:0';
      document.body.appendChild(area);
      area.select();
      var ok = false;
      try {
        ok = document.execCommand('copy');
      } catch (err) {}
      area.remove();
      if (ok) resolve();
      else reject(new Error('copy refused'));
    });
  }
  var copyTimers = new WeakMap();
  document.addEventListener('click', function (e) {
    var btn = e.target.closest('[data-copy-code]');
    if (!btn) return;
    var note = btn.parentElement && btn.parentElement.querySelector('[role="status"]');
    function say(done, text) {
      if (done) btn.setAttribute('data-copied', '');
      else btn.removeAttribute('data-copied');
      if (note) note.textContent = text;
    }
    copyText(btn.getAttribute('data-copy-code')).then(
      function () {
        say(true, 'Copied');
      },
      function () {
        say(false, 'Could not copy');
      }
    );
    clearTimeout(copyTimers.get(btn));
    copyTimers.set(
      btn,
      setTimeout(function () {
        say(false, '');
      }, 1800)
    );
  });

  document.addEventListener('click', function (e) {
    var btn = e.target.closest('[data-pref-toggle="theme"]');
    if (!btn) return;
    var theme = isLight() ? 'dark' : 'light';
    document.documentElement.setAttribute('data-theme', theme);
    try {
      localStorage.setItem('webui.theme', theme);
    } catch (err) {}
    syncThemeToggle();
  });

  // On a phone the sidebar (a drawer) and the top bar's actions (a drawer from the right) are each opened by a checkbox, and work
  // without this. What script adds is what a drawer over the page owes the visitor who cannot see the page: while one is open, the page
  // behind it is inert (not read, not reached by a key), the focus is moved into it, and Escape closes it and puts the focus back on the box
  // that opened it. Tapping the backdrop closes it too, and then the focus does not stay in a drawer that is gone.
  var DRAWERS = [
    { box: '#nav-toggle', drawer: '.sidebar', first: ['a[href]'], behind: ['#main', '.crumbs', '.top-right', '.top-more'] },
    { box: '#top-more', drawer: '.top-right', first: ['.iconbtn, summary', 'input'], behind: ['#main', '.sidebar', '.crumbs', '.nav-open'] },
  ];
  function syncDrawers() {
    var held = [];
    DRAWERS.forEach(function (d) {
      var box = $(d.box);
      // A box that is not drawn (a window that has grown wider than a phone) opens nothing, whatever it holds.
      if (!box || !box.checked || getComputedStyle(box).display === 'none') return;
      d.behind.forEach(function (sel) {
        $$(sel).forEach(function (el) {
          held.push(el);
        });
      });
    });
    DRAWERS.forEach(function (d) {
      d.behind.forEach(function (sel) {
        $$(sel).forEach(function (el) {
          if (held.indexOf(el) >= 0) el.setAttribute('inert', '');
          else el.removeAttribute('inert');
        });
      });
    });
  }
  document.addEventListener('change', function (e) {
    var d = DRAWERS.filter(function (x) {
      return e.target.matches && e.target.matches(x.box);
    })[0];
    if (!d) return;
    syncDrawers();
    var panel = $(d.drawer);
    if (e.target.checked) {
      // The first of what is drawn first: the top bar's drawer has its buttons above its search.
      var first = null;
      d.first.forEach(function (sel) {
        if (!first && panel) first = $(sel, panel);
      });
      if (first) first.focus();
    } else if (panel && panel.contains(document.activeElement)) {
      e.target.focus();
    }
  });
  document.addEventListener('keydown', function (e) {
    if (e.key !== 'Escape') return;
    var open = $('#nav-toggle:checked, #top-more:checked');
    if (!open) return;
    open.checked = false;
    syncDrawers();
    open.focus();
  });
  // A page that is shown again from the browser's memory has the box as it was left.
  window.addEventListener('pageshow', syncDrawers);
  window.addEventListener('resize', syncDrawers);
  syncDrawers();

  /* ------------------------------ breadcrumbs ------------------------------ */

  // A trail that is too long for the room the top bar leaves it is shortened from the level below the root: the crumbs from level 1 up are replaced by an
  // ellipsis, as many as it takes for the trail to fit. The stylesheet alone can only replace all of them or none, by a guess at the width (see "A trail too long" in app.css,
  // which is what a visitor without script gets); this is the exact number, from the real widths. Once it has measured, it sets data-fit, which puts the guess aside,
  // and marks the crumbs itself: crumb-hid on what is hidden, crumb-ell on level 1, which is drawn as the ellipsis. What is replaced stays in the page, read and
  // reachable by a key. Measuring starts from the whole trail each time, so the result is the same whatever the window was before.
  (function () {
    var nav = $('.crumbs');
    if (!nav) return;
    var items = Array.prototype.slice.call(nav.children); // a crumb, then a separator and a crumb for each level below it
    var levels = (items.length + 1) / 2;
    if (levels < 3) return; // no level between the root and the page: nothing is ever replaced

    function fit() {
      nav.setAttribute('data-fit', '');
      items.forEach(function (el) {
        el.classList.remove('crumb-hid', 'crumb-ell');
      });
      nav.classList.add('measuring');
      var replaced = 0;
      // Replacing the levels from 1 to k: level 1 becomes the ellipsis, and the rest, with the separators between them, are hidden. The separator before level 1
      // and the one after level k stay, either side of the ellipsis.
      while (nav.scrollWidth > nav.clientWidth && replaced < levels - 2) {
        replaced++;
        items[2 * replaced].classList.add(replaced === 1 ? 'crumb-ell' : 'crumb-hid');
        if (replaced > 1) items[2 * replaced - 1].classList.add('crumb-hid');
      }
      nav.classList.remove('measuring');
    }

    var queued = false;
    function queue() {
      if (queued) return;
      queued = true;
      requestAnimationFrame(function () {
        queued = false;
        fit();
      });
    }
    if (window.ResizeObserver) new ResizeObserver(queue).observe(nav);
    else window.addEventListener('resize', queue);
    if (document.fonts && document.fonts.ready) document.fonts.ready.then(queue);
    fit();
  })();

  // A splitter is a handle that script adds, to drag or to move with the keys: a window splitter, a separator that says its value and its range. What it does is the same
  // wherever it is, so it is written once: a drag moves the size by what the pointer moved, the arrows by 16px (64 with Shift), Home and End go to the ends of the range,
  // and Enter and a double click go back to the size that it has of its own. The one that uses it says what its size is (size), what it may be (min, max), how it is chosen
  // (choose) and forgotten (reset), and what the page takes while it is dragged (dragging, a class of the root, for the cursor).
  function splitter(handle, how) {
    // A drag ends however the pointer is let go of, and the cursor that the whole page takes while it lasts must not outlive it: the button
    // can be released outside the window, over a menu, or after the window has lost focus, and then the handle gets no pointerup.
    var root = document.documentElement;
    var from = null;
    function drop() {
      from = null;
      root.classList.remove(how.dragging);
    }
    handle.addEventListener('pointerdown', function (e) {
      if (e.button !== 0) return;
      drop();
      from = { x: e.clientX, size: how.size() };
      handle.setPointerCapture(e.pointerId);
      root.classList.add(how.dragging);
      e.preventDefault();
    });
    handle.addEventListener('pointermove', function (e) {
      if (!from) return;
      if (e.buttons === 0) drop(); // let go somewhere that was not told
      else how.choose(from.size + e.clientX - from.x);
    });
    ['pointerup', 'pointercancel', 'lostpointercapture', 'contextmenu'].forEach(function (name) {
      handle.addEventListener(name, drop);
    });
    window.addEventListener('blur', drop);
    window.addEventListener('pointerup', drop, true);
    handle.addEventListener('dblclick', how.reset);
    handle.addEventListener('keydown', function (e) {
      var now = how.size();
      var step = e.shiftKey ? 64 : 16;
      switch (e.key) {
        case 'ArrowLeft':
          how.choose(now - step);
          break;
        case 'ArrowRight':
          how.choose(now + step);
          break;
        case 'Home':
          how.choose(how.min());
          break;
        case 'End':
          how.choose(how.max());
          break;
        case 'Enter':
          how.reset();
          break;
        default:
          return;
      }
      e.preventDefault();
    });
  }

  // The sidebar's edge is a splitter. Its width is a browser preference, like the theme, kept in localStorage and put back by prefs.js before first
  // paint. A window too small for the width it was given holds it to what fits, without storing the smaller one.
  var SIDE_DEFAULT = 240;
  var SIDE_MIN = 180;
  function sideMax() {
    return Math.max(SIDE_MIN, Math.min(480, window.innerWidth / 2));
  }
  function enhanceSidebarWidth() {
    var side = $('.sidebar');
    if (!side) return;
    var handle = document.createElement('div');
    handle.className = 'splitter';
    handle.setAttribute('role', 'separator');
    handle.setAttribute('aria-orientation', 'vertical');
    handle.setAttribute('aria-label', 'Resize sidebar');
    handle.tabIndex = 0;
    if (!side.id) side.id = 'sidebar';
    handle.setAttribute('aria-controls', side.id);
    side.appendChild(handle);

    var root = document.documentElement;
    var want = parseInt(root.style.getPropertyValue('--sidebar-w'), 10) || 0; // what was chosen, which a small window may not fit; 0 for the default
    function clamp(px) {
      return Math.round(Math.max(SIDE_MIN, Math.min(sideMax(), px)));
    }
    function show() {
      if (want) root.style.setProperty('--sidebar-w', clamp(want) + 'px');
      else root.style.removeProperty('--sidebar-w');
      handle.setAttribute('aria-valuemin', String(SIDE_MIN));
      handle.setAttribute('aria-valuemax', String(Math.round(sideMax())));
      handle.setAttribute('aria-valuenow', String(Math.round(side.getBoundingClientRect().width)));
    }
    function choose(px) {
      want = clamp(px);
      show();
      try {
        localStorage.setItem('webui.sidebar.width', String(want));
      } catch (err) {}
    }
    function reset() {
      want = 0;
      show();
      try {
        localStorage.removeItem('webui.sidebar.width');
      } catch (err) {}
    }
    splitter(handle, {
      size: function () {
        return side.getBoundingClientRect().width;
      },
      min: function () {
        return SIDE_MIN;
      },
      max: sideMax,
      choose: choose,
      reset: reset,
      dragging: 'splitting',
    });
    window.addEventListener('resize', function () {
      if (want) show();
    });
    show();
  }

  // The columns of a table each have a splitter at the edge of their header. What a visitor gives a column is its width: the others keep theirs, so the table is as wide as they
  // all are, and a table wider than its panel scrolls there. Only the widths that were given are kept, per table, in localStorage (webui.columns, the most recent fifty tables, by
  // the table's data-sizes), and the column goes back to the width that it had of its own. The widths of the other columns are what they are when the table is laid out, measured
  // each time, so they still follow the window. A phone keeps no widths: it has no splitters, and its tables are as wide as they are.
  var COL_MIN = 48;
  var COL_MAX = 800;
  var COLS_KEPT = 50;
  var COLS_KEY = 'webui.columns';
  var phone = window.matchMedia ? window.matchMedia('(max-width: 640px)') : { matches: false };
  var tablesSized = []; // what to apply again when the window becomes a phone, or stops being one

  function clampColumn(px) {
    return Math.round(Math.max(COL_MIN, Math.min(COL_MAX, px)));
  }
  function readColumns() {
    try {
      var all = JSON.parse(localStorage.getItem(COLS_KEY) || '{}');
      return all && typeof all === 'object' && !Array.isArray(all) ? all : {};
    } catch (err) {
      return {};
    }
  }
  // keepColumns remembers what a table's columns were given, as the latest, or forgets the table when it was given nothing.
  function keepColumns(key, entry) {
    var all = readColumns();
    delete all[key];
    if (entry) all[key] = entry;
    var keys = Object.keys(all);
    keys.slice(0, Math.max(0, keys.length - COLS_KEPT)).forEach(function (k) {
      delete all[k];
    });
    try {
      if (Object.keys(all).length) localStorage.setItem(COLS_KEY, JSON.stringify(all));
      else localStorage.removeItem(COLS_KEY);
    } catch (err) {}
  }
  function columnLabel(th) {
    var link = th.querySelector('.th-in > a');
    if (link) return link.textContent.trim();
    var inner = th.querySelector('.th-in');
    var text = '';
    if (inner) {
      Array.prototype.forEach.call(inner.childNodes, function (n) {
        if (n.nodeType === 3) text += n.textContent;
      });
    }
    return text.trim();
  }

  function enhanceColumn(table) {
    table.setAttribute('data-enhanced', '');
    var head = table.tHead && table.tHead.rows[0];
    var group = table.querySelector('colgroup');
    var key = table.getAttribute('data-sizes');
    if (!head || !group || !key) return;
    var ths = Array.prototype.slice.call(head.cells);
    var cols = Array.prototype.slice.call(group.children);
    if (ths.length !== cols.length) return;
    var data = []; // where the columns of data are among the columns: not the selection, and not the row actions
    ths.forEach(function (th, i) {
      if (!th.classList.contains('pick') && !th.classList.contains('actions')) data.push(i);
    });
    if (!data.length) return;
    var starts = cols.map(function (col) {
      return col.style.width;
    }); // as the server drew them: a share of the table
    var chosen = {}; // by position among the columns of data, in pixels
    var kept = readColumns()[key];
    if (kept && kept.n === data.length && kept.w && typeof kept.w === 'object') {
      Object.keys(kept.w).forEach(function (d) {
        var px = Number(kept.w[d]);
        if (data[d] !== undefined && isFinite(px)) chosen[d] = clampColumn(px);
      });
    }
    var fixed = false;
    var handles = [];

    function aria() {
      handles.forEach(function (h) {
        h.handle.setAttribute('aria-valuemin', String(COL_MIN));
        h.handle.setAttribute('aria-valuemax', String(COL_MAX));
        h.handle.setAttribute('aria-valuenow', String(Math.round(ths[h.at].getBoundingClientRect().width)));
      });
    }
    function total() {
      return cols.reduce(function (sum, col) {
        return sum + (parseFloat(col.style.width) || 0);
      }, 0);
    }
    // apply lays the table out as the server drew it, and then, when a column was given a width, fixes every column at the width that it has, or was given.
    function apply() {
      cols.forEach(function (col, i) {
        col.style.width = starts[i];
      });
      table.style.width = '';
      table.removeAttribute('data-sized');
      fixed = false;
      if (Object.keys(chosen).length && !phone.matches) {
        var widths = ths.map(function (th) {
          return th.getBoundingClientRect().width;
        });
        cols.forEach(function (col, i) {
          col.style.width = widths[i] + 'px';
        });
        data.forEach(function (at, d) {
          if (chosen[d] !== undefined) cols[at].style.width = chosen[d] + 'px';
        });
        table.style.width = total() + 'px';
        table.setAttribute('data-sized', '');
        fixed = true;
      }
      aria();
    }
    function remember() {
      keepColumns(key, Object.keys(chosen).length ? { n: data.length, w: chosen } : null);
    }
    function choose(d, px) {
      chosen[d] = clampColumn(px);
      if (fixed) {
        cols[data[d]].style.width = chosen[d] + 'px';
        table.style.width = total() + 'px';
        aria();
      } else apply();
      remember();
    }
    function reset(d) {
      delete chosen[d];
      apply();
      remember();
    }

    data.forEach(function (at, d) {
      var th = ths[at];
      var handle = document.createElement('div');
      handle.className = 'splitter';
      handle.setAttribute('role', 'separator');
      handle.setAttribute('aria-orientation', 'vertical');
      handle.setAttribute('aria-label', 'Resize ' + columnLabel(th) + ' column');
      handle.tabIndex = 0;
      th.appendChild(handle);
      handles.push({ handle: handle, at: at });
      splitter(handle, {
        size: function () {
          return th.getBoundingClientRect().width;
        },
        min: function () {
          return COL_MIN;
        },
        max: function () {
          return COL_MAX;
        },
        choose: function (px) {
          choose(d, px);
        },
        reset: function () {
          reset(d);
        },
        dragging: 'splitting',
      });
    });

    tablesSized = tablesSized.filter(function (t) {
      return document.contains(t.table);
    });
    tablesSized.push({ table: table, apply: apply });
    // The room that the table has is its panel's: when it changes, the columns that were not given a width take what they would, and the ones that were keep it.
    var panel = table.parentElement;
    if (window.ResizeObserver && panel) {
      var queued = false;
      new ResizeObserver(function () {
        if (queued || !Object.keys(chosen).length) return;
        queued = true;
        requestAnimationFrame(function () {
          queued = false;
          if (document.contains(table)) apply();
        });
      }).observe(panel);
    }
    if (document.fonts && document.fonts.ready) {
      document.fonts.ready.then(function () {
        if (Object.keys(chosen).length && document.contains(table)) apply();
      });
    }
    apply();
  }
  function enhanceColumns(root) {
    $$('table[data-sizes]:not([data-enhanced])', root).forEach(enhanceColumn);
  }
  if (phone.addEventListener) {
    phone.addEventListener('change', function () {
      tablesSized = tablesSized.filter(function (t) {
        return document.contains(t.table);
      });
      tablesSized.forEach(function (t) {
        t.apply();
      });
    });
  }

  // A form that the visitor can save (data-warn-leave) is not left with what they changed in it without their say: a link, Back, a reload or a closed tab asks first, in the
  // browser's own words, and a form that was drawn again with what was typed, after a refusal (data-edited), has changes from the start. A form is changed when what it would send
  // is not what it was sent with, so changing a field back is no change, and an editor's text is read from its textarea, which it keeps in step. Saving, and the form's own Cancel and
  // Back, are the visitor's way of leaving it, and do not ask. It is the browser that asks, so there is nothing to build and it is said to every kind of reader; what script cannot
  // do is ask a visitor without script, who has no form to lose that was not already a page.
  var guards = []; // the forms that are guarded, with what each was sent with
  function formState(form) {
    var parts = [];
    new FormData(form).forEach(function (value, name) {
      if (name !== '_view') parts.push(name + '=' + (typeof value === 'string' ? value : 'file:' + value.name + ':' + value.size));
    });
    return parts.join('&');
  }
  function guardForm(form) {
    form.setAttribute('data-enhanced', '');
    guards = guards.filter(function (g) {
      return document.contains(g.form);
    });
    guards.push({ form: form, was: formState(form), edited: form.hasAttribute('data-edited'), left: false });
  }
  function enhanceGuards(root) {
    $$('form[data-warn-leave]:not([data-enhanced])', root).forEach(guardForm);
  }
  // leaving says that the visitor is leaving a form of their own accord; the flag is for the moment that it takes to go, since a link that is opened in another tab does not leave.
  function leaving(form) {
    guards.forEach(function (g) {
      if (g.form !== form) return;
      g.left = true;
      setTimeout(function () {
        g.left = false;
      }, 1000);
    });
  }
  document.addEventListener(
    'submit',
    function (e) {
      if (e.target.matches && e.target.matches('form[data-warn-leave]')) leaving(e.target);
    },
    true,
  );

  // Code that is open over the whole window is in a form that is behind a modal, which is inert: a save from there (Save, or Ctrl+S in the editor) closes it first, so that what the save says, and
  // the message of a required editor that is empty, are on the page that is seen.
  document.addEventListener(
    'submit',
    function (e) {
      if (!e.target.querySelectorAll) return;
      e.target.querySelectorAll('dialog.code-full[open]').forEach(function (d) {
        d.close();
      });
    },
    true,
  );
  document.addEventListener('click', function (e) {
    var link = e.target.closest && e.target.closest('form[data-warn-leave] .panel-foot a[href]');
    if (link && e.button === 0 && !(e.metaKey || e.ctrlKey || e.shiftKey || e.altKey)) leaving(link.closest('form'));
  });
  window.addEventListener('beforeunload', function (e) {
    var changed = guards.some(function (g) {
      return document.contains(g.form) && !g.left && (g.edited || formState(g.form) !== g.was);
    });
    if (!changed) return;
    e.preventDefault();
    e.returnValue = '';
  });

  document.addEventListener('change', function (e) {
    var t = e.target;

    if (t.matches('[data-pickall]')) {
      var form = t.closest('form');
      $$('input[name="_sel"]', form).forEach(function (b) {
        b.checked = t.checked;
      });
    }
    if (t.matches('[data-pickall], input[name="_sel"]')) syncSelection(t.closest('form'));
  });

  // A slider is a number input with a range beside it, which only moves the number: the number is what is submitted. The
  // range shows the number while it moves, with the decimals of its step, which is how the server shows a value that was
  // loaded; and the number moves the range when it is typed in.
  document.addEventListener('input', function (e) {
    var box = e.target.closest && e.target.closest('[data-range]');
    if (!box) return;
    var range = box.querySelector('input[type="range"]');
    var number = box.querySelector('input[type="number"]');
    if (!range || !number) return;
    if (e.target === range) {
      var dot = range.step.indexOf('.');
      var value = parseFloat(range.value);
      number.value = isNaN(value) ? range.value : value.toFixed(dot < 0 ? 0 : range.step.length - dot - 1);
      number.setCustomValidity(''); // what it said of the value before it moved is not about this one
    } else if (e.target === number && number.value !== '' && !number.validity.badInput) {
      range.value = number.value;
    }
  });

  /* -------------------------------- palette ------------------------------- */

  // The page search. Its pages are the compiled app's own navigation, read from
  // the sidebar, so there is no index to fall out of date; pages that offer
  // Search add their own results, fetched as the user types. It is a combobox:
  // arrow keys move through the results, Enter follows one, Escape closes.
  var palette = { items: [], active: -1, moved: false, html: null, query: '', timer: null, ctl: null, state: 'idle' };

  function paletteBox() {
    return $('[data-palette]');
  }
  function paletteInput() {
    return $('[data-palette-input]');
  }

  // Only a path on this site is ever put in an href.
  function safeHref(href) {
    return typeof href === 'string' && href.charAt(0) === '/' && href.charAt(1) !== '/' && href.charAt(1) !== '\\';
  }

  // The results are HTML that the server made, of the pages that offer Search, in the order it ranked them: put in the box all at once, so
  // that nothing moves under the pointer as results come in one by one. The box has no results of its own: the search finds things, and does
  // not list the sidebar again. While a question is out the answer to the last one stays, dimmed and out of reach, so the box does not empty
  // and fill at every key.
  function drawPalette() {
    var box = paletteBox();
    var input = paletteInput();
    if (!box || !input) return;

    var previous = palette.items[palette.active];
    box.classList.toggle('pending', palette.state === 'loading');
    if (palette.html !== null) {
      box.innerHTML = palette.html;
    } else {
      // The words for a question that is out are the page's own, in a template that the server wrote.
      var pending = $('template[data-palette-pending]');
      box.innerHTML = pending ? pending.innerHTML : '';
    }
    palette.items = [];
    $$('a.pal-item', box).forEach(function (a, n) {
      a.id = 'palette-item-' + n;
      palette.items.push({ el: a, href: a.getAttribute('href') });
    });

    // Results arriving while the user is arrowing through them must not move the
    // highlight out from under them.
    var keep = palette.moved && previous ? palette.items.findIndex(function (i) {
      return i.href === previous.href;
    }) : -1;
    setActive(keep >= 0 ? keep : palette.items.length ? 0 : -1);

    box.classList.add('open');
    input.setAttribute('aria-expanded', 'true');
    paletteStatus(palette.state === 'loading' ? 'Searching' : palette.items.length === 1 ? '1 result' : palette.items.length ? palette.items.length + ' results' : 'No results');
  }

  // The box says in words, as a status, what it holds: a reader who is typing is told that there are results, and how many, without leaving the field.
  function paletteStatus(text) {
    var region = $('[data-palette-status]');
    if (!region) return;
    region.textContent = '';
    setTimeout(function () {
      region.textContent = text;
    }, 60);
  }

  function setActive(i) {
    var input = paletteInput();
    palette.active = i;
    palette.items.forEach(function (item, n) {
      item.el.classList.toggle('active', n === i);
      item.el.setAttribute('aria-selected', n === i ? 'true' : 'false');
    });
    if (i >= 0) {
      var el = palette.items[i].el;
      input.setAttribute('aria-activedescendant', el.id);
      el.scrollIntoView({ block: 'nearest' });
    } else {
      input.removeAttribute('aria-activedescendant');
    }
  }

  function closePalette() {
    var box = paletteBox();
    var input = paletteInput();
    if (box) box.classList.remove('open');
    var said = $('[data-palette-status]');
    if (said) said.textContent = '';
    if (input) {
      input.setAttribute('aria-expanded', 'false');
      input.removeAttribute('aria-activedescendant');
    }
    palette.moved = false;
  }

  // Ask the pages that offer Search, after a pause in typing, for their results as HTML. A newer question replaces an older one, and a failure is
  // no results.
  function askRemote(query) {
    var input = paletteInput();
    var url = input && input.getAttribute('data-search-url');
    clearTimeout(palette.timer);
    if (palette.ctl) palette.ctl.abort();
    if (!query.trim()) {
      palette.html = null;
      palette.state = 'idle';
      return;
    }
    palette.state = 'loading';
    if (!url) return;
    palette.timer = setTimeout(async function () {
      var ctl = new AbortController();
      palette.ctl = ctl;
      try {
        var res = await fetch(url + '?q=' + encodeURIComponent(query), {
          headers: { [VIEW_HEADER]: 'search', Accept: 'text/html' },
          credentials: 'same-origin',
          signal: ctl.signal,
        });
        // The box's words are the server's, whatever the status: its list, or its words for a search that could not be made.
        var html = await res.text();
        if (query !== palette.query) return;
        palette.html = html;
        palette.state = 'done';
        drawPalette();
      } catch (err) {
        if (err.name === 'AbortError') return; // a newer search replaced it
        // Nothing came back at all, so there are no words of the server's to put in the box: say that, and not that nothing matches.
        var down = $('template[data-palette-down]');
        palette.html = down ? down.innerHTML : '';
        palette.state = 'done';
        drawPalette();
      }
    }, 150);
  }

  function openPalette() {
    var input = paletteInput();
    if (!input) return;
    palette.query = input.value;
    palette.moved = false;
    if (!palette.query.trim()) {
      askRemote(''); // a question that was waiting is not answered
      closePalette(); // nothing typed, nothing to find: the search does not list pages
      return;
    }
    askRemote(palette.query);
    drawPalette();
  }

  // The box is a combobox over a listbox only when script fills the listbox: without script it is a text input in a form with a button, and says
  // nothing of a popup that cannot open.
  (function () {
    var input = paletteInput();
    var box = paletteBox();
    if (!input || !box) return;
    input.setAttribute('role', 'combobox');
    input.setAttribute('aria-expanded', 'false');
    input.setAttribute('aria-controls', box.id);
    input.setAttribute('aria-autocomplete', 'list');
  })();

  document.addEventListener('focusin', function (e) {
    if (e.target.matches('[data-palette-input]')) openPalette();
  });

  document.addEventListener('input', function (e) {
    if (e.target.matches('[data-palette-input]')) openPalette();
  });

  document.addEventListener('mouseover', function (e) {
    var item = e.target.closest('.pal-item');
    if (!item) return;
    var i = palette.items.findIndex(function (x) {
      return x.el === item;
    });
    if (i >= 0 && i !== palette.active) {
      palette.moved = true;
      setActive(i);
    }
  });

  // Cmd+K or Ctrl+K, whichever the platform has; the hint shows the usual one.
  // It is read in the capture phase so nothing in the page can swallow it, and by
  // physical key as well as by character, so it works on layouts where K is not
  // "k".
  var isMac = /Mac|iPhone|iPad/.test(navigator.platform || '');

  // Not in an editor, where Ctrl+K and Cmd+K begin its chords (Ctrl+K Ctrl+C comments the lines), and not with Shift or Alt,
  // which are other shortcuts of the editor and of the browser. A keyboard leaves the editor with Esc and then Tab (it says
  // so beside the editor), and the shortcut is the page's again.
  function isShortcut(e) {
    if (e.shiftKey || e.altKey) return false;
    if (e.target && e.target.closest && e.target.closest('.code-host')) return false;
    return (e.metaKey || e.ctrlKey) && ((e.key || '').toLowerCase() === 'k' || e.code === 'KeyK');
  }

  document.addEventListener(
    'keydown',
    function (e) {
      var input = paletteInput();
      if (isShortcut(e) && input) {
        e.preventDefault();
        input.focus();
        input.select();
        return;
      }
      handlePaletteKey(e, input);
    },
    true,
  );

  function handlePaletteKey(e, input) {
    if (!input || e.target !== input) return;

    var open = paletteBox().classList.contains('open');
    var n = palette.items.length;
    switch (e.key) {
      case 'ArrowDown':
      case 'ArrowUp':
        e.preventDefault();
        if (!open) {
          openPalette();
          return;
        }
        if (!n) return;
        palette.moved = true;
        setActive(e.key === 'ArrowDown' ? (palette.active + 1) % n : (palette.active - 1 + n) % n);
        break;
      case 'Enter':
        // While a question is out the results on screen are the last one's: the form is submitted instead, to the page of results.
        if (open && palette.active >= 0 && palette.state !== 'loading') {
          e.preventDefault();
          location.href = palette.items[palette.active].href;
        }
        break;
      case 'Escape':
        closePalette();
        e.stopPropagation(); // one Escape closes one thing: not this and a filter that is open behind it
        break;
      case 'Tab':
        closePalette();
        break;
    }
  }

  document.addEventListener('click', function (e) {
    if (!e.target.closest('.search') && !e.target.closest('[data-palette]')) closePalette();
  });

  /* ------------------------------ choice lists ----------------------------- */

  // A select is a real <select> in the markup, and that is what is submitted. With script it is
  // hidden, and a field takes its place that shows what is chosen as the badges it is when read,
  // over a list of the options in which a click ticks one. The field is a combobox: Enter, Space and
  // the arrow keys open it and move through the list, Enter or Space ticks, Backspace unticks the
  // last of several, Escape closes. It changes the <select>, and tells it so, and nothing else.

  var selectCount = 0;

  function make(tag, cls, text) {
    var node = document.createElement(tag);
    if (cls) node.className = cls;
    if (text != null) node.textContent = text;
    return node;
  }

  // A select with script is an editable combobox: the chosen values are badges, followed by a text input that filters the list of options as it is typed in. The <select> stays in the
  // form, hidden, and is what is submitted; without script it is the browser's own, and none of this is on the page. The input is what has the focus and the combobox role, and the
  // field around it is only a box that holds the badges and the input.
  function enhanceSelect(sel) {
    var multi = sel.multiple;
    var required = sel.required;
    var id = sel.id || 'select-' + ++selectCount;
    var options = Array.prototype.filter.call(sel.options, function (o) {
      return o.value !== '';
    });
    var emptyText = required ? 'Choose…' : 'None';

    var wrap = make('div', 'msel' + (multi ? ' msel-multi' : ''));
    var field = make('div', 'input msel-field' + (sel.classList.contains('invalid') ? ' invalid' : ''));
    field.id = id + '-field';
    var chips = make('span', 'badges');
    var input = make('input', 'msel-input');
    input.type = 'text';
    input.id = id + '-input';
    input.autocomplete = 'off';
    input.spellcheck = false;
    input.setAttribute('autocapitalize', 'off');
    input.setAttribute('role', 'combobox');
    input.setAttribute('aria-autocomplete', 'list');
    input.setAttribute('aria-haspopup', 'listbox');
    input.setAttribute('aria-expanded', 'false');
    input.setAttribute('aria-controls', id + '-list');
    var labelled = document.getElementById(id + '-label');
    if (labelled) input.setAttribute('aria-labelledby', id + '-label');
    if (required) input.setAttribute('aria-required', 'true');
    ['aria-invalid', 'aria-describedby'].forEach(function (name) {
      if (sel.hasAttribute(name)) input.setAttribute(name, sel.getAttribute(name));
    });
    var chevron = make('span', 'msel-chevron');
    chevron.setAttribute('aria-hidden', 'true');
    field.appendChild(chips);
    field.appendChild(input);
    field.appendChild(chevron);

    var list = make('div', 'msel-pop raise pop');
    list.id = id + '-list';
    list.setAttribute('role', 'listbox');
    list.hidden = true;
    if (multi) list.setAttribute('aria-multiselectable', 'true');
    if (labelled) list.setAttribute('aria-labelledby', id + '-label');
    // What is said when what was typed matches no option: the list is not there, and this is, and is read.
    var empty = make('div', 'msel-pop msel-empty raise pop', 'No option matches');
    empty.setAttribute('role', 'status');
    empty.hidden = true;

    // One row for each option, and for a select of one that may be left empty, a row for none.
    var rows = [];
    function row(option, none) {
      var r = make('div', 'msel-opt' + (none ? ' msel-none' : ''));
      r.id = id + '-opt-' + rows.length;
      r.setAttribute('role', 'option');
      r.appendChild(make('span', 'msel-check'));
      if (none) {
        r.appendChild(make('span', 'msel-none-text', 'None'));
      } else {
        r.appendChild(badge(option));
      }
      r.option = option;
      rows.push(r);
      list.appendChild(r);
    }
    if (!multi && !required) row(null, true);
    options.forEach(function (o) {
      row(o, false);
    });

    function badge(option) {
      var b = make('span', 'badge ' + (option.getAttribute('data-badge') || 'tone-mute'));
      var dot = make('span', 'dot');
      dot.setAttribute('aria-hidden', 'true');
      b.appendChild(dot);
      b.appendChild(document.createTextNode(option.textContent));
      return b;
    }

    var active = -1;
    function chosen() {
      return options.filter(function (o) {
        return o.selected;
      });
    }
    // The rows that what was typed leaves: the option's words contain it, in any case. The row for none is there while nothing is typed.
    function shown() {
      return rows.filter(function (r) {
        return !r.hidden;
      });
    }
    function filter() {
      var typed = input.value.trim().toLowerCase();
      rows.forEach(function (r) {
        r.hidden = typed !== '' && (!r.option || r.option.textContent.toLowerCase().indexOf(typed) < 0);
      });
      sync();
    }
    // The list is there when the field is open and something is left in it; when nothing is, the line that says so is.
    function sync() {
      var open = isOpen();
      var any = shown().length > 0;
      list.hidden = !open || !any;
      empty.hidden = !open || any;
    }
    function draw() {
      var picked = chosen();
      chips.textContent = '';
      picked.forEach(function (o) {
        chips.appendChild(badge(o));
      });
      input.placeholder = picked.length > 0 ? '' : emptyText;
      rows.forEach(function (r, i) {
        var on = r.option ? r.option.selected : picked.length === 0;
        r.setAttribute('aria-selected', on ? 'true' : 'false');
        r.classList.toggle('on', on);
        r.classList.toggle('active', i === active);
      });
      if (active >= 0 && !rows[active].hidden) {
        input.setAttribute('aria-activedescendant', rows[active].id);
      } else {
        input.removeAttribute('aria-activedescendant');
      }
    }
    function changed() {
      field.classList.remove('invalid');
      input.removeAttribute('aria-invalid');
      var made = document.getElementById(id + '-error');
      if (made && made.hasAttribute('data-made')) {
        made.remove(); // what this script said of a choice that was missing, which is made
        var rest = (input.getAttribute('aria-describedby') || '').split(' ').filter(function (d) {
          return d && d !== id + '-error';
        });
        if (rest.length) input.setAttribute('aria-describedby', rest.join(' '));
        else input.removeAttribute('aria-describedby');
      }
      sel.dispatchEvent(new Event('change', { bubbles: true }));
      draw();
    }
    function toggle(r) {
      if (!r.option) {
        options.forEach(function (o) {
          o.selected = false;
        });
        sel.value = '';
      } else if (multi) {
        r.option.selected = !r.option.selected;
      } else {
        options.forEach(function (o) {
          o.selected = o === r.option;
        });
      }
      changed();
      if (!multi) {
        close(true);
      } else if (input.value !== '') {
        // A value is chosen from what was typed, and the next is looked for from the whole list again.
        input.value = '';
        filter();
        move(0);
      }
    }

    function isOpen() {
      return wrap.classList.contains('open');
    }
    function open() {
      if (isOpen()) return;
      closeSelects(wrap);
      wrap.classList.add('open');
      input.setAttribute('aria-expanded', 'true');
      filter();
      // Above the field when there is not room beneath it and there is above.
      var box = field.getBoundingClientRect();
      var room = window.innerHeight - box.bottom;
      var up = room < Math.min(list.scrollHeight, 260) + 12 && box.top > room;
      list.classList.toggle('up', up);
      empty.classList.toggle('up', up);
      var vis = shown();
      var first = vis.findIndex(function (r) {
        return r.classList.contains('on') && r.option;
      });
      move(first >= 0 ? first : 0);
    }
    function close(refocus) {
      if (!isOpen()) return;
      wrap.classList.remove('open');
      input.setAttribute('aria-expanded', 'false');
      input.value = '';
      rows.forEach(function (r) {
        r.hidden = false;
      });
      sync();
      active = -1;
      draw();
      if (refocus) input.focus();
    }
    // move makes the i-th of the rows that are shown the active one.
    function move(i) {
      var vis = shown();
      if (vis.length === 0) {
        active = -1;
        draw();
        return;
      }
      var at = Math.max(0, Math.min(vis.length - 1, i));
      active = rows.indexOf(vis[at]);
      draw();
      vis[at].scrollIntoView({ block: 'nearest' });
    }
    function step(by) {
      var at = shown().indexOf(rows[active]);
      move(at < 0 ? 0 : at + by);
    }
    wrap.close = close;

    // The field is a box around the input: a click on it, anywhere, is a click on the input, and the focus never leaves it for the box.
    field.addEventListener('mousedown', function (e) {
      if (e.target !== input) e.preventDefault();
    });
    field.addEventListener('click', function (e) {
      input.focus();
      if (e.target !== input && isOpen()) close(false);
      else open();
    });
    // The list takes the click, and the focus stays on the input.
    list.addEventListener('mousedown', function (e) {
      e.preventDefault();
    });
    list.addEventListener('click', function (e) {
      var r = e.target.closest('.msel-opt');
      if (r) toggle(r);
    });
    list.addEventListener('mousemove', function (e) {
      var r = e.target.closest('.msel-opt');
      if (r && rows.indexOf(r) !== active) {
        active = rows.indexOf(r);
        draw();
      }
    });
    // What is typed narrows the list, which opens for it.
    input.addEventListener('input', function () {
      if (!isOpen()) open();
      filter();
      move(0);
    });
    input.addEventListener('keydown', function (e) {
      if (e.altKey || e.ctrlKey || e.metaKey) return;
      var key = e.key;
      if (multi && key === 'Backspace' && input.value === '') {
        // With nothing typed, Backspace takes back the last value that was chosen.
        var picked = chosen();
        if (picked.length) {
          picked[picked.length - 1].selected = false;
          changed();
        }
        return;
      }
      if (!isOpen()) {
        if (key === 'ArrowDown' || key === 'ArrowUp' || key === 'Enter') {
          e.preventDefault(); // Enter is not the form's
          open();
        }
        return;
      }
      switch (key) {
        case 'ArrowDown':
          e.preventDefault();
          step(1);
          break;
        case 'ArrowUp':
          e.preventDefault();
          step(-1);
          break;
        case 'Enter':
          e.preventDefault();
          if (active >= 0) toggle(rows[active]);
          break;
        case 'Escape':
          e.preventDefault();
          e.stopPropagation();
          if (input.value !== '') {
            input.value = ''; // the first Escape takes back what was typed, and the next closes the list
            filter();
            move(0);
          } else {
            close(true);
          }
          break;
        case 'Tab':
          close(false);
          break;
      }
    });
    input.addEventListener('focusout', function (e) {
      if (!wrap.contains(e.relatedTarget)) close(false);
    });

    // A select that must have a choice says so before the form leaves, since the <select> that
    // would have said so is hidden and cannot be pointed at. The server asks as well.
    if (required) {
      sel.required = false;
      var form = sel.form;
      if (form) {
        form.addEventListener('submit', function (e) {
          if (chosen().length === 0) {
            e.preventDefault();
            field.classList.add('invalid');
            input.setAttribute('aria-invalid', 'true');
            // The <select> that would have said what is wrong is hidden, so what it would have said is said here, in its words, and read as an alert.
            var err = document.getElementById(id + '-error');
            if (!err) {
              err = make('div', 'err', sel.getAttribute('data-msg-value-missing') || 'This field is required.');
              err.id = id + '-error';
              err.setAttribute('role', 'alert');
              err.setAttribute('data-made', '');
              wrap.parentNode.appendChild(err);
            }
            var described = (input.getAttribute('aria-describedby') || '').split(' ').filter(Boolean);
            if (described.indexOf(err.id) < 0) described.push(err.id);
            input.setAttribute('aria-describedby', described.join(' '));
            input.focus();
          }
        });
      }
    }
    if (labelled) {
      labelled.addEventListener('click', function (e) {
        e.preventDefault();
        input.focus();
      });
    }

    sel.hidden = true;
    sel.setAttribute('data-enhanced', '');
    wrap.appendChild(field);
    wrap.appendChild(list);
    wrap.appendChild(empty);
    sel.parentNode.insertBefore(wrap, sel);
    draw();
    // The page opens with the focus on the first control that was refused, and the <select> that has it is the one that was just hidden.
    if (sel.hasAttribute('autofocus')) input.focus();
  }

  // The options of a column's filter are a list of checkboxes, which a long one is no easier to read than a long select: a box above it narrows it by what is typed. A checkbox that is
  // left out of the list is still ticked or not, and is sent as it was, so narrowing the list changes nothing that is filtered by.
  function enhanceFilterOptions(root) {
    $$('.filter-options:not([data-found])', root).forEach(function (list) {
      list.setAttribute('data-found', '');
      var find = make('input', 'input filter-find');
      find.type = 'search';
      find.placeholder = 'Find an option';
      find.setAttribute('aria-label', 'Find an option');
      find.autocomplete = 'off';
      find.addEventListener('input', function () {
        var typed = find.value.trim().toLowerCase();
        $$('.filter-opt', list).forEach(function (label) {
          label.hidden = typed !== '' && label.textContent.toLowerCase().indexOf(typed) < 0;
        });
      });
      // Enter in it would send the form that applies the filter, which is not what a person looking for an option means.
      find.addEventListener('keydown', function (e) {
        if (e.key === 'Enter') e.preventDefault();
      });
      list.parentNode.insertBefore(find, list);
    });
  }

  function closeSelects(except) {
    $$('.msel.open').forEach(function (w) {
      if (w !== except && w.close) w.close(false);
    });
  }

  function enhanceSelects(root) {
    $$('select[data-select]:not([data-enhanced])', root).forEach(enhanceSelect);
  }

  document.addEventListener('click', function (e) {
    if (!e.target.closest('.msel')) closeSelects(null);
  });

  // A panel that is fetched again brings its selects as plain ones, and its table with the widths that the server drew.
  new MutationObserver(function () {
    enhanceSelects(document);
    enhanceFilterOptions(document);
    enhanceGuards(document);
    enhanceColumns(document);
  }).observe(document.body, { childList: true, subtree: true });

  /* --------------------------------- start -------------------------------- */

  // One line in the console for the developer who opens it, the first time a tab opens a page: what the page was built with, and where to find it. The page says so itself, in
  // its generator meta (an app that does not want the line leaves the meta out), and it is `info` and not an error or a warning, which a page's own would be counted against it.
  // It is once for a tab and not for each page, since a followed link is a new page.
  function credit() {
    if (!$('meta[name="generator"][content="webui"]')) return;
    try {
      if (sessionStorage.getItem('webui.credit')) return;
      sessionStorage.setItem('webui.credit', '1');
    } catch (e) {
      // no storage: it is said each time, which is what a console is for
    }
    console.info(
      '%cBuilt with webui%c\nHello, developer. This page is Go from end to end: no HTML, CSS or JavaScript was written for it.\nCurious how? https://github.com/Olian04/webui',
      'font-weight:bold;font-size:14px;color:#3d71d9',
      'color:inherit',
    );
  }

  // The hint beside the search box says the key this platform has.
  var hint = $('.search .kbd');
  if (hint && !isMac) hint.textContent = 'Ctrl K';

  credit();
  syncThemeToggle();
  enhanceSidebarWidth();
  syncSelection(document);
  enhanceSelects(document);
  enhanceFilterOptions(document);
  enhanceColumns(document);
  enhanceGuards(document);
  endArrival();
  $$('[data-tabs]').forEach(function (set) {
    showActiveTab(set);
  });
  startStatus();
  dismissToasts();
})();
