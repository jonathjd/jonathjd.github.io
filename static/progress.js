// Reading progress: a segmented "loading bar" across the top of article pages.
// It fills in whole blocks (no smooth tweening) for a retro feel, and blinks
// once on reaching the end. Without JS the bar stays hidden.
(function () {
    "use strict";

    var bar = document.querySelector(".read-progress");
    var fill = bar && bar.querySelector(".read-progress-fill");
    var article = document.querySelector(".article");
    if (!fill || !article) return;

    var SEGMENT = 8; // px; matches the block pattern in style.css
    var ticking = false;
    var done = false;

    function update() {
        ticking = false;

        var rect = article.getBoundingClientRect();
        var distance = rect.height - window.innerHeight;

        // Nothing to track if the whole article fits on screen
        if (distance <= 0) {
            bar.hidden = true;
            return;
        }
        bar.hidden = false;

        var p = Math.min(Math.max(-rect.top / distance, 0), 1);
        var width = bar.clientWidth;
        var blocks = Math.floor((p * width) / SEGMENT);
        fill.style.width = (p >= 1 ? width : blocks * SEGMENT) + "px";

        var complete = p >= 1;
        if (complete !== done) {
            done = complete;
            bar.classList.toggle("is-complete", complete);
        }
    }

    function schedule() {
        if (!ticking) {
            ticking = true;
            window.requestAnimationFrame(update);
        }
    }

    window.addEventListener("scroll", schedule, { passive: true });
    window.addEventListener("resize", schedule);
    window.addEventListener("load", schedule); // images/embeds change the height
    update();
})();
