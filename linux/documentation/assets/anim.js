/*
 * The moving pictures of the lesson pages ("চোখে দেখো"), and the small
 * "pick one" figures.
 *
 * figure[data-slot="anim"] holds an SVG and an <ol class="anim-caps"> with one
 * caption per step. Elements in the SVG say what they do at each step:
 *   data-on="2-4"        shown only in steps 2 to 4 ("3": only 3, "3-": from 3, "-2": up to 2, "1-2,5": both)
 *   data-c="3:hl;4-:ok"  extra classes in some steps (hl, ok, bad, warn, deep, dim)
 *   data-m="3-:120,40"   moved right/down in some steps
 * CSS transitions do the moving, so a figure needs no script of its own.
 * "চালাও" walks through the steps and stops at the last one, or when the
 * figure leaves the screen.
 *
 * [data-slot="pick"] has buttons with data-pick="name". Inside it:
 *   data-when="a b"  lit (hl) when the pick is a or b, faded (dim) otherwise
 *   data-show="a"    there only when the pick is a
 */
(function () {
  "use strict";

  var DELAY = 2800;
  var STATES = ["hl", "ok", "bad", "warn", "deep", "dim"];
  var DIGITS = "০১২৩৪৫৬৭৮৯";

  function bn(n) {
    return String(n).replace(/\d/g, function (d) {
      return DIGITS[+d];
    });
  }

  function svgIcon(paths) {
    return (
      '<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
      paths +
      "</svg>"
    );
  }

  var ICON = {
    play: svgIcon('<polygon points="6 3 20 12 6 21 6 3"></polygon>'),
    pause: svgIcon('<rect x="14" y="4" width="4" height="16" rx="1"></rect><rect x="6" y="4" width="4" height="16" rx="1"></rect>'),
    again: svgIcon('<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"></path><path d="M3 3v5h5"></path>'),
    prev: svgIcon('<path d="m15 18-6-6 6-6"></path>'),
    next: svgIcon('<path d="m9 18 6-6-6-6"></path>'),
  };

  /** Whether step n is inside "3", "2-4", "3-", "-2", or a list of them ("1-3,5"). */
  function inRange(spec, n, total) {
    return String(spec)
      .split(",")
      .some(function (part) {
        var m = part.trim().match(/^(\d*)(-?)(\d*)$/);
        if (!m || (!m[1] && !m[2])) {
          return false;
        }
        var from = m[1] ? +m[1] : 1;
        var to = m[3] ? +m[3] : m[2] ? total : from;
        return n >= from && n <= to;
      });
  }

  /** "3:hl;4-:ok" as [["3", "hl"], ["4-", "ok"]]. */
  function pairs(text) {
    return String(text)
      .split(";")
      .map(function (part) {
        var at = part.indexOf(":");
        return at < 0 ? null : [part.slice(0, at).trim(), part.slice(at + 1).trim()];
      })
      .filter(Boolean);
  }

  function setUp(figure) {
    var caps = Array.prototype.slice.call(figure.querySelectorAll(".anim-caps > li"));
    var total = caps.length;
    if (total === 0) {
      return;
    }
    var shown = Array.prototype.slice.call(figure.querySelectorAll("[data-on]"));
    var classed = Array.prototype.slice.call(figure.querySelectorAll("[data-c]"));
    var moved = Array.prototype.slice.call(figure.querySelectorAll("[data-m]"));
    var step = 1;
    var timer = null;

    var dots = "";
    for (var i = 1; i <= total; i++) {
      dots += '<button type="button" class="anim-dot" data-go="' + i + '" aria-label="ধাপ ' + bn(i) + '"></button>';
    }
    var bar = document.createElement("div");
    bar.className = "anim-bar";
    bar.innerHTML =
      '<button type="button" class="anim-btn anim-play" data-act="play">' + ICON.play + "<span>চালাও</span></button>" +
      '<button type="button" class="anim-btn" data-act="prev">' + ICON.prev + "<span>আগের</span></button>" +
      '<button type="button" class="anim-btn" data-act="next"><span>পরের</span>' + ICON.next + "</button>" +
      '<span class="anim-dots" role="group" aria-label="ধাপ বাছো">' + dots + "</span>" +
      '<span class="anim-count"></span>';
    figure.insertBefore(bar, figure.querySelector(".anim-caps"));

    var playButton = bar.querySelector('[data-act="play"]');
    var prevButton = bar.querySelector('[data-act="prev"]');
    var nextButton = bar.querySelector('[data-act="next"]');
    var count = bar.querySelector(".anim-count");
    var dotButtons = Array.prototype.slice.call(bar.querySelectorAll(".anim-dot"));

    function paint() {
      figure.setAttribute("data-step", String(step));
      shown.forEach(function (element) {
        element.classList.toggle("a-off", !inRange(element.getAttribute("data-on"), step, total));
      });
      classed.forEach(function (element) {
        var want = {};
        pairs(element.getAttribute("data-c")).forEach(function (pair) {
          if (inRange(pair[0], step, total)) {
            pair[1].split(/\s+/).forEach(function (name) {
              want[name] = true;
            });
          }
        });
        STATES.forEach(function (name) {
          element.classList.toggle(name, !!want[name]);
        });
      });
      moved.forEach(function (element) {
        var x = 0;
        var y = 0;
        pairs(element.getAttribute("data-m")).forEach(function (pair) {
          if (inRange(pair[0], step, total)) {
            var xy = pair[1].split(",");
            x = +xy[0] || 0;
            y = +xy[1] || 0;
          }
        });
        element.style.transform = "translate(" + x + "px, " + y + "px)";
      });
      caps.forEach(function (li, index) {
        li.classList.toggle("is-cur", index === step - 1);
      });
      dotButtons.forEach(function (dot, index) {
        if (index === step - 1) {
          dot.setAttribute("aria-current", "step");
        } else {
          dot.removeAttribute("aria-current");
        }
      });
      count.textContent = "ধাপ " + bn(step) + "/" + bn(total);
      prevButton.disabled = step === 1;
      nextButton.disabled = step === total;
      var label = timer ? "থামাও" : step === total ? "আবার" : "চালাও";
      var icon = timer ? ICON.pause : step === total ? ICON.again : ICON.play;
      playButton.innerHTML = icon + "<span>" + label + "</span>";
      figure.classList.toggle("is-playing", !!timer);
    }

    function stop() {
      if (timer) {
        clearInterval(timer);
        timer = null;
      }
      paint();
    }

    function play() {
      if (step === total) {
        step = 1;
      }
      timer = setInterval(function () {
        if (step < total) {
          step += 1;
        }
        if (step >= total) {
          stop();
        } else {
          paint();
        }
      }, DELAY);
      paint();
    }

    function go(n) {
      step = Math.max(1, Math.min(total, n));
      stop();
    }

    bar.addEventListener("click", function (event) {
      var button = event.target.closest("button");
      if (!button) {
        return;
      }
      var act = button.getAttribute("data-act");
      if (act === "play") {
        if (timer) {
          stop();
        } else {
          play();
        }
      } else if (act === "prev") {
        go(step - 1);
      } else if (act === "next") {
        go(step + 1);
      } else if (button.hasAttribute("data-go")) {
        go(+button.getAttribute("data-go"));
      }
    });

    figure.addEventListener("keydown", function (event) {
      if (event.target.closest("input, textarea")) {
        return;
      }
      if (event.key === "ArrowRight") {
        go(step + 1);
        event.preventDefault();
      } else if (event.key === "ArrowLeft") {
        go(step - 1);
        event.preventDefault();
      }
    });

    if ("IntersectionObserver" in window) {
      new IntersectionObserver(function (entries) {
        entries.forEach(function (entry) {
          if (!entry.isIntersecting && timer) {
            stop();
          }
        });
      }).observe(figure);
    }

    paint();
  }

  function setUpPick(box) {
    var buttons = Array.prototype.slice.call(box.querySelectorAll("[data-pick]"));
    var lit = Array.prototype.slice.call(box.querySelectorAll("[data-when]"));
    var only = Array.prototype.slice.call(box.querySelectorAll("[data-show]"));

    function choose(name) {
      buttons.forEach(function (button) {
        button.setAttribute("aria-pressed", String(button.getAttribute("data-pick") === name));
      });
      lit.forEach(function (element) {
        var on = element.getAttribute("data-when").split(/\s+/).indexOf(name) >= 0;
        element.classList.toggle("hl", on);
        element.classList.toggle("dim", !on);
      });
      only.forEach(function (element) {
        var on = element.getAttribute("data-show").split(/\s+/).indexOf(name) >= 0;
        element.classList.toggle("a-off", !on);
        if (!(element instanceof SVGElement)) {
          element.hidden = !on;
        }
      });
    }

    box.addEventListener("click", function (event) {
      var button = event.target.closest("[data-pick]");
      if (button) {
        choose(button.getAttribute("data-pick"));
      }
    });
    if (buttons.length) {
      choose(buttons[0].getAttribute("data-pick"));
    }
  }

  function start() {
    Array.prototype.forEach.call(document.querySelectorAll('[data-slot="anim"]'), setUp);
    Array.prototype.forEach.call(document.querySelectorAll('[data-slot="pick"]'), setUpPick);
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start);
  } else {
    start();
  }
})();
