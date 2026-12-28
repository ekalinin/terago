// Radar with a date switcher. Uses the variables defined in timeline.html:
// timeline, rings and quadrants.
(function () {
    // Shapes by the "moved" value
    var SHAPES = {
        "0": "M-9,0a9,9 0 1,0 18,0a9,9 0 1,0 -18,0",
        "1": "M-11,5L11,5L0,-13Z",
        "-1": "M-11,-5L11,-5L0,13Z",
        "2": "M0,-13L3.5,-4.5L12.4,-4L5.5,1.7L7.6,10.5L0,5.6L-7.6,10.5L-5.5,1.7L-12.4,-4L-3.5,-4.5Z"
    };

    var chart = document.getElementById("chart");
    var datesBox = document.getElementById("dates");
    var changesList = document.getElementById("changes");
    var dialog = document.getElementById("description");
    var blips = {};
    var listItems = {};
    var lists = [];

    function addSVG(parent, name, attrs, text) {
        var el = document.createElementNS("http://www.w3.org/2000/svg", name);
        Object.keys(attrs).forEach(function (key) { el.setAttribute(key, attrs[key]); });
        if (text) el.textContent = text;
        return parent.appendChild(el);
    }

    function addHTML(parent, name, text) {
        var el = document.createElement(name);
        if (text) el.textContent = text;
        return parent.appendChild(el);
    }

    function drawGrid() {
        var size = timeline.radii[timeline.radii.length - 1];
        addSVG(chart, "path", { d: "M-" + size + ",0H" + size + "M0,-" + size + "V" + size, class: "grid" });
        timeline.radii.forEach(function (radius, i) {
            addSVG(chart, "circle", { r: radius, class: "grid" });
            addSVG(chart, "text", { y: 62 - radius, class: "ring-name", fill: rings[i].color }, rings[i].name);
        });
    }

    function createLists() {
        quadrants.forEach(function (quadrant, i) {
            var box = addHTML(document.getElementById("radar"), "div");
            box.className = "quadrant";
            box.style.gridArea = "q" + i;
            addHTML(box, "h2", quadrant.name);
            lists.push(addHTML(box, "div"));
        });
    }

    function highlight(id, active) {
        blips[id].el.classList.toggle("active", active);
        if (listItems[id]) listItems[id].classList.toggle("active", active);
    }

    function showDescription(entry) {
        document.getElementById("description-title").textContent = entry.label;
        document.getElementById("description-text").textContent = entry.description;
        dialog.showModal();
    }

    function addHandlers(el, id) {
        el.addEventListener("mouseenter", function () { highlight(id, true); });
        el.addEventListener("mouseleave", function () { highlight(id, false); });
        el.addEventListener("click", function () { showDescription(blips[id].entry); });
    }

    function createBlips() {
        timeline.dates.forEach(function (date) {
            date.entries.forEach(function (entry) {
                if (blips[entry.id]) return;
                var group = addSVG(chart, "g", { class: "blip gone" });
                var scaled = addSVG(group, "g", { transform: "scale(" + timeline.scale + ")" });
                blips[entry.id] = {
                    el: group,
                    shape: addSVG(scaled, "path", {}),
                    title: addSVG(group, "title", {}),
                    entry: null // null if the technology is not on the current radar
                };
                addSVG(scaled, "text", { y: 3 }, String(entry.id));
                addHandlers(group, entry.id);
            });
        });
    }

    function updateBlip(blip, entry) {
        var wasHidden = !blip.entry;
        blip.entry = entry;
        blip.el.classList.toggle("gone", !entry);
        if (!entry) return;

        // A new technology appears in its place instead of flying to it
        if (wasHidden) blip.el.style.transition = "none";
        blip.el.style.transform = "translate(" + entry.x + "px," + entry.y + "px)";
        blip.shape.setAttribute("d", SHAPES[entry.moved]);
        blip.shape.style.fill = rings[entry.ring].color;
        blip.title.textContent = entry.label;
        if (wasHidden) {
            blip.el.getBoundingClientRect(); // apply the position before the transition is back
            blip.el.style.transition = "";
        }
    }

    function updateLists(entries) {
        listItems = {};
        lists.forEach(function (list, quadrant) {
            list.replaceChildren();
            rings.forEach(function (ring, i) {
                var found = entries.filter(function (entry) {
                    return entry.quadrant === quadrant && entry.ring === i;
                });
                if (!found.length) return;
                addHTML(list, "h3", ring.name).style.setProperty("--ring-color", ring.color);
                var items = addHTML(list, "ul");
                found.forEach(function (entry) {
                    var button = addHTML(addHTML(items, "li"), "button", entry.id + ". " + entry.label);
                    button.type = "button";
                    addHandlers(button, entry.id);
                    listItems[entry.id] = button;
                });
            });
        });
    }

    function updateChanges(index) {
        var changes = timeline.dates[index].changes;
        changesList.replaceChildren();
        changes.forEach(function (change) {
            var item = addHTML(changesList, "li");
            addHTML(item, "strong", change.label);
            item.append(" - " + change.status);
        });
        if (!changes.length) {
            addHTML(changesList, "li", index ? "No changes." : "The first radar, nothing to compare with.");
        }
    }

    function show(index) {
        var entries = timeline.dates[index].entries;
        var byID = {};
        entries.forEach(function (entry) { byID[entry.id] = entry; });

        Object.keys(blips).forEach(function (id) {
            blips[id].el.classList.remove("active");
            updateBlip(blips[id], byID[id] || null);
        });
        updateLists(entries);
        updateChanges(index);
        Array.from(datesBox.children).forEach(function (button, i) {
            button.setAttribute("aria-pressed", String(i === index));
        });
    }

    drawGrid();
    createLists();
    createBlips();
    timeline.dates.forEach(function (date, i) {
        var button = addHTML(datesBox, "button", date.date);
        button.type = "button";
        button.addEventListener("click", function () { show(i); });
    });
    // Close the description by a click outside of it
    dialog.addEventListener("click", function (event) {
        var box = dialog.getBoundingClientRect();
        var inside = event.clientX >= box.left && event.clientX <= box.right &&
            event.clientY >= box.top && event.clientY <= box.bottom;
        // Keyboard "clicks" on the button have zero coordinates
        if (event.target === dialog && !inside) dialog.close();
    });
    show(timeline.dates.length - 1);
})();
