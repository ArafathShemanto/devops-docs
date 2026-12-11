/*
 * The offline copy of the documentation: what the web app's documentation
 * does with React, in plain JavaScript, so the pages work when they are opened
 * straight from the disk.
 *
 * - The sidebar groups fold, when they have a button (docs-sidebar.tsx).
 * - The sidebar and the menu open scrolled to the page that is open.
 * - "Menu" opens the list of pages on a small screen (docs-shell.tsx).
 * - The search opens from its box, "/" and Ctrl/⌘ + K, and ranks like the
 *   web app's (docs-search.tsx).
 * - "On this page" follows the scroll (docs-toc.tsx, useActiveDocHeading.ts).
 * - "Copy" copies a code block (docs-code.tsx).
 * - Code blocks get their colors from Prism (prism.js, next to this file),
 *   in the language the label above them names.
 * - Scroll areas get the slim scrollbar (perfect-scrollbar-wrapper.tsx).
 *
 * The class names are the web app's, copied from those components and the
 * shadcn dialog, sheet and command they use; docs.css gives them the dark
 * colors of the pages (bg-gray-900 and the --site-* variables).
 */
(function () {
  "use strict";

  /* ---------------------------------------------------------------- search */

  /** The most results shown for one search (MAX_RESULTS in docs-search.tsx). */
  var MAX_RESULTS = 30;

  /** How well an item answers a search, 0 for "not at all" (searchScore in docs-search.tsx). */
  function searchScore(item, query) {
    var words = query.toLowerCase().split(/\s+/).filter(Boolean);
    if (words.length === 0) {
      return 0;
    }

    var title = item.title.toLowerCase();
    var around = (item.page || item.keywords).toLowerCase();
    var everyWordFound = words.every(function (word) {
      return title.includes(word) || around.includes(word);
    });
    if (!everyWordFound) {
      return 0;
    }

    var phrase = words.join(" ");
    if (title.startsWith(phrase)) return 4;
    if (title.includes(phrase)) return 3;
    if (words.every(function (word) { return title.includes(word); })) return 2;
    return 1;
  }

  /** The best results for a search: best match first, a page before its sections. */
  function searchDocs(index, query) {
    return index
      .map(function (item) {
        return { item: item, score: searchScore(item, query) };
      })
      .filter(function (result) {
        return result.score > 0;
      })
      .sort(function (a, b) {
        return b.score - a.score || Number(Boolean(a.item.page)) - Number(Boolean(b.item.page));
      })
      .slice(0, MAX_RESULTS)
      .map(function (result) {
        return result.item;
      });
  }

  var api = {
    searchDocs: searchDocs,
    /** Opens an address. */
    navigate: function (url) {
      window.location.assign(url);
    },
  };
  window.offlineDocs = api;

  /* --------------------------------------------------------------- helpers */

  var root = document.documentElement.getAttribute("data-docs-root") || "";
  var FOCUSABLE = 'a[href], button:not([disabled]), input:not([disabled]), [tabindex]:not([tabindex="-1"])';

  function escapeHtml(text) {
    return String(text)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function icon(name, paths, className) {
    return (
      '<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-' +
      name +
      " " +
      className +
      '" aria-hidden="true">' +
      paths +
      "</svg>"
    );
  }

  var PATHS = {
    search: '<circle cx="11" cy="11" r="8"></circle><path d="m21 21-4.3-4.3"></path>',
    fileText:
      '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"></path><path d="M14 2v4a2 2 0 0 0 2 2h4"></path><path d="M10 9H8"></path><path d="M16 13H8"></path><path d="M16 17H8"></path>',
    hash: '<line x1="4" x2="20" y1="9" y2="9"></line><line x1="4" x2="20" y1="15" y2="15"></line><line x1="10" x2="8" y1="3" y2="21"></line><line x1="16" x2="14" y1="3" y2="21"></line>',
    enter: '<polyline points="9 10 4 15 9 20"></polyline><path d="M20 4v7a4 4 0 0 1-4 4H4"></path>',
    x: '<path d="M18 6 6 18"></path><path d="m6 6 12 12"></path>',
    check: '<path d="M20 6 9 17l-5-5"></path>',
  };

  function elementFrom(html) {
    var template = document.createElement("template");
    template.innerHTML = html.trim();
    return template.content.firstElementChild;
  }

  /** Keeps Tab and Shift+Tab inside an open dialog. */
  function trapFocus(container, event) {
    if (event.key !== "Tab") {
      return;
    }
    var focusable = Array.prototype.filter.call(container.querySelectorAll(FOCUSABLE), function (element) {
      return !element.closest("[hidden]");
    });
    if (focusable.length === 0) {
      event.preventDefault();
      return;
    }
    var first = focusable[0];
    var last = focusable[focusable.length - 1];
    if (event.shiftKey && (document.activeElement === first || !container.contains(document.activeElement))) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && document.activeElement === last) {
      event.preventDefault();
      first.focus();
    }
  }

  function lockPage(locked) {
    if (locked) {
      document.documentElement.setAttribute("data-docs-locked", "");
    } else {
      document.documentElement.removeAttribute("data-docs-locked");
    }
  }

  /* ------------------------------------------------------------ scrollbars */

  /** Screens driven by a mouse or trackpad get the slim scrollbar (FINE_POINTER_QUERY). */
  var FINE_POINTER = "(hover: hover) and (pointer: fine)";
  var scrollAreas = new Map();
  var finePointer = null;

  function isRail(element) {
    return element.classList.contains("ps__rail-x") || element.classList.contains("ps__rail-y");
  }

  function startScrollbar(element) {
    var area = scrollAreas.get(element);
    if (!area || area.bar) {
      return;
    }
    var axis = element.getAttribute("data-scrollbar") || "y";
    area.classes = element.className;
    area.bar = new window.PerfectScrollbar(element, {
      wheelPropagation: true,
      minScrollbarLength: 24,
      suppressScrollX: axis === "y",
      suppressScrollY: axis === "x",
    });
    if (typeof ResizeObserver !== "undefined") {
      area.observer = new ResizeObserver(function () {
        if (area.bar) area.bar.update();
      });
      area.observer.observe(element);
      Array.prototype.forEach.call(element.children, function (child) {
        if (!isRail(child)) area.observer.observe(child);
      });
    }
  }

  function stopScrollbar(element) {
    var area = scrollAreas.get(element);
    if (!area || !area.bar) {
      return;
    }
    if (area.observer) area.observer.disconnect();
    area.bar.destroy();
    area.bar = null;
    area.observer = null;
    // destroy() also strips classes such as `ps-4`; put them back.
    element.className = area.classes;
  }

  /** Gives a scroll area the slim scrollbar when the screen has a fine pointer. */
  function addScrollArea(element) {
    if (!finePointer || scrollAreas.has(element)) {
      return;
    }
    scrollAreas.set(element, { bar: null, observer: null, classes: element.className });
    if (finePointer.matches) startScrollbar(element);
  }

  /** Recomputes the thumb of a scroll area whose content was replaced. */
  function refreshScrollArea(element) {
    var area = scrollAreas.get(element);
    if (area && area.bar) area.bar.update();
  }

  function setUpScrollbars() {
    if (typeof window.PerfectScrollbar !== "function" || typeof window.matchMedia !== "function") {
      return;
    }
    finePointer = window.matchMedia(FINE_POINTER);
    document.querySelectorAll("[data-scrollbar]").forEach(addScrollArea);
    var onChange = function () {
      scrollAreas.forEach(function (_area, element) {
        if (finePointer.matches) startScrollbar(element);
        else stopScrollbar(element);
      });
    };
    if (typeof finePointer.addEventListener === "function") {
      finePointer.addEventListener("change", onChange);
    }
  }

  /* --------------------------------------------------------------- sidebar */

  /** The groups the reader opened or closed by hand; the rest follow the page. */
  var GROUPS_KEY = "offline-docs:groups";

  function readToggled() {
    try {
      return JSON.parse(window.sessionStorage.getItem(GROUPS_KEY) || "{}") || {};
    } catch {
      return {};
    }
  }

  function saveToggled(group, isOpen) {
    try {
      var toggled = readToggled();
      toggled[group] = isOpen;
      window.sessionStorage.setItem(GROUPS_KEY, JSON.stringify(toggled));
    } catch {
      // No storage (a private window, a browser that keeps none for files): the groups still fold.
    }
  }

  function setGroupOpen(button, isOpen) {
    var panel = document.getElementById(button.getAttribute("aria-controls"));
    button.setAttribute("aria-expanded", String(isOpen));
    var chevron = button.querySelector("svg");
    if (chevron) chevron.classList.toggle("rotate-90", isOpen);
    if (panel) panel.hidden = !isOpen;
  }

  function setUpSidebar(nav) {
    var toggled = readToggled();
    nav.querySelectorAll("button[aria-controls]").forEach(function (button) {
      var group = button.textContent.trim();
      if (typeof toggled[group] === "boolean") {
        setGroupOpen(button, toggled[group]);
      }
      button.addEventListener("click", function () {
        var isOpen = button.getAttribute("aria-expanded") !== "true";
        setGroupOpen(button, isOpen);
        saveToggled(group, isOpen);
      });
    });
  }

  /** Scrolls a list of pages so the open page sits in its middle: a lesson far down the list is in view. */
  function revealCurrentPage(scroller) {
    var current = scroller && scroller.querySelector('[aria-current="page"]');
    if (!current || scroller.clientHeight === 0) {
      return;
    }
    var top = current.getBoundingClientRect().top - scroller.getBoundingClientRect().top + scroller.scrollTop;
    scroller.scrollTop = Math.max(0, top - scroller.clientHeight / 2);
  }

  /* ------------------------------------------------------------------ menu */

  var SHEET_OVERLAY =
    "data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 fixed inset-0 z-50 bg-black/50";
  var SHEET_CONTENT =
    "data-[state=open]:animate-in data-[state=closed]:animate-out fixed z-50 shadow-lg transition ease-in-out data-[state=closed]:duration-300 data-[state=open]:duration-500 data-[state=closed]:slide-out-to-left data-[state=open]:slide-in-from-left inset-y-0 left-0 h-full border-r sm:max-w-sm flex w-[300px] max-w-[88vw] flex-col gap-0 bg-gray-900 p-0";
  var SHEET_HEADER = "flex flex-col gap-1.5 p-4 border-b border-(--site-rule) px-6 py-4";
  var SHEET_TITLE = "text-start text-[15px] font-semibold text-(--site-ink)";
  var SHEET_BODY = "relative overflow-y-auto overflow-x-hidden min-h-0 flex-1 px-4 py-4";
  var SHEET_CLOSE =
    "ring-offset-background focus:ring-ring data-[state=open]:bg-secondary absolute top-4 end-4 rounded-xs opacity-70 transition-opacity hover:opacity-100 focus:ring-2 focus:ring-offset-2 focus:outline-hidden disabled:pointer-events-none";

  function setUpMenu() {
    var trigger = document.querySelector('button[aria-label="Browse the documentation"]');
    var source = document.querySelector('aside [data-slot="docs-sidebar"]');
    if (!trigger || !source) {
      return;
    }

    var overlay = null;
    var panel = null;
    var removeTimer = 0;

    function build() {
      overlay = elementFrom('<div data-slot="sheet-overlay" aria-hidden="true" class="' + SHEET_OVERLAY + '"></div>');
      panel = elementFrom(
        '<div role="dialog" aria-modal="true" aria-labelledby="offline-docs-menu-title" data-slot="sheet-content" dir="ltr" lang="en" tabindex="-1" class="' +
          SHEET_CONTENT +
          '"><div data-slot="sheet-header" class="' +
          SHEET_HEADER +
          '"><h2 id="offline-docs-menu-title" data-slot="sheet-title" class="' +
          SHEET_TITLE +
          '">Documentation</h2></div><div data-scrollbar="y" class="' +
          SHEET_BODY +
          '"></div><button type="button" class="' +
          SHEET_CLOSE +
          '">' +
          icon("x", PATHS.x, "size-4") +
          '<span class="sr-only">Close</span></button></div>',
      );

      // The same list of pages, with ids of its own.
      var nav = source.cloneNode(true);
      nav.querySelectorAll("[id]").forEach(function (element) {
        element.id = element.id + "-menu";
      });
      nav.querySelectorAll("[aria-controls]").forEach(function (element) {
        element.setAttribute("aria-controls", element.getAttribute("aria-controls") + "-menu");
      });
      var body = panel.querySelector("[data-scrollbar]");
      body.appendChild(nav);

      overlay.addEventListener("click", close);
      panel.querySelector("button.absolute").addEventListener("click", close);
      panel.addEventListener("keydown", function (event) {
        if (event.key === "Escape") {
          event.preventDefault();
          close();
        } else {
          trapFocus(panel, event);
        }
      });
      nav.addEventListener("click", function (event) {
        if (event.target.closest("a")) close();
      });
      return { nav: nav, body: body };
    }

    function open() {
      window.clearTimeout(removeTimer);
      var created = !panel ? build() : null;
      overlay.setAttribute("data-state", "open");
      panel.setAttribute("data-state", "open");
      document.body.appendChild(overlay);
      document.body.appendChild(panel);
      if (created) {
        // Wired once the copy is in the page, where its groups' lists can be found by id.
        setUpSidebar(created.nav);
        revealCurrentPage(created.body);
        addScrollArea(created.body);
      }
      lockPage(true);
      trigger.setAttribute("aria-expanded", "true");
      panel.focus();
    }

    function close() {
      if (!panel || panel.getAttribute("data-state") !== "open") {
        return;
      }
      overlay.setAttribute("data-state", "closed");
      panel.setAttribute("data-state", "closed");
      lockPage(false);
      trigger.setAttribute("aria-expanded", "false");
      trigger.focus();
      removeTimer = window.setTimeout(function () {
        overlay.remove();
        panel.remove();
      }, 300);
    }

    trigger.setAttribute("aria-haspopup", "dialog");
    trigger.setAttribute("aria-expanded", "false");
    trigger.addEventListener("click", open);
    api.closeMenu = close;
  }

  /* ---------------------------------------------------------------- search */

  var DIALOG_OVERLAY =
    "fixed inset-0 z-50 bg-black/80 data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0";
  var DIALOG_CONTENT =
    "fixed left-[50%] z-50 grid w-full translate-x-[-50%] gap-4 border shadow-lg duration-200 data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 data-[state=closed]:zoom-out-95 data-[state=open]:zoom-in-95 data-[state=closed]:slide-out-to-left-1/2 data-[state=closed]:slide-out-to-top-[48%] data-[state=open]:slide-in-from-left-1/2 data-[state=open]:slide-in-from-top-[48%] sm:rounded-lg top-[12vh] max-w-[620px] translate-y-0 overflow-hidden bg-gray-900 p-0";
  var DIALOG_TITLE = "text-lg font-semibold leading-none tracking-tight sr-only";
  var DIALOG_CLOSE =
    "absolute end-4 top-4 rounded-sm opacity-70 ring-offset-background transition-opacity hover:opacity-100 focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 disabled:pointer-events-none data-[state=open]:bg-accent data-[state=open]:text-muted-foreground";
  var COMMAND_ROOT =
    "flex h-full w-full flex-col overflow-hidden rounded-md text-popover-foreground bg-gray-900 [&_[cmdk-group-heading]]:px-3 [&_[cmdk-group-heading]]:pb-1 [&_[cmdk-group-heading]]:pt-3 [&_[cmdk-group-heading]]:text-[11px] [&_[cmdk-group-heading]]:font-semibold [&_[cmdk-group-heading]]:uppercase [&_[cmdk-group-heading]]:tracking-wide [&_[cmdk-group-heading]]:text-(--site-graphite) [&_[cmdk-input-wrapper]_svg]:size-5 [&_[cmdk-input]]:h-14 [&_[cmdk-input]]:text-[15px]";
  var COMMAND_INPUT_WRAPPER = "flex items-center border-b px-3";
  var COMMAND_INPUT =
    "flex h-10 w-full rounded-md bg-transparent py-3 text-sm outline-none placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:opacity-50";
  var COMMAND_LIST = "relative overflow-y-auto overflow-x-hidden max-h-[min(60vh,440px)] px-1.5 pb-2";
  var COMMAND_GROUP =
    "overflow-hidden p-1 text-foreground [&_[cmdk-group-heading]]:px-2 [&_[cmdk-group-heading]]:py-1.5 [&_[cmdk-group-heading]]:text-xs [&_[cmdk-group-heading]]:font-medium [&_[cmdk-group-heading]]:text-muted-foreground";
  var COMMAND_ITEM =
    "relative select-none outline-none data-[disabled=true]:pointer-events-none data-[selected=true]:bg-accent data-[selected=true]:text-accent-foreground data-[disabled=true]:opacity-50 [&_svg]:pointer-events-none [&_svg]:size-4 [&_svg]:shrink-0 group flex cursor-pointer items-center gap-3 rounded-lg px-3 py-2.5 text-[14.5px]";
  var COMMAND_EMPTY = "px-4 py-10 text-center text-[14.5px] text-(--site-graphite)";

  function resultRow(item, id) {
    var page = item.page ? '<span class="text-(--site-graphite)">' + escapeHtml(item.page) + " › </span>" : "";
    return (
      '<div class="' +
      COMMAND_ITEM +
      '" id="' +
      id +
      '" cmdk-item="" role="option" aria-selected="false" data-selected="false" data-value="' +
      escapeHtml(item.href) +
      '">' +
      icon(item.page ? "hash" : "file-text", item.page ? PATHS.hash : PATHS.fileText, "size-4 shrink-0 text-(--site-graphite)") +
      '<span class="min-w-0 flex-1 truncate">' +
      page +
      '<span class="font-medium text-(--site-ink)">' +
      escapeHtml(item.title) +
      "</span></span>" +
      icon(
        "corner-down-left",
        PATHS.enter,
        "size-3.5 shrink-0 text-(--site-graphite) opacity-0 group-data-[selected=true]:opacity-100",
      ) +
      "</div>"
    );
  }

  function resultGroup(heading, items, startAt) {
    var headingId = "offline-docs-group-" + startAt;
    return (
      '<div class="' +
      COMMAND_GROUP +
      '" cmdk-group="" role="presentation" data-value="' +
      escapeHtml(heading) +
      '"><div cmdk-group-heading="" aria-hidden="true" id="' +
      headingId +
      '">' +
      escapeHtml(heading) +
      '</div><div cmdk-group-items="" role="group" aria-labelledby="' +
      headingId +
      '">' +
      items
        .map(function (item, offset) {
          return resultRow(item, "offline-docs-option-" + (startAt + offset));
        })
        .join("") +
      "</div></div>"
    );
  }

  /** Before the reader types: every page, grouped like the sidebar. */
  function pagesByGroup(index) {
    var groups = [];
    index.forEach(function (item) {
      if (item.page) return;
      var group = groups.find(function (candidate) {
        return candidate.title === item.group;
      });
      if (!group) {
        group = { title: item.group, items: [] };
        groups.push(group);
      }
      group.items.push(item);
    });
    return groups;
  }

  function setUpSearch() {
    var triggers = document.querySelectorAll('button[aria-label="Search the documentation"]');
    var overlay = null;
    var dialog = null;
    var input = null;
    var list = null;
    var scrollArea = null;
    var options = [];
    var selected = -1;
    var returnFocus = null;
    var removeTimer = 0;

    function index() {
      return window.OFFLINE_DOCS_INDEX || [];
    }

    function select(position, scroll) {
      if (options.length === 0) {
        selected = -1;
        input.removeAttribute("aria-activedescendant");
        return;
      }
      selected = (position + options.length) % options.length;
      options.forEach(function (option, at) {
        var isSelected = at === selected;
        option.setAttribute("aria-selected", String(isSelected));
        option.setAttribute("data-selected", String(isSelected));
      });
      var current = options[selected];
      input.setAttribute("aria-activedescendant", current.id);
      list.setAttribute("aria-activedescendant", current.id);
      if (scroll && typeof current.scrollIntoView === "function") {
        current.scrollIntoView({ block: "nearest" });
      }
    }

    function render() {
      var query = input.value;
      var html;
      if (query.trim() !== "") {
        var results = searchDocs(index(), query);
        html = results.length > 0 ? resultGroup("Results", results, 0) : "";
      } else {
        var at = 0;
        html = pagesByGroup(index())
          .map(function (group) {
            var block = resultGroup(group.title, group.items, at);
            at += group.items.length;
            return block;
          })
          .join("");
      }
      if (html === "") {
        html = '<div class="' + COMMAND_EMPTY + '" cmdk-empty="" role="presentation">No page matches that.</div>';
      }
      list.firstElementChild.innerHTML = html;
      options = Array.prototype.slice.call(list.querySelectorAll("[cmdk-item]"));
      list.scrollTop = 0;
      scrollArea.scrollTop = 0;
      select(0, false);
      refreshScrollArea(scrollArea);
    }

    function openResult(option) {
      var href = option.getAttribute("data-value");
      close(false);
      api.navigate(root + href);
    }

    function build() {
      overlay = elementFrom('<div aria-hidden="true" class="' + DIALOG_OVERLAY + '"></div>');
      dialog = elementFrom(
        '<div role="dialog" aria-modal="true" aria-labelledby="offline-docs-search-title" dir="ltr" lang="en" tabindex="-1" class="' +
          DIALOG_CONTENT +
          '"><h2 id="offline-docs-search-title" class="' +
          DIALOG_TITLE +
          '">Search the documentation</h2><div class="' +
          COMMAND_ROOT +
          '" cmdk-root=""><div class="' +
          COMMAND_INPUT_WRAPPER +
          '" cmdk-input-wrapper="">' +
          icon("search", PATHS.search, "me-2 h-4 w-4 shrink-0 opacity-50") +
          '<input class="' +
          COMMAND_INPUT +
          '" placeholder="Search the documentation…" cmdk-input="" autocomplete="off" autocorrect="off" spellcheck="false" aria-autocomplete="list" role="combobox" aria-expanded="true" aria-controls="offline-docs-search-list" aria-label="Search the documentation" type="text"></div><div data-scrollbar="y" class="' +
          COMMAND_LIST +
          '"><div cmdk-list="" role="listbox" tabindex="-1" aria-label="Suggestions" id="offline-docs-search-list"><div cmdk-list-sizer=""></div></div></div></div><button type="button" class="' +
          DIALOG_CLOSE +
          '">' +
          icon("x", PATHS.x, "h-4 w-4") +
          '<span class="sr-only">Close</span></button></div>',
      );
      input = dialog.querySelector("input");
      list = dialog.querySelector("[cmdk-list]");
      scrollArea = dialog.querySelector("[data-scrollbar]");

      input.addEventListener("input", render);
      input.addEventListener("keydown", function (event) {
        if (event.key === "ArrowDown") {
          event.preventDefault();
          select(selected + 1, true);
        } else if (event.key === "ArrowUp") {
          event.preventDefault();
          select(selected - 1, true);
        } else if (event.key === "Home") {
          event.preventDefault();
          select(0, true);
        } else if (event.key === "End") {
          event.preventDefault();
          select(options.length - 1, true);
        } else if (event.key === "Enter" && selected >= 0) {
          event.preventDefault();
          openResult(options[selected]);
        }
      });
      list.addEventListener("pointermove", function (event) {
        var option = event.target.closest("[cmdk-item]");
        var at = options.indexOf(option);
        if (at !== -1 && at !== selected) select(at, false);
      });
      list.addEventListener("click", function (event) {
        var option = event.target.closest("[cmdk-item]");
        if (option) openResult(option);
      });
      overlay.addEventListener("click", function () {
        close(true);
      });
      dialog.querySelector("button.absolute").addEventListener("click", function () {
        close(true);
      });
      dialog.addEventListener("keydown", function (event) {
        if (event.key === "Escape") {
          event.preventDefault();
          close(true);
        } else {
          trapFocus(dialog, event);
        }
      });
    }

    function isOpen() {
      return dialog !== null && dialog.getAttribute("data-state") === "open";
    }

    function open() {
      if (isOpen()) {
        input.focus();
        return;
      }
      window.clearTimeout(removeTimer);
      var created = !dialog;
      if (created) build();
      returnFocus = document.activeElement;
      input.value = "";
      overlay.setAttribute("data-state", "open");
      dialog.setAttribute("data-state", "open");
      document.body.appendChild(overlay);
      document.body.appendChild(dialog);
      if (created) addScrollArea(scrollArea);
      render();
      lockPage(true);
      input.focus();
    }

    function close(restoreFocus) {
      if (!isOpen()) {
        return;
      }
      overlay.setAttribute("data-state", "closed");
      dialog.setAttribute("data-state", "closed");
      input.value = "";
      lockPage(false);
      if (restoreFocus && returnFocus && typeof returnFocus.focus === "function") {
        returnFocus.focus();
      }
      removeTimer = window.setTimeout(function () {
        overlay.remove();
        dialog.remove();
      }, 200);
    }

    triggers.forEach(function (trigger) {
      trigger.setAttribute("aria-haspopup", "dialog");
      trigger.addEventListener("click", open);
    });

    // "/" or Ctrl/⌘ + K, unless "/" is typed into a field (useDocsSearchShortcut).
    window.addEventListener("keydown", function (event) {
      var isCommandK = event.key.toLowerCase() === "k" && (event.metaKey || event.ctrlKey);
      var isSlash = event.key === "/" && !event.metaKey && !event.ctrlKey && !event.altKey;
      if (!isCommandK && !isSlash) {
        return;
      }
      var target = event.target instanceof HTMLElement ? event.target : null;
      var isTyping =
        target !== null &&
        (target.tagName === "INPUT" ||
          target.tagName === "TEXTAREA" ||
          target.tagName === "SELECT" ||
          target.isContentEditable);
      if (isSlash && isTyping) {
        return;
      }
      event.preventDefault();
      open();
    });

    api.openSearch = open;
  }

  /* ----------------------------------------------------------- on this page */

  /** A section counts as "being read" once its top has passed under the header (ACTIVATION_OFFSET). */
  var ACTIVATION_OFFSET = 120;
  var TOC_LINK = "-ms-px block border-s py-1.5 ps-4 transition-colors focus-visible:outline-2 focus-visible:outline-primary";
  var TOC_ACTIVE = "border-primary font-semibold text-(--site-ink)";
  var TOC_INACTIVE =
    "border-transparent text-(--site-graphite) hover:border-(--site-graphite)/50 hover:text-(--site-ink)";

  function hashId() {
    var id = decodeURIComponent(window.location.hash.replace(/^#/, ""));
    return id === "" ? null : id;
  }

  function setUpToc() {
    var toc = document.querySelector('[data-slot="docs-toc"]');
    if (!toc) {
      return;
    }
    var links = Array.prototype.slice.call(toc.querySelectorAll('a[href^="#"]'));
    var ids = links.map(function (link) {
      return decodeURIComponent(link.getAttribute("href").slice(1));
    });
    var headings = ids
      .map(function (id) {
        return document.getElementById(id);
      })
      .filter(Boolean);
    if (headings.length === 0) {
      return;
    }

    function update() {
      var active = null;
      var activeTop = Number.NEGATIVE_INFINITY;
      headings.forEach(function (heading) {
        var top = heading.getBoundingClientRect().top;
        if (top <= ACTIVATION_OFFSET && top > activeTop) {
          active = heading;
          activeTop = top;
        }
      });
      var scrolledTo = active ? active.id : hashId();
      var activeId = scrolledTo === null ? ids[0] : scrolledTo;

      links.forEach(function (link, at) {
        var isActive = ids[at] === activeId;
        link.className = TOC_LINK + " " + (isActive ? TOC_ACTIVE : TOC_INACTIVE);
        if (isActive) link.setAttribute("aria-current", "location");
        else link.removeAttribute("aria-current");
      });
    }

    update();
    if (typeof window.requestAnimationFrame === "function") window.requestAnimationFrame(update);
    window.setTimeout(update, 150);
    window.addEventListener("scroll", update, { passive: true });
    window.addEventListener("resize", update);
    window.addEventListener("hashchange", update);
  }

  /* ------------------------------------------------------------------ copy */

  function copyText(text) {
    var fallback = function () {
      var field = document.createElement("textarea");
      field.value = text;
      field.setAttribute("readonly", "");
      field.style.position = "fixed";
      field.style.opacity = "0";
      document.body.appendChild(field);
      field.select();
      var copied = false;
      try {
        copied = document.execCommand("copy");
      } catch {
        copied = false;
      }
      field.remove();
      return copied;
    };

    if (navigator.clipboard && typeof navigator.clipboard.writeText === "function") {
      return navigator.clipboard.writeText(text).then(
        function () {
          return true;
        },
        function () {
          return fallback();
        },
      );
    }
    return Promise.resolve(fallback());
  }

  function setUpCopyButtons() {
    document.querySelectorAll('[data-slot="docs-code"]').forEach(function (figure) {
      var button = figure.querySelector("figcaption button");
      var code = figure.querySelector("pre code");
      if (!button || !code) {
        return;
      }
      var label = button.querySelector("span");
      var copyIcon = button.querySelector("svg");
      var checkIcon = elementFrom(icon("check", PATHS.check, "size-3.5"));
      var timer = 0;

      button.addEventListener("click", function () {
        copyText(code.textContent).then(function (copied) {
          // No clipboard: nothing changes, and the text can still be selected.
          if (!copied) return;
          if (copyIcon.isConnected) button.replaceChild(checkIcon, copyIcon);
          label.textContent = "Copied";
          window.clearTimeout(timer);
          timer = window.setTimeout(function () {
            if (checkIcon.isConnected) button.replaceChild(copyIcon, checkIcon);
            label.textContent = "Copy";
          }, 2000);
        });
      });
    });
  }

  /* ----------------------------------------------------------- code colors */

  /** The folder docs.js was loaded from; prism.js sits next to it. */
  var ASSETS = (function () {
    var script = document.currentScript;
    return script && script.src ? script.src.replace(/[^/]*$/, "") : "";
  })();

  /**
   * Colors the page's code blocks with prism.js, loaded only when the page has
   * some. The label above a block names its language (Prism.languageOfLabel,
   * at the end of prism.js); a block whose label names none stays plain.
   */
  function setUpCodeColors() {
    var figures = document.querySelectorAll('[data-slot="docs-code"]');
    if (figures.length === 0 || !ASSETS) return;

    // "manual" stops Prism from coloring every code element by itself when it loads.
    window.Prism = window.Prism || { manual: true };
    var script = document.createElement("script");
    script.src = ASSETS + "prism.js";
    script.onload = function () {
      var Prism = window.Prism;
      if (!Prism || typeof Prism.languageOfLabel !== "function") return;
      figures.forEach(function (figure) {
        var code = figure.querySelector("pre code");
        var label = figure.querySelector("figcaption > span");
        if (!code) return;
        var language = Prism.languageOfLabel(label ? label.textContent : "", code.textContent);
        if (!Prism.languages[language]) return;
        code.classList.add("language-" + language);
        Prism.highlightElement(code);
      });
    };
    document.head.appendChild(script);
  }

  /* ----------------------------------------------------------------- start */

  function start() {
    var sidebar = document.querySelector('aside [data-slot="docs-sidebar"]');
    if (sidebar) revealCurrentPage(sidebar.closest("[data-scrollbar]"));
    setUpScrollbars();
    document.querySelectorAll('[data-slot="docs-sidebar"]').forEach(setUpSidebar);
    setUpMenu();
    setUpSearch();
    setUpToc();
    setUpCopyButtons();
    setUpCodeColors();
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start);
  } else {
    start();
  }
})();
