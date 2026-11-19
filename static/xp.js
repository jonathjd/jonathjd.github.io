// Arcade-style "+1 XP" for articles.
//
// Counts live in a free public counter service (Abacus), so the site stays
// static. Each visitor can give an article up to MAX_XP, tracked in
// localStorage. Everything XP-related is rendered `hidden` and only revealed
// once a count loads, so without JS (or if the service is down) the site looks
// exactly as it would without this feature.
(function () {
    "use strict";

    var API = "https://abacus.jasoncameron.dev";
    var MAX_XP = 5;

    var ns = document.body.getAttribute("data-xp-ns");
    if (!ns || !window.fetch) return;

    // Keep local testing out of the real counts
    var host = location.hostname;
    if (host === "localhost" || host === "127.0.0.1" || host === "") {
        ns += "-dev";
    }

    // Abacus keys: 3-64 chars of [A-Za-z0-9_-.]
    function key(slug) {
        return slug.replace(/[^A-Za-z0-9_.-]/g, "-").slice(0, 64);
    }

    function request(action, slug) {
        var url = API + "/" + action + "/" + encodeURIComponent(ns) + "/" + encodeURIComponent(key(slug));
        return fetch(url).then(function (res) {
            if (res.status === 404) return 0; // never hit yet
            if (!res.ok) throw new Error("xp: " + res.status);
            return res.json().then(function (data) {
                return Number(data.value) || 0;
            });
        });
    }

    var store = {
        get: function (slug) {
            try {
                return parseInt(localStorage.getItem("xp:" + ns + ":" + slug), 10) || 0;
            } catch (e) {
                return 0;
            }
        },
        set: function (slug, n) {
            try {
                localStorage.setItem("xp:" + ns + ":" + slug, String(n));
            } catch (e) {}
        }
    };

    function pad(n) {
        return ("000000" + n).slice(-6);
    }

    // Article lists: small badge with the current score
    var badges = document.querySelectorAll(".xp-badge[data-xp-slug]");
    Array.prototype.forEach.call(badges, function (badge) {
        request("get", badge.getAttribute("data-xp-slug")).then(function (n) {
            if (n > 0) {
                badge.textContent = "★ " + n + " XP";
                badge.title = n + " XP from readers";
                badge.hidden = false;
            }
        }).catch(function () {});
    });

    // Article page: the widget
    var widget = document.querySelector(".xp[data-xp-slug]");
    if (!widget) return;

    var slug = widget.getAttribute("data-xp-slug");
    var button = widget.querySelector(".xp-button");
    var buttonText = widget.querySelector(".xp-button-text");
    var pips = widget.querySelector(".xp-given");
    var scoreEl = widget.querySelector(".xp-score-value");
    var prompt = widget.querySelector(".xp-prompt");
    var score = 0;

    function renderScore(bump) {
        scoreEl.textContent = pad(score);
        if (bump) {
            scoreEl.classList.remove("is-bumped");
            void scoreEl.offsetWidth; // restart the animation
            scoreEl.classList.add("is-bumped");
        }
    }

    function renderGiven() {
        var given = store.get(slug);
        pips.innerHTML = "";
        for (var i = 0; i < MAX_XP; i++) {
            var pip = document.createElement("span");
            pip.className = "xp-pip" + (i < given ? " is-on" : "");
            pips.appendChild(pip);
        }
        pips.setAttribute("aria-label", given + " of " + MAX_XP + " XP given");

        var maxed = given >= MAX_XP;
        button.disabled = maxed;
        buttonText.textContent = maxed ? "MAX XP ★" : "▲ +1 XP";
        button.setAttribute("aria-label", maxed
            ? "You've given this article the maximum XP"
            : "Give this article 1 XP");
    }

    function pop() {
        var el = document.createElement("span");
        el.className = "xp-pop";
        el.textContent = "+1 XP";
        el.style.left = button.offsetLeft + button.offsetWidth / 2 + "px";
        prompt.appendChild(el);
        setTimeout(function () { el.remove(); }, 1000);
    }

    button.addEventListener("click", function () {
        var given = store.get(slug);
        if (given >= MAX_XP) return;

        // Optimistic: update immediately, reconcile with the server's count
        store.set(slug, given + 1);
        score += 1;
        renderGiven();
        renderScore(true);
        pop();

        request("hit", slug).then(function (n) {
            if (n > score) score = n;
            renderScore(false);
        }).catch(function () {
            store.set(slug, Math.max(store.get(slug) - 1, 0));
            score = Math.max(score - 1, 0);
            renderGiven();
            renderScore(false);
        });
    });

    request("get", slug).then(function (n) {
        score = n;
        renderScore(false);
        renderGiven();
        widget.hidden = false;
    }).catch(function () {});
})();
